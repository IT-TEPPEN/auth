using System.Buffers.Text;
using System.Security.Claims;
using System.Text.Encodings.Web;
using System.Text.Json;
using System.Text.RegularExpressions;
using Microsoft.AspNetCore.Authentication;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;

namespace Teppen.AspNetCore.Auth;

/// <summary>Lets people sign in to this app with the auth app, and tells who makes a request.</summary>
internal sealed partial class SignInHandler(
    IOptionsMonitor<AuthenticationSchemeOptions> options, ILoggerFactory loggerFactory, UrlEncoder encoder,
    SignInSettings settings, AuthApp authApp, AppSessions sessions, SignIn signIn)
    : AuthenticationHandler<AuthenticationSchemeOptions>(options, loggerFactory, encoder), IAuthenticationRequestHandler
{
    public new const string Scheme = "TeppenSignIn";

    private static readonly TimeSpan RequestLasts = TimeSpan.FromMinutes(10); // the auth app keeps it as long

    public static string SignInUrl(SignInSettings settings, string returnTo) =>
        $"{settings.AppUrl}/auth/sign-in?return_to={Uri.EscapeDataString(returnTo)}";

    // UseAuthentication calls it before the authorization, so an app that asks everybody to sign in lets them.
    public async Task<bool> HandleRequestAsync()
    {
        Func<Task>? answer = (Request.Method, Request.Path.Value) switch
        {
            ("GET", "/auth/sign-in") => StartAsync,
            ("GET", "/auth/callback") => ComeBackAsync,
            ("GET", "/auth/me") => ShowUserAsync,
            ("POST", "/auth/sign-out") => SignOutAsync,
            _ => null,
        };
        if (answer is null)
        {
            return false;
        }
        try
        {
            await answer();
        }
        catch (RequestRefusedException e)
        {
            await e.AnswerAsync(Response);
        }
        return true;
    }

    protected override async Task<AuthenticateResult> HandleAuthenticateAsync()
    {
        try
        {
            var session = await signIn.FindSessionAsync(Context);
            var principal = new ClaimsPrincipal(new SignedInIdentity(session.User));
            return AuthenticateResult.Success(new AuthenticationTicket(principal, Scheme));
        }
        catch (RequestRefusedException e)
        {
            return e.StatusCode == StatusCodes.Status401Unauthorized
                ? AuthenticateResult.NoResult()
                : AuthenticateResult.Fail(e);
        }
    }

    protected override async Task HandleChallengeAsync(AuthenticationProperties properties)
    {
        var result = await HandleAuthenticateOnceAsync();
        var refused = result.Failure as RequestRefusedException ?? RequestRefusedException.NotSignedIn();
        await refused.AnswerPersonAsync(Context, settings);
    }

    private Task StartAsync()
    {
        var asked = new SignInRequest(
            State: AppSessions.RandomText(32),
            Nonce: AppSessions.RandomText(32),
            CodeVerifier: AppSessions.RandomText(48),
            AskedFor: authApp.AsksFor,
            ReturnTo: PathOfApp(Request.Query["return_to"].FirstOrDefault()));
        var value = Base64Url.EncodeToString(JsonSerializer.SerializeToUtf8Bytes(asked, Json.Options));
        Response.Cookies.Append(RequestCookie(asked.State), value, Cookie(RequestLasts));
        Response.RedirectTo(authApp.AuthorizationUrl(asked));
        return Task.CompletedTask;
    }

    private async Task ComeBackAsync()
    {
        var state = Request.Query["state"].FirstOrDefault() ?? "";
        var cookie = RequestCookie(state);
        if (Decode(Request.Cookies[cookie]) is not { } asked || asked.State != state)
        {
            await ShowFailureAsync("サインインの途中の情報がありません。時間がたったか、別のブラウザで開いています。", "/");
            return;
        }
        var returnTo = PathOfApp(asked.ReturnTo);
        Response.Cookies.Delete(cookie, Cookie());
        if (Request.Query["error"].FirstOrDefault() is { } error)
        {
            if (error != "access_denied")
            {
                LogRefused(Logger, error.ReplaceLineEndings(" "));
            }
            await ShowFailureAsync(
                error == "access_denied" ? "このアプリへのサインインが許可されませんでした。" : "認証アプリでサインインできませんでした。",
                returnTo);
            return;
        }
        string id;
        try
        {
            var (userId, tokens) = await authApp.ExchangeAsync(asked, Request.Query["code"].FirstOrDefault() ?? "");
            id = await sessions.StartAsync(userId, tokens, asked.AskedFor);
        }
        catch (AuthAppException e)
        {
            LogCannotSignIn(Logger, e);
            await ShowFailureAsync(
                e.RefusedWith == "invalid_grant"
                    ? "認証アプリが、サインインを受け付けませんでした。"
                    : "認証アプリにつながらないか、答えを確かめられませんでした。",
                returnTo);
            return;
        }
        if (Request.Cookies[settings.SessionCookie] is { Length: > 0 } before)
        {
            await sessions.EndAsync(before);
        }
        Response.Cookies.Append(settings.SessionCookie, id, Cookie(AppSessions.Lasts));
        Response.RedirectTo(settings.Origin + returnTo);
    }

    private async Task ShowUserAsync()
    {
        var session = await signIn.FindSessionAsync(Context);
        Response.Headers.CacheControl = "no-store";
        await Response.WriteAsJsonAsync(session.User, Json.Options);
    }

    /// <summary>
    /// Ends the session, and tells where the page goes to sign out of the auth app too: else the next visit
    /// would sign the person in again.
    /// </summary>
    private async Task SignOutAsync()
    {
        signIn.RefuseOtherPages(Request);
        var nextUrl = $"{settings.AppUrl}/";
        if (Request.Cookies[settings.SessionCookie] is { Length: > 0 } id)
        {
            var idToken = await sessions.FindIdTokenAsync(id);
            await sessions.EndAsync(id);
            nextUrl = idToken is null ? nextUrl : authApp.SignOutUrl(idToken, nextUrl);
        }
        Response.Cookies.Delete(settings.SessionCookie, Cookie());
        if (Request.IsForAPage())
        {
            Response.RedirectTo(nextUrl);
            return;
        }
        Response.Headers.CacheControl = "no-store";
        await Response.WriteAsJsonAsync(new { next_url = nextUrl }, Json.Options);
    }

    private Task ShowFailureAsync(string why, string returnTo)
    {
        Response.StatusCode = StatusCodes.Status400BadRequest;
        Response.ContentType = "text/html; charset=utf-8";
        Response.Headers.CacheControl = "no-store";
        Response.Headers.ContentSecurityPolicy = "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'";
        return Response.WriteAsync($$"""
            <!DOCTYPE html>
            <html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
            <title>サインインできませんでした</title>
            <style>body{font:15px/1.7 system-ui,sans-serif;color:#0f172a;max-width:560px;margin:0 auto;padding:48px 20px}</style>
            </head><body><h1>サインインできませんでした</h1><p>{{why}}</p>
            <p><a href="{{HtmlEncoder.Default.Encode(SignInUrl(settings, returnTo))}}">もう一度サインインする</a></p></body></html>
            """);
    }

    /// <summary>One for each sign-in under way, such as those of two tabs.</summary>
    private string RequestCookie(string state) => $"{settings.SessionCookie}_{state[..Math.Min(16, state.Length)]}";

    private CookieOptions Cookie(TimeSpan? lasts = null) => new()
    {
        HttpOnly = true,
        Secure = settings.IsHttps,
        SameSite = SameSiteMode.Lax,
        Path = "/",
        MaxAge = lasts,
        IsEssential = true,
    };

    private static SignInRequest? Decode(string? value)
    {
        try
        {
            return value is null ? null : JsonSerializer.Deserialize<SignInRequest>(Base64Url.DecodeFromChars(value), Json.Options);
        }
        catch (Exception e) when (e is FormatException or JsonException)
        {
            return null;
        }
    }

    /// <summary>returnTo if it is a path of this app, or else its top: a link may not lead to another site.</summary>
    private static string PathOfApp(string? returnTo)
    {
        // Headers take only ASCII.
        var path = NotAscii().Replace(returnTo ?? "", letters => Uri.EscapeDataString(letters.Value));
        return LocalPath().IsMatch(path) ? path : "/";
    }

    [GeneratedRegex(@"[^\x00-\x7f]+")]
    private static partial Regex NotAscii();

    // Browsers read \ as /, and drop control characters.
    [GeneratedRegex(@"^/(?![/\\])[^\\\x00-\x20\x7f]{0,1500}\z")]
    private static partial Regex LocalPath();

    [LoggerMessage(LogLevel.Warning, "The auth app did not sign the person in: {Error}")]
    private static partial void LogRefused(ILogger logger, string error);

    [LoggerMessage(LogLevel.Error, "A person cannot be signed in")]
    private static partial void LogCannotSignIn(ILogger logger, Exception exception);
}
