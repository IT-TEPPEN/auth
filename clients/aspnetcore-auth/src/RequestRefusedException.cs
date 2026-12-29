using Microsoft.AspNetCore.Diagnostics;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.Http.Extensions;

namespace Teppen.AspNetCore.Auth;

/// <summary>The request may not go on. The app's exception handler (UseExceptionHandler) answers it.</summary>
public sealed class RequestRefusedException : Exception
{
    internal RequestRefusedException(int statusCode, string message, string? wwwAuthenticate = null) : base(message)
    {
        StatusCode = statusCode;
        WwwAuthenticate = wwwAuthenticate;
    }

    public int StatusCode { get; }

    internal string? WwwAuthenticate { get; }

    internal static RequestRefusedException NotSignedIn() =>
        new(StatusCodes.Status401Unauthorized, "サインインしていません。");

    internal Task AnswerAsync(HttpResponse response)
    {
        response.StatusCode = StatusCode;
        response.Headers.CacheControl = "no-store";
        if (WwwAuthenticate is not null)
        {
            response.Headers.WWWAuthenticate = WwwAuthenticate;
        }
        return response.WriteAsJsonAsync(new { detail = Message });
    }

    /// <summary>Who opens a page without being signed in is sent to sign in.</summary>
    internal Task AnswerPersonAsync(HttpContext context, SignInSettings settings)
    {
        if (StatusCode != StatusCodes.Status401Unauthorized
            || !HttpMethods.IsGet(context.Request.Method) || !context.Request.IsForAPage())
        {
            return AnswerAsync(context.Response);
        }
        context.Response.RedirectTo(SignInHandler.SignInUrl(settings, context.Request.GetEncodedPathAndQuery()));
        return Task.CompletedTask;
    }
}

internal sealed class RequestRefusedHandler(SignInSettings settings) : IExceptionHandler
{
    public async ValueTask<bool> TryHandleAsync(
        HttpContext httpContext, Exception exception, CancellationToken cancellationToken)
    {
        if (exception is not RequestRefusedException refused)
        {
            return false;
        }
        await refused.AnswerPersonAsync(httpContext, settings);
        return true;
    }
}

internal static class HttpExtensions
{
    /// <summary>The browser shows the answer itself, of a link or a form, not of a call of a script.</summary>
    // Not Sec-Fetch-Mode: browsers leave it out for apps on http.
    public static bool IsForAPage(this HttpRequest request) =>
        request.Headers.Accept.ToString().Contains("text/html", StringComparison.Ordinal);

    public static void RedirectTo(this HttpResponse response, string url)
    {
        response.StatusCode = StatusCodes.Status303SeeOther;
        response.Headers.CacheControl = "no-store";
        response.Headers.Location = url;
    }
}
