using System.Globalization;
using System.Security.Claims;
using System.Text.Encodings.Web;
using System.Text.RegularExpressions;
using Microsoft.AspNetCore.Authentication;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using Microsoft.IdentityModel.Tokens;

namespace Teppen.AspNetCore.Auth;

/// <summary>Tells who calls from another app, by the auth app's token it sends (the auth app's ADR-020 §3).</summary>
internal sealed partial class ApiHandler(
    IOptionsMonitor<AuthenticationSchemeOptions> options, ILoggerFactory loggerFactory, UrlEncoder encoder,
    ApiSettings settings, IssuerKeys keys)
    : AuthenticationHandler<AuthenticationSchemeOptions>(options, loggerFactory, encoder)
{
    public new const string Scheme = "TeppenApi";

    /// <returns>"" where there should be one, and null if the request says nothing of a token.</returns>
    public static string? TokenOf(HttpRequest request) =>
        Bearer().Match(request.Headers.Authorization.ToString()) is { Success: true } bearer ? bearer.Groups[1].Value : null;

    protected override async Task<AuthenticateResult> HandleAuthenticateAsync()
    {
        // [Authorize] alone must not let every app in.
        if (AuthorizeWhoAttribute.Of(Context.GetEndpoint()) is not { Scopes.Count: > 0 } whom
            || TokenOf(Request) is not { Length: > 0 } token)
        {
            return AuthenticateResult.NoResult();
        }
        try
        {
            var who = await ReadAsync(token);
            RefuseOthers(who, whom);
            return AuthenticateResult.Success(new AuthenticationTicket(new ClaimsPrincipal(new WhoIdentity(who, Scheme)), Scheme));
        }
        catch (RequestRefusedException e)
        {
            return AuthenticateResult.Fail(e);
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
        await refused.AnswerAsync(Context);
    }

    /// <exception cref="RequestRefusedException"></exception>
    private static void RefuseOthers(Who who, AuthorizeWhoAttribute whom)
    {
        if (whom.Scopes.Except(who.Scopes).Any())
        {
            throw new RequestRefusedException(
                StatusCodes.Status403Forbidden, "トークンのスコープが足りません。",
                $"Bearer error=\"insufficient_scope\", scope=\"{string.Join(' ', whom.Scopes)}\"");
        }
        if (!whom.LetsIn.IsInstanceOfType(who))
        {
            throw new RequestRefusedException(StatusCodes.Status403Forbidden, who is Person
                ? "この API は、人の代わりには呼べません。システムユーザーとして呼んでください。"
                : "この API は、システムユーザーとしては呼べません。人の代わりに呼んでください。");
        }
    }

    private async Task<Who> ReadAsync(string token)
    {
        // The auth app signs ID tokens with the same keys.
        var claims = await keys.ReadAsync<Claims>(token, settings.Identifier, AccessToken().IsMatch);
        if (string.IsNullOrEmpty(claims.ClientId) || string.IsNullOrEmpty(claims.Jti))
        {
            throw new SecurityTokenException("no client_id or jti");
        }
        var scopes = (claims.Scope ?? "").Split(' ', StringSplitOptions.RemoveEmptyEntries);
        if (claims.Sub?.StartsWith("sysuser-", StringComparison.Ordinal) == true)
        {
            return new SystemUser { Id = claims.Sub, ClientId = claims.ClientId, Scopes = scopes, Jti = claims.Jti };
        }
        if (!UserId().IsMatch(claims.Sub ?? "")
            || !long.TryParse(claims.Sub, NumberStyles.None, CultureInfo.InvariantCulture, out var userId))
        {
            throw new SecurityTokenException("sub is neither a user nor a system user");
        }
        return new Person
        {
            Id = userId,
            ClientId = claims.ClientId,
            Scopes = scopes,
            Jti = claims.Jti,
            TokenFor = api => Context.RequestServices.GetService<CallerApiTokens>()?.GetAsync(token, api)
                ?? throw new InvalidOperationException(
                    "ほかのアプリから来た人として次の API を呼ぶには、AddTeppenAuth に続けて AddKeyStore（アプリの鍵の置き場）が必要です。"),
        };
    }

    private sealed record Claims(string? Sub, string? ClientId, string? Jti, string? Scope);

    [GeneratedRegex(@"^Bearer(?: +(.*))?$", RegexOptions.IgnoreCase | RegexOptions.CultureInvariant)]
    private static partial Regex Bearer();

    [GeneratedRegex(@"^(application/)?at\+jwt\z", RegexOptions.IgnoreCase | RegexOptions.CultureInvariant)]
    internal static partial Regex AccessToken();

    [GeneratedRegex(@"^[1-9][0-9]*\z")]
    private static partial Regex UserId();

    [LoggerMessage(LogLevel.Error, "A token cannot be checked")]
    private static partial void LogCannotCheck(ILogger logger, Exception exception);
}
