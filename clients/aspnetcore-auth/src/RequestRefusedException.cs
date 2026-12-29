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

    /// <summary>Signing in would let the person in.</summary>
    private bool AsksToSignIn { get; init; }

    internal static RequestRefusedException NotSignedIn() =>
        new(StatusCodes.Status401Unauthorized, "サインインしていません。") { AsksToSignIn = true };

    /// <param name="context"></param>
    /// <param name="signIn">Who opens a page without being signed in is sent there. null: nobody is.</param>
    internal Task AnswerAsync(HttpContext context, SignInSettings? signIn = null)
    {
        var (request, response) = (context.Request, context.Response);
        if (signIn is not null && AsksToSignIn && HttpMethods.IsGet(request.Method) && request.IsForAPage())
        {
            response.RedirectTo(SignInHandler.SignInUrl(signIn, request.GetEncodedPathAndQuery()));
            return Task.CompletedTask;
        }
        response.StatusCode = StatusCode;
        response.Headers.CacheControl = "no-store";
        if (WwwAuthenticate is not null)
        {
            response.Headers.WWWAuthenticate = WwwAuthenticate;
        }
        return response.WriteAsJsonAsync(new { detail = Message });
    }
}

internal sealed class RequestRefusedHandler(SignInSettings? signIn = null) : IExceptionHandler
{
    public async ValueTask<bool> TryHandleAsync(
        HttpContext httpContext, Exception exception, CancellationToken cancellationToken)
    {
        if (exception is not RequestRefusedException refused)
        {
            return false;
        }
        await refused.AnswerAsync(httpContext, signIn);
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

    public static Task WritePageAsync(this HttpResponse response, int status, string html)
    {
        response.StatusCode = status;
        response.ContentType = "text/html; charset=utf-8";
        response.Headers.CacheControl = "no-store";
        response.Headers.ContentSecurityPolicy = "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'";
        return response.WriteAsync(html);
    }
}
