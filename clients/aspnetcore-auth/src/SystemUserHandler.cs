using System.Net;
using System.Net.Http.Headers;
using System.Net.Http.Json;
using Microsoft.Extensions.DependencyInjection;

namespace Teppen.AspNetCore.Auth;

public static class HttpClientBuilderExtensions
{
    /// <summary>
    /// Makes the client call the API of another app as a system user of this app. It needs AddKeyStore or
    /// AddFileKeyStore after AddTeppenAuth.
    /// </summary>
    /// <param name="builder"></param>
    /// <param name="apiIdentifier">The identifier of that API, as the auth app shows it.</param>
    /// <param name="systemUserId">null: that of AUTH_SYSTEM_USER_ID.</param>
    public static IHttpClientBuilder CallAsSystemUser(
        this IHttpClientBuilder builder, string apiIdentifier, string? systemUserId = null) =>
        builder.AddHttpMessageHandler(services => new SystemUserHandler(() =>
            (services.GetService<SystemUserTokens>() ?? throw new InvalidOperationException(
                "システムユーザーとして API を呼ぶには、AddTeppenAuth に続けて AddKeyStore（アプリの鍵の置き場）が必要です。"))
            .Of(systemUserId, apiIdentifier)));
}

/// <summary>
/// Sends requests with the token, which it gets a new one of once if it is refused. It sends nothing if there
/// is no token: a request without one would hide a wrong setting.
/// </summary>
internal sealed class SystemUserHandler(Func<SystemUserToken> tokenToUse) : DelegatingHandler
{
    protected override HttpResponseMessage Send(HttpRequestMessage request, CancellationToken cancellationToken) =>
        throw new NotSupportedException("システムユーザーとして API を呼ぶには、SendAsync などの非同期のメソッドを使ってください。");

    protected override async Task<HttpResponseMessage> SendAsync(
        HttpRequestMessage request, CancellationToken cancellationToken)
    {
        var token = tokenToUse();
        var (used, uri) = (await token.GetAsync(cancellationToken), request.RequestUri);
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", used);
        var response = await base.SendAsync(request, cancellationToken);
        // After a redirect the request is another one, which .NET sent without the token.
        if (response.StatusCode != HttpStatusCode.Unauthorized || request.RequestUri != uri)
        {
            return response;
        }
        token.Discard(used);
        if (!CanBeReadAgain(request.Content))
        {
            return response;
        }
        response.Dispose();
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", await token.GetAsync(cancellationToken));
        return await base.SendAsync(request, cancellationToken);
    }

    private static bool CanBeReadAgain(HttpContent? content) => content switch
    {
        null or ByteArrayContent or ReadOnlyMemoryContent or JsonContent => true,
        MultipartContent parts => parts.All(CanBeReadAgain),
        _ => false,
    };
}
