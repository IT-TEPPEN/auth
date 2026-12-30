using System.Buffers.Text;
using System.Globalization;
using System.Net.Http.Headers;
using System.Security.Cryptography;
using System.Text;
using Microsoft.AspNetCore.Http.Extensions;
using Microsoft.IdentityModel.Tokens;

namespace Teppen.AspNetCore.Auth;

/// <summary>What the app remembers while the person is at the auth app.</summary>
/// <param name="State"></param>
/// <param name="Nonce"></param>
/// <param name="CodeVerifier"></param>
/// <param name="AskedFor">AuthApp.AsksFor</param>
/// <param name="ReturnTo"></param>
internal sealed record SignInRequest(
    string State, string Nonce, string CodeVerifier, string AskedFor, string ReturnTo);

internal sealed record Tokens(string AccessToken, string RefreshToken, string IdToken);

/// <summary>The auth app's single sign-on, for this app as a client (the auth app's ADR-010 §2).</summary>
internal sealed class AuthApp
{
    private readonly SignInSettings _settings;
    private readonly IssuerKeys _keys;
    private readonly OAuth2Endpoints _oauth2;
    private readonly string _scope;
    private readonly string[] _resources;

    public AuthApp(SignInSettings settings, IssuerKeys keys, OAuth2Endpoints oauth2)
    {
        (_settings, _keys, _oauth2) = (settings, keys, oauth2);
        // The auth app leaves out the scopes the app has no permission for.
        string[] own = ["openid", "profile", "email", "own-organization:read"];
        _scope = string.Join(' ', own.Concat(settings.OtherApis.SelectMany(api => api.Scopes)).Distinct());
        // The auth app offers every scope at every resource, its own API included (RFC 8707 §2).
        _resources = settings.OtherApis.Count == 0
            ? []
            : [.. settings.OtherApis.Select(api => api.Identifier).Prepend($"{settings.IssuerUrl}/api").Distinct()];
    }

    /// <summary>What a sign-in asks the person for: scopes and APIs, separated by spaces.</summary>
    public string AsksFor => string.Join(' ', _resources.Prepend(_scope));

    private string RedirectUri => $"{_settings.AppUrl}/auth/callback";

    public string AuthorizationUrl(SignInRequest asked)
    {
        var query = new QueryBuilder
        {
            { "response_type", "code" },
            { "client_id", _settings.AppId },
            { "redirect_uri", RedirectUri },
            { "scope", _scope },
            { "state", asked.State },
            { "nonce", asked.Nonce },
            { "code_challenge", Base64Url.EncodeToString(SHA256.HashData(Encoding.ASCII.GetBytes(asked.CodeVerifier))) },
            { "code_challenge_method", "S256" },
            { "resource", _resources },
        };
        return $"{_settings.IssuerUrl}/oauth2/authorize{query}";
    }

    /// <param name="idToken"></param>
    /// <param name="returnTo">One of the post_logout_redirect_uris the owner registered.</param>
    public string SignOutUrl(string idToken, string returnTo)
    {
        var query = new QueryBuilder { { "id_token_hint", idToken }, { "post_logout_redirect_uri", returnTo } };
        return $"{_settings.IssuerUrl}/oauth2/logout{query}";
    }

    /// <summary>Trades the code the person came back with, and tells who that is.</summary>
    public async Task<(long UserId, Tokens Tokens)> ExchangeAsync(SignInRequest asked, string code)
    {
        var tokens = TokensOf(await AskForTokenAsync(new()
        {
            ["grant_type"] = "authorization_code",
            ["code"] = code,
            ["redirect_uri"] = RedirectUri,
            ["code_verifier"] = asked.CodeVerifier,
        }));
        try
        {
            // The auth app signs access tokens with the same keys.
            var claims = await _keys.ReadAsync<IdClaims>(
                tokens.IdToken, _settings.AppId, type => !ApiHandler.AccessToken().IsMatch(type));
            return claims.Nonce == asked.Nonce
                && long.TryParse(claims.Sub, NumberStyles.None, CultureInfo.InvariantCulture, out var userId)
                ? (userId, tokens)
                : throw new AuthAppException("the ID token is of another sign-in");
        }
        catch (Exception e) when (e is NoKeysException or SecurityTokenException)
        {
            throw new AuthAppException("the ID token is wrong or cannot be checked", e);
        }
    }

    /// <summary>The auth app refuses with invalid_grant once the sign-in is over.</summary>
    // Without checking the ID token: a failure would lose the new refresh token, and use the old one again.
    public async Task<Tokens> RefreshAsync(string refreshToken) =>
        TokensOf(await AskForTokenAsync(new()
        {
            ["grant_type"] = "refresh_token",
            ["refresh_token"] = refreshToken,
        }));

    /// <summary>The token for the API (RFC 8693).</summary>
    public async Task<IssuedToken> TradeAsync(string accessToken, string apiIdentifier) =>
        (await AskForTokenAsync(new()
        {
            ["grant_type"] = "urn:ietf:params:oauth:grant-type:token-exchange",
            ["subject_token"] = accessToken,
            ["subject_token_type"] = "urn:ietf:params:oauth:token-type:access_token",
            ["resource"] = apiIdentifier,
        })).Issued();

    public async Task<Profile> ReadUserAsync(string accessToken, long userId)
    {
        var claims = await _oauth2.GetAsync<UserInfo>(
            "/oauth2/userinfo", new AuthenticationHeaderValue("Bearer", accessToken));
        // OIDC Core §5.3.2: the answer may not be about another person.
        return claims.Sub == userId.ToString(CultureInfo.InvariantCulture)
            ? new Profile(
                userId, claims.Email, claims.Name, claims.FamilyName, claims.GivenName, claims.EmployeeNum,
                claims.PhsNumber, claims.Organizations)
            : throw new AuthAppException("userinfo of another person");
    }

    private static Tokens TokensOf(TokenAnswer answer) =>
        answer is { AccessToken: { } access, RefreshToken: { } refresh, IdToken: { } id }
            ? new Tokens(access, refresh, id)
            : throw new AuthAppException("a token is missing");

    private Task<TokenAnswer> AskForTokenAsync(Dictionary<string, string> form)
    {
        var client = $"{Uri.EscapeDataString(_settings.AppId)}:{Uri.EscapeDataString(_settings.ClientSecret)}";
        return _oauth2.PostAsync<TokenAnswer>("/oauth2/token", form, // RFC 6749 §2.3.1
            new AuthenticationHeaderValue("Basic", Convert.ToBase64String(Encoding.ASCII.GetBytes(client))));
    }

    private sealed record IdClaims(string? Sub, string? Nonce);

    private sealed record UserInfo(
        string? Sub, string? Email, string? Name, string? FamilyName, string? GivenName, string? EmployeeNum,
        string? PhsNumber, IReadOnlyList<UserOrganization>? Organizations);
}
