using System.Net;
using System.Net.Http.Json;
using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.TestHost;
using Microsoft.Extensions.Configuration;
using Microsoft.Extensions.DependencyInjection;

namespace Teppen.AspNetCore.Auth.Tests;

/// <summary>
/// How people sign in is tested through HTTP in clients/contract. This is what it leaves to each framework:
/// how an app puts the parts together.
/// </summary>
public class AppTests
{
    internal static readonly Dictionary<string, string?> Settings = new()
    {
        ["AUTH_ISSUER_URL"] = "http://127.0.0.1:1", // nothing answers there
        ["AUTH_APP_ID"] = "app-3Fq9LmT2",
        ["AUTH_CLIENT_SECRET"] = "secret",
        ["AUTH_APP_URL"] = "https://orders.example.com",
        ["AUTH_API_IDENTIFIER"] = "https://auth.example.com/apis/api-a1b2c3d4",
    };

    private sealed class NoSessions : ISessionStore
    {
        public Task<string?> ReadAsync(string key) => Task.FromResult<string?>(null);
        public Task AddAsync(string key, string value, DateTimeOffset expiresAt) => Task.CompletedTask;
        public Task<bool> ReplaceAsync(string key, string oldValue, string newValue) => Task.FromResult(false);
        public Task DeleteAsync(string key) => Task.CompletedTask;
    }

    private sealed class KeyInMemory : IKeyStore
    {
        private string? _text;

        public Task<string?> ReadAsync() => Task.FromResult(_text);

        public Task WriteAsync(string text)
        {
            _text = text;
            return Task.CompletedTask;
        }
    }

    private static async Task<HttpClient> RunAsync(
        Action<WebApplicationBuilder> configure, Action<WebApplication> map)
    {
        var builder = WebApplication.CreateBuilder();
        builder.WebHost.UseTestServer();
        builder.Configuration.AddInMemoryCollection(Settings);
        configure(builder);
        var app = builder.Build();
        map(app);
        await app.StartAsync();
        return app.GetTestClient();
    }

    private static string Challenge(HttpResponseMessage response) => response.Headers.WwwAuthenticate.ToString();

    private static void AddAll(WebApplicationBuilder builder)
    {
        builder.Services.AddTeppenAuth(builder.Configuration).AddSignIn<NoSessions>().AddKeyStore<KeyInMemory>();
        builder.Services.AddControllers().AddApplicationPart(typeof(OrdersController).Assembly);
        builder.Services.AddSingleton<IssuerKeys>(TestTokens.Keys);
    }

    private static async Task<HttpStatusCode> StatusAsync(HttpClient client, string path, string? token = null)
    {
        using var request = new HttpRequestMessage(HttpMethod.Get, path);
        if (token is not null)
        {
            request.Headers.Add("Authorization", $"Bearer {token}");
        }
        return (await client.SendAsync(request)).StatusCode;
    }

    [Fact]
    public async Task An_app_that_asks_everybody_to_sign_in()
    {
        var client = await RunAsync(
            builder =>
            {
                AddAll(builder);
                builder.Services.AddAuthorizationBuilder()
                    .SetFallbackPolicy(new AuthorizationPolicyBuilder().RequireAuthenticatedUser().Build());
            },
            app =>
            {
                app.MapGet("/orders", () => "orders");
                app.MapGet("/api/orders", () => "orders").AuthorizePerson("orders:read");
            });

        Assert.Equal(HttpStatusCode.SeeOther, await StatusAsync(client, "/auth/sign-in"));
        Assert.Equal(HttpStatusCode.OK, await StatusAsync(client, "/auth-setup/jwks.json"));
        Assert.Equal(HttpStatusCode.Unauthorized, await StatusAsync(client, "/orders", TestTokens.OfPerson));
        Assert.Equal(HttpStatusCode.OK, await StatusAsync(client, "/api/orders", TestTokens.OfPerson));
    }

    [Fact]
    public async Task An_app_only_for_other_apps_needs_no_sign_in()
    {
        var client = await RunAsync(
            builder => builder.Services.AddTeppenAuth(builder.Configuration),
            app =>
            {
                app.MapGet("/named", () => "orders").AuthorizePerson("orders:read");
                app.MapGet("/unnamed", () => "orders").RequireAuthorization();
            });
        client.DefaultRequestHeaders.Add("Accept", "text/html");

        Assert.Equal("Bearer", Challenge(await client.GetAsync("/named")));
        Assert.Equal(HttpStatusCode.Unauthorized, await StatusAsync(client, "/unnamed", TestTokens.OfPerson));
    }

    [Fact]
    public async Task What_is_closest_to_an_endpoint_counts()
    {
        var client = await RunAsync(AddAll, app =>
        {
            var group = app.MapGroup("/group").AuthorizePerson("orders:read");
            group.MapGet("/people", (Person who) => who.Id);
            group.MapGet("/batch", (SystemUser who) => who.Id).AuthorizeSystemUser("orders:read");
            app.MapControllers().AuthorizePerson();
        });

        async Task Check(string path, HttpStatusCode person, HttpStatusCode systemUser) => Assert.Equal(
            (path, person, systemUser),
            (path, await StatusAsync(client, path, TestTokens.OfPerson), await StatusAsync(client, path, TestTokens.OfSystemUser)));

        await Check("/group/people", HttpStatusCode.OK, HttpStatusCode.Forbidden);
        await Check("/group/batch", HttpStatusCode.Forbidden, HttpStatusCode.OK);
        await Check("/controller/people", HttpStatusCode.OK, HttpStatusCode.Forbidden);
        await Check("/controller/batch", HttpStatusCode.Forbidden, HttpStatusCode.OK);
        await Check("/plain", HttpStatusCode.Unauthorized, HttpStatusCode.Unauthorized);
    }

    [Fact]
    public async Task A_controller_takes_who_calls_next_to_a_body()
    {
        var client = await RunAsync(AddAll, app => app.MapControllers());
        client.DefaultRequestHeaders.Add("Authorization", $"Bearer {TestTokens.OfPerson}");

        var answer = await client.PostAsJsonAsync("/controller/people", new Order("bread"));

        Assert.Equal("12 bread", await answer.Content.ReadAsStringAsync());
    }

    [Fact]
    public async Task An_app_that_lets_everybody_in_by_default_still_checks_whom_an_endpoint_names()
    {
        var client = await RunAsync(
            builder =>
            {
                AddAll(builder);
                builder.Services.AddAuthorizationBuilder()
                    .SetDefaultPolicy(new AuthorizationPolicyBuilder().RequireAssertion(_ => true).Build());
            },
            app => app.MapGet("/orders", () => "orders").AuthorizePerson("orders:read"));

        Assert.Equal(HttpStatusCode.Unauthorized, await StatusAsync(client, "/orders"));
        Assert.Equal(HttpStatusCode.Forbidden, await StatusAsync(client, "/orders", TestTokens.OfSystemUser));
    }

    public static TheoryData<string, Action<WebApplication>> WrongEndpoints => new()
    {
        { "Person を受け取りますが", app => app.MapGet("/", (Person who) => who.Id) },
        { "Person を受け取りますが", app => app.MapGet("/", (Person who) => who.Id).RequireAuthorization() },
        { "Person を受け取りますが", app => app.MapGet("/", (Person who) => who.Id).AuthorizeSystemUser("orders:read") },
        { "Person を受け取りますが", app => app.MapGet("/", (Person who) => who.Id).AuthorizePersonOrSystemUser("orders:read") },
        { "Person を受け取りますが", app => app.MapGet("/", (Person who) => who.Id).AuthorizePerson("orders:read").AllowAnonymous() },
        { "1 つだけ", app => app.MapGet("/", [AuthorizePerson, AuthorizeSystemUser("orders:read")] () => "") },
        { "空のスコープ", app => app.MapGet("/", () => "").AuthorizePerson("") },
        { "AddSignIn", app => app.MapGet("/", () => "").AuthorizePerson() },
        { "AUTH_API_IDENTIFIER", app =>
            {
                app.Configuration["AUTH_API_IDENTIFIER"] = "";
                app.MapGet("/", () => "").AuthorizePerson("orders:read");
            } },
    };

    [Theory]
    [MemberData(nameof(WrongEndpoints))]
    public async Task Does_not_start_with_an_endpoint_that_cannot_let_in_whom_it_is_for(
        string why, Action<WebApplication> map)
    {
        var e = await Assert.ThrowsAnyAsync<Exception>(
            () => RunAsync(builder => builder.Services.AddTeppenAuth(builder.Configuration), map));

        Assert.Contains(why, e.Message);
    }

    [Theory]
    [InlineData("orders.example.com")]
    [InlineData("https://orders.example.com/")]
    [InlineData("ftp://orders.example.com")]
    [InlineData("https://orders.example.com?a=1")]
    [InlineData("")]
    public void Does_not_start_with_a_wrong_url_of_the_app(string appUrl)
    {
        var configuration = Configuration(("AUTH_APP_URL", appUrl));

        var e = Assert.Throws<InvalidOperationException>(
            () => new ServiceCollection().AddTeppenAuth(configuration).AddSignIn<NoSessions>());
        Assert.Contains("AUTH_APP_URL", e.Message);
    }

    [Theory]
    [InlineData("https://Orders.example.com:443", "https://orders.example.com")]
    [InlineData("http://orders.example.com:8080", "http://orders.example.com:8080")]
    public void Knows_its_pages_as_browsers_name_them(string appUrl, string origin) =>
        Assert.Equal(origin, SignInSettings.Read(Configuration(("AUTH_APP_URL", appUrl)), []).Origin);

    [Fact]
    public void Says_which_settings_are_missing()
    {
        var configuration = Configuration(("AUTH_APP_ID", null), ("AUTH_CLIENT_SECRET", ""));

        var e = Assert.Throws<InvalidOperationException>(
            () => new ServiceCollection().AddTeppenAuth(configuration).AddSignIn<NoSessions>());
        Assert.Contains("AUTH_APP_ID・AUTH_CLIENT_SECRET", e.Message);
    }

    private static IConfiguration Configuration(params (string Name, string? Value)[] changes) =>
        new ConfigurationBuilder()
            .AddInMemoryCollection(Settings)
            .AddInMemoryCollection(changes.ToDictionary(change => change.Name, change => change.Value))
            .Build();
}

public sealed record Order(string Item);

[ApiController]
[AuthorizePerson("orders:read")]
[Route("controller")]
public class OrdersController : ControllerBase
{
    [HttpGet("people")]
    public long ShowPerson(Person who) => who.Id;

    [HttpPost("people")]
    public string AddOrder(Person who, Order order) => $"{who.Id} {order.Item}";

    [HttpGet("batch"), AuthorizeSystemUser("orders:read")]
    public string RunBatch(SystemUser who) => who.Id;
}

[ApiController]
public class PlainController : ControllerBase
{
    [HttpGet("plain")]
    public string Show() => "";
}
