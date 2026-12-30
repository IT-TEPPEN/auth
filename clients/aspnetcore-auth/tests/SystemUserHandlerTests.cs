using System.Net;
using System.Text;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Hosting;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.Configuration;
using Microsoft.Extensions.DependencyInjection;

namespace Teppen.AspNetCore.Auth.Tests;

/// <summary>That the auth app gives the tokens is tested through HTTP in clients/contract.</summary>
public class SystemUserHandlerTests
{
    private sealed class Clock : TimeProvider
    {
        public DateTimeOffset Now { get; set; } = DateTimeOffset.UnixEpoch.AddYears(60);
        public override DateTimeOffset GetUtcNow() => Now;
    }

    /// <summary>Gives token-1, token-2 and so on.</summary>
    private sealed class Issuer
    {
        private int _given;

        public Exception? FailsWith { get; set; }

        public async Task<IssuedToken> IssueAsync()
        {
            await Task.Yield();
            return FailsWith is null
                ? new IssuedToken($"token-{Interlocked.Increment(ref _given)}", TimeSpan.FromHours(1))
                : throw FailsWith;
        }
    }

    /// <summary>Refuses the tokens in refused, and answers the others with the body of the request.</summary>
    private sealed class Api(params string[] refused) : HttpMessageHandler
    {
        public List<string?> Sent { get; } = [];

        protected override async Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken cancellationToken)
        {
            var body = request.Content is null ? "" : await request.Content.ReadAsStringAsync(cancellationToken);
            Sent.Add(request.Headers.Authorization?.Parameter);
            return refused.Contains(Sent[^1])
                ? new HttpResponseMessage(HttpStatusCode.Unauthorized)
                : new HttpResponseMessage { Content = new StringContent(body) };
        }
    }

    private static HttpClient Client(Issuer issuer, HttpMessageHandler api)
    {
        var token = new SystemUserToken(issuer.IssueAsync, TimeProvider.System);
        return new HttpClient(new SystemUserHandler(() => token) { InnerHandler = api })
        {
            BaseAddress = new Uri("https://stock.example.com"),
        };
    }

    [Fact]
    public async Task Uses_one_token_until_just_before_it_expires()
    {
        var clock = new Clock();
        var token = new SystemUserToken(new Issuer().IssueAsync, clock);

        async Task Expect(string expected) => Assert.Equal(
            [expected, expected, expected],
            await Task.WhenAll(Enumerable.Range(0, 3).Select(_ => token.GetAsync(CancellationToken.None))));

        await Expect("token-1");
        clock.Now += TimeSpan.FromSeconds(3600 - 61);
        await Expect("token-1");
        clock.Now += TimeSpan.FromSeconds(1);
        await Expect("token-2");
    }

    [Fact]
    public async Task Sends_the_same_request_again_with_a_new_token()
    {
        var api = new Api("token-1");

        var answer = await Client(new Issuer(), api).PostAsync("/items", new StringContent("new"));

        Assert.Equal("new", await answer.Content.ReadAsStringAsync());
        Assert.Equal(["token-1", "token-2"], api.Sent);
    }

    [Fact]
    public async Task Gives_up_after_one_more_try()
    {
        var api = new Api("token-1", "token-2");

        Assert.Equal(HttpStatusCode.Unauthorized, (await Client(new Issuer(), api).GetAsync("/items")).StatusCode);
        Assert.Equal(2, api.Sent.Count);
    }

    [Fact]
    public async Task A_stream_is_not_sent_again()
    {
        var api = new Api("token-1");
        var client = Client(new Issuer(), api);
        Task<HttpResponseMessage> SendAsync() => client.PostAsync(
            "/items", new MultipartFormDataContent { new StreamContent(new MemoryStream(Encoding.UTF8.GetBytes("new"))) });

        Assert.Equal(HttpStatusCode.Unauthorized, (await SendAsync()).StatusCode);
        Assert.Equal(HttpStatusCode.OK, (await SendAsync()).StatusCode);
        Assert.Equal(["token-1", "token-2"], api.Sent);
    }

    [Fact]
    public async Task Sends_nothing_without_a_token_and_asks_again_the_next_time()
    {
        var (api, issuer) = (new Api(), new Issuer { FailsWith = new AppNotApprovedException("app-a", "https://auth.example.com") });
        var client = Client(issuer, api);

        await Assert.ThrowsAsync<AppNotApprovedException>(() => client.GetAsync("/items"));
        issuer.FailsWith = null;
        await client.GetAsync("/items");

        Assert.Equal(["token-1"], api.Sent);
    }

    [Fact]
    public async Task Where_a_redirect_leads_to_does_not_see_the_token()
    {
        var builder = WebApplication.CreateSlimBuilder();
        builder.WebHost.UseUrls("http://127.0.0.1:0");
        await using var app = builder.Build();
        var tokens = new List<string>();
        app.MapGet("/items", (HttpRequest request) =>
        {
            tokens.Add(request.Headers.Authorization.ToString());
            return Results.Redirect($"http://localhost:{request.Host.Port}/elsewhere");
        });
        app.MapGet("/elsewhere", (HttpRequest request) =>
        {
            tokens.Add(request.Headers.Authorization.ToString());
            return Results.Unauthorized();
        });
        await app.StartAsync();
        var client = Client(new Issuer(), new SocketsHttpHandler { UseProxy = false });

        var answer = await client.GetAsync($"{app.Urls.Single()}/items");

        Assert.Equal(HttpStatusCode.Unauthorized, answer.StatusCode);
        Assert.Equal(["Bearer token-1", ""], tokens);
    }

    [Theory]
    [InlineData("AddKeyStore", false)]
    [InlineData("AUTH_SYSTEM_USER_ID", true)]
    public async Task Tells_what_is_missing_only_when_it_is_used(string missing, bool hasKeyStore)
    {
        var configuration = new ConfigurationBuilder().AddInMemoryCollection(AppTests.Settings).Build();
        var services = new ServiceCollection().AddLogging();
        var auth = services.AddTeppenAuth(configuration);
        if (hasKeyStore)
        {
            auth.AddFileKeyStore("app-key.json");
        }
        services.AddHttpClient("stock").CallAsSystemUser("https://auth.example.com/apis/api-stock001");
        await using var provider = services.BuildServiceProvider();
        var client = provider.GetRequiredService<IHttpClientFactory>().CreateClient("stock");

        var e = await Assert.ThrowsAsync<InvalidOperationException>(() => client.GetAsync("https://stock.example.com"));

        Assert.Contains(missing, e.Message);
    }
}
