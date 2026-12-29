using System.Buffers.Text;
using System.Globalization;
using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;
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

/// <summary>The auth app gave no answer the app can use.</summary>
internal sealed class AuthAppException : Exception
{
    public AuthAppException(string message, Exception? inner = null) : base(message, inner) { }

    private AuthAppException(string? refusedWith, int status)
        : base($"the auth app refused: {refusedWith ?? "status " + status}") => RefusedWith = refusedWith;

    /// <summary>The error code (RFC 6749 §5.2), if it gave one.</summary>
    public string? RefusedWith { get; }

    public static AuthAppException Refused(string? with, int status) => new(with, status);
}

/// <summary>The auth app's single sign-on, for this app as a client (the auth app's ADR-010 §2).</summary>
internal sealed class AuthApp
{
    public const string HttpClientName = "Teppen.AspNetCore.Auth";

    private readonly SignInSettings _settings;
    private readonly IssuerKeys _keys;
    private readonly IHttpClientFactory _clients;
    private readonly string _scope;
    private readonly string[] _resources;

    public AuthApp(SignInSettings settings, IssuerKeys keys, IHttpClientFactory clients)
    {
        (_settings, _keys, _clients) = (settings, keys, clients);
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

    /// <summary>The token for the API, and how long it lasts (RFC 8693).</summary>
    public async Task<(string Token, TimeSpan Lasts)> TradeAsync(string accessToken, string apiIdentifier)
    {
        var answer = await AskForTokenAsync(new()
        {
            ["grant_type"] = "urn:ietf:params:oauth:grant-type:token-exchange",
            ["subject_token"] = accessToken,
            ["subject_token_type"] = "urn:ietf:params:oauth:token-type:access_token",
            ["resource"] = apiIdentifier,
        });
        return answer is { AccessToken: { } token, ExpiresIn: { } lasts }
            ? (token, TimeSpan.FromSeconds(lasts))
            : throw new AuthAppException("no token, or without expires_in");
    }

    public async Task<SignedInUser> ReadUserAsync(string accessToken, long userId)
    {
        using var request = new HttpRequestMessage(HttpMethod.Get, $"{_settings.IssuerUrl}/oauth2/userinfo");
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", accessToken);
        var claims = await AskAsync<UserInfo>(request);
        // OIDC Core §5.3.2: the answer may not be about another person.
        return claims.Sub == userId.ToString(CultureInfo.InvariantCulture)
            ? new SignedInUser(
                userId, claims.Email, claims.Name, claims.FamilyName, claims.GivenName, claims.EmployeeNum,
                claims.PhsNumber, claims.Organizations)
            : throw new AuthAppException("userinfo of another person");
    }

    private static Tokens TokensOf(TokenAnswer answer) =>
        answer is { AccessToken: { } access, RefreshToken: { } refresh, IdToken: { } id }
            ? new Tokens(access, refresh, id)
            : throw new AuthAppException("a token is missing");

    private async Task<TokenAnswer> AskForTokenAsync(Dictionary<string, string> form)
    {
        using var request = new HttpRequestMessage(HttpMethod.Post, $"{_settings.IssuerUrl}/oauth2/token");
        var client = $"{Uri.EscapeDataString(_settings.AppId)}:{Uri.EscapeDataString(_settings.ClientSecret)}";
        request.Headers.Authorization = // RFC 6749 §2.3.1
            new AuthenticationHeaderValue("Basic", Convert.ToBase64String(Encoding.ASCII.GetBytes(client)));
        request.Content = new FormUrlEncodedContent(form);
        return await AskAsync<TokenAnswer>(request);
    }

    // It does not stop when the browser goes away: the auth app may have replaced the refresh token already.
    // No exception quotes the answer: it can hold tokens.
    private async Task<T> AskAsync<T>(HttpRequestMessage request)
    {
        using var client = _clients.CreateClient(HttpClientName);
        try
        {
            using var response = await client.SendAsync(request);
            if (!response.IsSuccessStatusCode)
            {
                throw AuthAppException.Refused(await ErrorOfAsync(response), (int)response.StatusCode);
            }
            return await response.Content.ReadFromJsonAsync<T>(Json.Options)
                ?? throw new AuthAppException("not the JSON it should be");
        }
        catch (JsonException)
        {
            throw new AuthAppException("not the JSON it should be");
        }
        catch (Exception e) when (e is HttpRequestException or OperationCanceledException or IOException)
        {
            throw new AuthAppException("the auth app gave no answer", e);
        }
    }

    private static async Task<string?> ErrorOfAsync(HttpResponseMessage response)
    {
        try
        {
            return (await response.Content.ReadFromJsonAsync<ErrorAnswer>(Json.Options))?.Error;
        }
        catch (JsonException)
        {
            return null; // the status tells enough
        }
    }

    private sealed record IdClaims(string? Sub, string? Nonce);

    private sealed record TokenAnswer(string? AccessToken, string? RefreshToken, string? IdToken, long? ExpiresIn);

    private sealed record ErrorAnswer(string? Error);

    private sealed record UserInfo(
        string? Sub, string? Email, string? Name, string? FamilyName, string? GivenName, string? EmployeeNum,
        string? PhsNumber, IReadOnlyList<UserOrganization>? Organizations);
}
