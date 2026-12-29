using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.Logging;

namespace Teppen.AspNetCore.Auth;

/// <summary>What a request may do as the person whose cookie it brings.</summary>
internal sealed partial class SignIn(
    SignInSettings settings, AppSessions sessions, ApiTokens apiTokens, ILogger<SignIn> logger)
{
    /// <exception cref="RequestRefusedException"></exception>
    public async Task<Session> FindSessionAsync(HttpContext context, string? refusedToken = null)
    {
        var request = context.Request;
        if (request.Cookies[settings.SessionCookie] is not { Length: > 0 } id)
        {
            throw RequestRefusedException.NotSignedIn();
        }
        if (!HttpMethods.IsGet(request.Method) && !HttpMethods.IsHead(request.Method) && !HttpMethods.IsOptions(request.Method))
        {
            RefuseOtherPages(request);
        }
        try
        {
            return await sessions.FindAsync(id, refusedToken, context.RequestAborted);
        }
        catch (NotSignedInException)
        {
            throw RequestRefusedException.NotSignedIn();
        }
        catch (AuthAppException e)
        {
            LogCannotTell(logger, e);
            throw new RequestRefusedException(
                StatusCodes.Status503ServiceUnavailable, "認証アプリに、サインインを確かめられません。");
        }
    }

    /// <summary>
    /// The browser sends the cookie also with what a page of another app on the domain makes it send.
    /// </summary>
    /// <exception cref="RequestRefusedException"></exception>
    public void RefuseOtherPages(HttpRequest request)
    {
        if (request.Headers.Origin != settings.Origin)
        {
            throw new RequestRefusedException(
                StatusCodes.Status403Forbidden, "このアプリの画面からの呼び出しではありません。");
        }
    }

    /// <exception cref="RequestRefusedException"></exception>
    public async Task<string> GetApiTokenAsync(HttpContext context, OtherApi api)
    {
        if (!settings.OtherApis.Any(known => known.Identifier == api.Identifier))
        {
            throw new ArgumentException($"{api.Identifier} は、サインインのときに頼む API に入っていません。", nameof(api));
        }
        var session = await FindSessionAsync(context);
        try
        {
            try
            {
                return await apiTokens.GetAsync(session.AccessToken, api.Identifier);
            }
            catch (AuthAppException e) when (e.RefusedWith == "invalid_request")
            {
                // The access token is no longer taken: the sign-in may be over.
                session = await FindSessionAsync(context, session.AccessToken);
                return await apiTokens.GetAsync(session.AccessToken, api.Identifier);
            }
        }
        catch (AuthAppException e)
        {
            LogNoApiToken(logger, api.Identifier, e);
            throw e.RefusedWith == "invalid_target"
                ? new RequestRefusedException(
                    StatusCodes.Status403Forbidden, "このアプリは、あなたの代わりにほかのアプリを使うことを許されていません。")
                : new RequestRefusedException(
                    StatusCodes.Status503ServiceUnavailable, "認証アプリから、ほかのアプリを使うためのトークンを取れません。");
        }
    }

    [LoggerMessage(LogLevel.Error, "Cannot tell whether a person is still signed in")]
    private static partial void LogCannotTell(ILogger logger, Exception exception);

    [LoggerMessage(LogLevel.Error, "No token for the API of another app: {Api}")]
    private static partial void LogNoApiToken(ILogger logger, string api, Exception exception);
}
