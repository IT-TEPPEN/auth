using System.Globalization;
using System.Security.Claims;
using System.Text.Encodings.Web;
using System.Text.RegularExpressions;
using Microsoft.AspNetCore.Authentication;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using Microsoft.IdentityModel.Tokens;

namespace Teppen.AspNetCore.Auth;

/// <summary>Tells which app calls, by the auth app's token it sends (the auth app's ADR-020 §3).</summary>
internal sealed partial class ApiHandler(
    IOptionsMonitor<AuthenticationSchemeOptions> options, ILoggerFactory loggerFactory, UrlEncoder encoder,
    ApiSettings settings, IssuerKeys keys)
    : AuthenticationHandler<AuthenticationSchemeOptions>(options, loggerFactory, encoder)
{
    public new const string Scheme = "TeppenApi";

    protected override async Task<AuthenticateResult> HandleAuthenticateAsync()
    {
        // The only scheme of an app is its default one: [Authorize] alone must not let every app in.
        if (RequiredScopes().Length == 0)
        {
            return AuthenticateResult.NoResult();
        }
        var bearer = Bearer().Match(Request.Headers.Authorization.ToString());
        if (!bearer.Success)
        {
            return AuthenticateResult.NoResult();
        }
        try
        {
            var identity = new CallerIdentity(await ReadAsync(bearer.Groups[1].Value));
            return AuthenticateResult.Success(new AuthenticationTicket(new ClaimsPrincipal(identity), Scheme));
        }
        catch (NoKeysException e)
        {
            LogCannotCheck(Logger, e);
            return AuthenticateResult.Fail(new RequestRefusedException(
                StatusCodes.Status503ServiceUnavailable, "認証アプリから鍵を取れないため、トークンを確かめられません。"));
        }
        catch (SecurityTokenException e)
        {
            var why = e is SecurityTokenExpiredException ? "トークンの期限が切れています。" : "トークンが正しくありません。";
            return AuthenticateResult.Fail(new RequestRefusedException(
                StatusCodes.Status401Unauthorized, why, "Bearer error=\"invalid_token\""));
        }
    }

    protected override async Task HandleChallengeAsync(AuthenticationProperties properties)
    {
        var result = await HandleAuthenticateOnceAsync();
        var refused = result.Failure as RequestRefusedException
            ?? new RequestRefusedException(StatusCodes.Status401Unauthorized, "トークンがありません。", "Bearer");
        await refused.AnswerAsync(Response);
    }

    protected override Task HandleForbiddenAsync(AuthenticationProperties properties)
    {
        var scopes = string.Join(' ', RequiredScopes());
        var refused = new RequestRefusedException(
            StatusCodes.Status403Forbidden, "トークンのスコープが足りません。",
            $"Bearer error=\"insufficient_scope\", scope=\"{scopes}\"");
        return refused.AnswerAsync(Response);
    }

    private string[] RequiredScopes() =>
        [.. (Context.GetEndpoint()?.Metadata.GetOrderedMetadata<RequireScopesAttribute>() ?? [])
            .SelectMany(required => required.Scopes).Distinct()];

    private async Task<Caller> ReadAsync(string token)
    {
        // The auth app signs ID tokens with the same keys.
        var claims = await keys.ReadAsync<Claims>(token, settings.Identifier, AccessToken().IsMatch);
        if (string.IsNullOrEmpty(claims.ClientId) || string.IsNullOrEmpty(claims.Jti))
        {
            throw new SecurityTokenException("no client_id or jti");
        }
        var isPerson = UserId().IsMatch(claims.Sub ?? "");
        long userId = 0;
        if (isPerson
            ? !long.TryParse(claims.Sub, NumberStyles.None, CultureInfo.InvariantCulture, out userId)
            : claims.Sub?.StartsWith("sysuser-", StringComparison.Ordinal) != true)
        {
            throw new SecurityTokenException("sub is neither a user nor a system user");
        }
        var scopes = (claims.Scope ?? "").Split(' ', StringSplitOptions.RemoveEmptyEntries);
        return new Caller(claims.ClientId, isPerson ? userId : null, isPerson ? null : claims.Sub, scopes, claims.Jti);
    }

    private sealed record Claims(string? Sub, string? ClientId, string? Jti, string? Scope);

    [GeneratedRegex(@"^Bearer +(\S+)$", RegexOptions.IgnoreCase | RegexOptions.CultureInvariant)]
    private static partial Regex Bearer();

    [GeneratedRegex(@"^(application/)?at\+jwt\z", RegexOptions.IgnoreCase | RegexOptions.CultureInvariant)]
    internal static partial Regex AccessToken();

    [GeneratedRegex(@"^[1-9][0-9]*\z")]
    private static partial Regex UserId();

    [LoggerMessage(LogLevel.Error, "A token cannot be checked")]
    private static partial void LogCannotCheck(ILogger logger, Exception exception);
}
