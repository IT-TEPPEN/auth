using System.Net;
using System.Net.Http.Json;

namespace Teppen.AspNetCore.Auth.Tests;

public class IssuerKeysTests
{
    private sealed class Clock : TimeProvider
    {
        public DateTimeOffset Now { get; set; } = DateTimeOffset.UnixEpoch.AddYears(60);
        public override DateTimeOffset GetUtcNow() => Now;
    }

    private sealed class AuthAppKeys : HttpMessageHandler, IHttpClientFactory
    {
        public string[] Served { get; set; } = [];
        public bool Down { get; set; }
        public int Asked { get; private set; }

        public HttpClient CreateClient(string name) => new(this, disposeHandler: false);

        protected override Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken _)
        {
            Asked++;
            var keys = Served.Select(id => new { kty = "RSA", kid = id, n = "AQAB", e = "AQAB" });
            return Task.FromResult(Down
                ? new HttpResponseMessage(HttpStatusCode.BadGateway)
                : new HttpResponseMessage { Content = JsonContent.Create(new { keys }) });
        }
    }

    [Fact]
    public async Task Follows_the_keys_of_the_auth_app()
    {
        var clock = new Clock();
        var authApp = new AuthAppKeys();
        using var keys = new IssuerKeys("https://auth.example.com", authApp, clock);

        // After this long, with these keys served (null: the auth app is down), the key is found (null:
        // cannot be told), and the auth app was asked so many times.
        async Task Check(string what, int seconds, string[]? served, string id, bool? found, int asked)
        {
            clock.Now += TimeSpan.FromSeconds(seconds);
            (authApp.Served, authApp.Down) = (served ?? [], served is null);
            bool? actual;
            try
            {
                actual = await keys.FindAsync(id) is not null;
            }
            catch (NoKeysException)
            {
                actual = null;
            }
            Assert.Equal((what, found, asked), (what, actual, authApp.Asked));
        }

        await Check("nothing is known yet", 0, null, "k1", null, 1);
        await Check("not asked again at once", 4, ["k1"], "k1", null, 1);
        await Check("asked again soon", 1, ["k1"], "k1", true, 2);
        await Check("a made-up key asks nothing", 0, ["k1"], "made-up", false, 2);
        await Check("a new key", 60, ["k1", "k2"], "k2", true, 3);
        await Check("the keys hold while the auth app is down", 59 * 60, null, "k1", true, 3);
        await Check("an unknown key then", 0, null, "k3", false, 4);
        await Check("but not for ever", 60, null, "k1", null, 5);
        await Check("a key that was withdrawn", 60, ["k2"], "k1", false, 6);
    }
}
