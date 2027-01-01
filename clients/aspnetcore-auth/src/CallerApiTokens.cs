using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.Logging;

namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Those this app goes on to the APIs of other apps with, as the person it is called for: each traded for
/// the token it was called with (the auth app's ADR-010 §2.1). Only for an approved app.
/// </summary>
internal sealed partial class CallerApiTokens(RegisteredApp app, TimeProvider time, ILogger<CallerApiTokens> logger)
{
    private readonly ApiTokens _tokens = new((token, apiIdentifier) => app.TokenAsync(
        // No scope: all that is granted there, as of who is signed in.
        key => new Dictionary<string, string>(app.ClientAssertion(key))
        {
            ["grant_type"] = "urn:ietf:params:oauth:grant-type:token-exchange",
            ["subject_token"] = token,
            ["subject_token_type"] = "urn:ietf:params:oauth:token-type:access_token",
            ["resource"] = apiIdentifier,
        }, "invalid_client"), time);

    /// <param name="token">Of a person.</param>
    /// <param name="api"></param>
    /// <exception cref="RequestRefusedException">There is no token for api to have.</exception>
    public async Task<string> GetAsync(string token, OtherApi api)
    {
        try
        {
            return await _tokens.GetAsync(token, api.Identifier);
        }
        catch (Exception e) when (e is AuthAppException or AppNotApprovedException)
        {
            LogNoToken(logger, api.Identifier, e);
            throw (e as AuthAppException)?.RefusedWith switch
            {
                "invalid_request" => new RequestRefusedException(
                    StatusCodes.Status401Unauthorized, "トークンが使えなくなっています。", "Bearer error=\"invalid_token\""),
                "invalid_target" => new RequestRefusedException(
                    StatusCodes.Status403Forbidden, "このアプリは、人の代わりにほかのアプリを使うことを許されていません。"),
                _ => new RequestRefusedException(
                    StatusCodes.Status503ServiceUnavailable, "認証アプリから、ほかのアプリを使うためのトークンを取れません。"),
            };
        }
    }

    [LoggerMessage(LogLevel.Error, "No token for the API of another app: {Api}")]
    private static partial void LogNoToken(ILogger logger, string api, Exception exception);
}
