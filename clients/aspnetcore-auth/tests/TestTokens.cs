using System.Net;
using System.Net.Http.Json;
using System.Security.Cryptography;
using Microsoft.IdentityModel.JsonWebTokens;
using Microsoft.IdentityModel.Tokens;

namespace Teppen.AspNetCore.Auth.Tests;

/// <summary>Those of another app that may read orders, as the auth app would sign them.</summary>
internal static class TestTokens
{
    private static readonly RsaSecurityKey Key = new(RSA.Create(2048)) { KeyId = "k1" };

    public static readonly IssuerKeys Keys = new(AppTests.Settings["AUTH_ISSUER_URL"]!, new AuthApp(), TimeProvider.System);

    public static readonly string OfPerson = Sign("12");
    public static readonly string OfSystemUser = Sign("sysuser-a1b2c3d4");

    private static string Sign(string subject) => new JsonWebTokenHandler().CreateToken(new SecurityTokenDescriptor
    {
        TokenType = "at+jwt",
        Issuer = AppTests.Settings["AUTH_ISSUER_URL"],
        Audience = AppTests.Settings["AUTH_API_IDENTIFIER"],
        Claims = new Dictionary<string, object>
        {
            ["sub"] = subject,
            ["client_id"] = "app-caller00",
            ["scope"] = "orders:read",
            ["jti"] = "jti-1",
        },
        SigningCredentials = new SigningCredentials(Key, SecurityAlgorithms.RsaSha256),
    });

    private sealed class AuthApp : HttpMessageHandler, IHttpClientFactory
    {
        public HttpClient CreateClient(string name) => new(this, disposeHandler: false);

        protected override Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken _)
        {
            var key = JsonWebKeyConverter.ConvertFromRSASecurityKey(Key);
            var keys = new[] { new { kty = "RSA", kid = Key.KeyId, n = key.N, e = key.E } };
            return Task.FromResult(new HttpResponseMessage(HttpStatusCode.OK) { Content = JsonContent.Create(new { keys }) });
        }
    }
}
