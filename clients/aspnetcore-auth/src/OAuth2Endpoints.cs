using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Text.Json;

namespace Teppen.AspNetCore.Auth;

/// <summary>The auth app gave no answer the app can use.</summary>
public sealed class AuthAppException : Exception
{
    internal AuthAppException(string message, Exception? inner = null) : base(message, inner) { }

    private AuthAppException(string refusedWith, string? why) : base($"the auth app refused: {refusedWith}: {why}") =>
        RefusedWith = refusedWith;

    /// <summary>The error code (RFC 6749 §5.2), if it gave one.</summary>
    public string? RefusedWith { get; }

    internal static AuthAppException Refused(string with, string? why) => new(with, why);
}

internal sealed record IssuedToken(string Token, TimeSpan Lasts);

internal sealed record TokenAnswer(string? AccessToken, string? RefreshToken, string? IdToken, long? ExpiresIn)
{
    /// <exception cref="AuthAppException"></exception>
    public IssuedToken Issued() =>
        AccessToken is not null && ExpiresIn is { } lasts
            ? new IssuedToken(AccessToken, TimeSpan.FromSeconds(lasts))
            : throw new AuthAppException("no token, or without expires_in");
}

/// <summary>Those of the auth app under /oauth2.</summary>
internal sealed class OAuth2Endpoints(string issuerUrl, IHttpClientFactory clients)
{
    public const string HttpClientName = "Teppen.AspNetCore.Auth";

    public string IssuerUrl => issuerUrl;

    /// <exception cref="AuthAppException"></exception>
    public async Task<T> PostAsync<T>(
        string path, Dictionary<string, string> form, AuthenticationHeaderValue? authorization = null)
    {
        using var request = new HttpRequestMessage(HttpMethod.Post, issuerUrl + path);
        request.Headers.Authorization = authorization;
        request.Content = new FormUrlEncodedContent(form);
        return await AskAsync<T>(request);
    }

    /// <exception cref="AuthAppException"></exception>
    public async Task<T> GetAsync<T>(string path, AuthenticationHeaderValue authorization)
    {
        using var request = new HttpRequestMessage(HttpMethod.Get, issuerUrl + path);
        request.Headers.Authorization = authorization;
        return await AskAsync<T>(request);
    }

    // It does not stop when the browser goes away: the auth app may have replaced the refresh token already.
    // No exception quotes a right answer: it can hold tokens.
    private async Task<T> AskAsync<T>(HttpRequestMessage request)
    {
        using var client = clients.CreateClient(HttpClientName);
        try
        {
            using var response = await client.SendAsync(request);
            if (!response.IsSuccessStatusCode)
            {
                throw await RefusalOfAsync(response);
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

    private static async Task<AuthAppException> RefusalOfAsync(HttpResponseMessage response)
    {
        var status = (int)response.StatusCode;
        try
        {
            if (status < 500
                && await response.Content.ReadFromJsonAsync<ErrorAnswer>(Json.Options) is { Error: { } error } answer)
            {
                return AuthAppException.Refused(error, answer.ErrorDescription);
            }
        }
        catch (JsonException)
        {
            // The status tells enough.
        }
        return new AuthAppException($"status {status}");
    }

    private sealed record ErrorAnswer(string? Error, string? ErrorDescription);
}
