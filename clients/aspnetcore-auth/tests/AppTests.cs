using System.Net;
using System.Security.Claims;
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
    private static readonly Dictionary<string, string?> Settings = new()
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

    [Fact]
    public async Task An_app_that_asks_everybody_to_sign_in()
    {
        var client = await RunAsync(
            builder =>
            {
                builder.Services.AddTeppenSignIn<NoSessions>(builder.Configuration);
                builder.Services.AddTeppenApi(builder.Configuration);
                builder.Services.AddAuthorizationBuilder()
                    .SetFallbackPolicy(new AuthorizationPolicyBuilder().RequireAuthenticatedUser().Build());
            },
            app =>
            {
                app.MapGet("/orders", () => "orders");
                app.MapGet("/api/orders", () => "orders").RequireScopes("orders:read");
            });

        Assert.Equal(HttpStatusCode.SeeOther, (await client.GetAsync("/auth/sign-in")).StatusCode);
        Assert.Equal(HttpStatusCode.Unauthorized, (await client.GetAsync("/orders")).StatusCode);
        Assert.Equal("Bearer", Challenge(await client.GetAsync("/api/orders")));
    }

    [Fact]
    public async Task An_api_that_names_no_scopes_lets_nobody_in()
    {
        var client = await RunAsync(
            builder => builder.Services.AddTeppenApi(builder.Configuration),
            app =>
            {
                app.MapGet("/named", () => "orders").RequireScopes("orders:read");
                app.MapGet("/unnamed", () => "orders").RequireAuthorization();
            });
        client.DefaultRequestHeaders.Add("Authorization", "Bearer x.y.z");

        Assert.Equal("""Bearer error="invalid_token" """.Trim(), Challenge(await client.GetAsync("/named")));
        // The token is not even looked at, right or wrong.
        Assert.Equal("Bearer", Challenge(await client.GetAsync("/unnamed")));
    }

    [Fact]
    public async Task Controllers_say_it_with_attributes()
    {
        var client = await RunAsync(
            builder =>
            {
                builder.Services.AddTeppenSignIn<NoSessions>(builder.Configuration);
                builder.Services.AddTeppenApi(builder.Configuration);
                builder.Services.AddControllers().AddApplicationPart(typeof(OrdersController).Assembly);
            },
            app => app.MapControllers());

        var orders = await client.GetAsync("/controller/orders");
        Assert.Equal((HttpStatusCode.Unauthorized, ""), (orders.StatusCode, Challenge(orders)));
        Assert.Equal("Bearer", Challenge(await client.GetAsync("/controller/api/orders")));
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
            () => new ServiceCollection().AddTeppenSignIn<NoSessions>(configuration));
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
            () => new ServiceCollection().AddTeppenSignIn<NoSessions>(configuration));
        Assert.Contains("AUTH_APP_ID・AUTH_CLIENT_SECRET", e.Message);
    }

    [Fact]
    public void Nobody_is_known_where_nobody_was_asked()
    {
        var anonymous = new ClaimsPrincipal(new ClaimsIdentity());

        Assert.Throws<InvalidOperationException>(() => anonymous.GetSignedInUser());
        Assert.Throws<InvalidOperationException>(() => anonymous.GetCaller());
    }

    private static IConfiguration Configuration(params (string Name, string? Value)[] changes) =>
        new ConfigurationBuilder()
            .AddInMemoryCollection(Settings)
            .AddInMemoryCollection(changes.ToDictionary(change => change.Name, change => change.Value))
            .Build();
}

[ApiController]
[Authorize]
[Route("controller")]
public class OrdersController : ControllerBase
{
    [HttpGet("orders")]
    public long ShowUser() => User.GetSignedInUser().Id;

    [HttpGet("api/orders")]
    [RequireScopes("orders:read")]
    public string ShowCaller() => User.GetCaller().ClientId;
}
