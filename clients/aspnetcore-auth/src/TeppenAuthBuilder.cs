using Microsoft.AspNetCore.Authentication;
using Microsoft.AspNetCore.Hosting;
using Microsoft.Extensions.Configuration;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.DependencyInjection.Extensions;
using Microsoft.Extensions.Logging;

namespace Teppen.AspNetCore.Auth;

public static class ServiceCollectionExtensions
{
    /// <summary>
    /// Lets in to each endpoint those that AuthorizePerson, AuthorizeSystemUser or AuthorizePersonOrSystemUser
    /// names.
    /// </summary>
    /// <param name="services"></param>
    /// <param name="configuration">
    /// Has AUTH_ISSUER_URL, and AUTH_API_IDENTIFIER if other apps call an API of this app.
    /// </param>
    public static TeppenAuthBuilder AddTeppenAuth(this IServiceCollection services, IConfiguration configuration)
    {
        var issuerUrl = configuration.ReadAll("認証アプリの利用", "AUTH_ISSUER_URL")[0];
        services.TryAddSingleton(TimeProvider.System);
        AddClient(services, IssuerKeys.HttpClientName, TimeSpan.FromSeconds(5));
        AddClient(services, OAuth2Endpoints.HttpClientName, TimeSpan.FromSeconds(10));
        services.AddSingleton(provider => new IssuerKeys(
            issuerUrl, provider.GetRequiredService<IHttpClientFactory>(), provider.GetRequiredService<TimeProvider>()));
        services.AddSingleton(provider => new OAuth2Endpoints(
            issuerUrl, provider.GetRequiredService<IHttpClientFactory>()));
        services.AddSingleton(_ => ApiSettings.Read(configuration));
        services.AddSingleton<IStartupFilter, EntranceCheck>();
        services.AddExceptionHandler<RequestRefusedHandler>();
        services.AddAuthorization();
        services.AddAuthentication(ApiHandler.Scheme)
            .AddScheme<AuthenticationSchemeOptions, ApiHandler>(ApiHandler.Scheme, null)
            .AddPolicyScheme(EntranceScheme.Name, null, options => options.ForwardDefaultSelector = EntranceScheme.Select);
        return new TeppenAuthBuilder(services, configuration);
    }

    private static void AddClient(IServiceCollection services, string name, TimeSpan timeout) =>
        services.AddHttpClient(name, client => client.Timeout = timeout)
            .ConfigurePrimaryHttpMessageHandler(() => new SocketsHttpHandler { AllowAutoRedirect = false, UseCookies = false });
}

public sealed class TeppenAuthBuilder
{
    private readonly IServiceCollection _services;
    private readonly IConfiguration _configuration;

    internal TeppenAuthBuilder(IServiceCollection services, IConfiguration configuration) =>
        (_services, _configuration) = (services, configuration);

    /// <summary>
    /// Lets people sign in to this app with the auth app. [Authorize] and RequireAuthorization then ask for it.
    /// It needs AUTH_APP_ID, AUTH_CLIENT_SECRET and AUTH_APP_URL.
    /// </summary>
    /// <param name="otherApis">Those a Person who signs in can have tokens for.</param>
    public TeppenAuthBuilder AddSignIn<TSessionStore>(params OtherApi[] otherApis)
        where TSessionStore : class, ISessionStore
    {
        _services.AddSingleton(SignInSettings.Read(_configuration, otherApis));
        _services.AddSingleton<AuthApp>();
        _services.AddSingleton(provider => new ApiTokens(
            provider.GetRequiredService<AuthApp>().TradeAsync, provider.GetRequiredService<TimeProvider>()));
        _services.TryAddScoped<ISessionStore, TSessionStore>();
        _services.AddScoped<AppSessions>();
        _services.AddScoped<SignIn>();
        _services.AddAuthentication(SignInHandler.Scheme)
            .AddScheme<AuthenticationSchemeOptions, SignInHandler>(SignInHandler.Scheme, null);
        return this;
    }

    /// <summary>
    /// For the approval of this app, which it needs to go on to other apps for those who come from one, and to
    /// call them as a system user of its own (CallAsSystemUser). It needs AUTH_APP_ID.
    /// </summary>
    /// <typeparam name="TKeyStore">One object of it serves the whole app.</typeparam>
    public TeppenAuthBuilder AddKeyStore<TKeyStore>() where TKeyStore : class, IKeyStore
    {
        _services.AddSingleton<IKeyStore, TKeyStore>();
        return AddApproval();
    }

    /// <inheritdoc cref="AddKeyStore"/>
    public TeppenAuthBuilder AddFileKeyStore(string path)
    {
        _services.AddSingleton<IKeyStore>(new FileKeyStore(path));
        return AddApproval();
    }

    private TeppenAuthBuilder AddApproval()
    {
        var appId = _configuration.ReadAll("アプリの承認", "AUTH_APP_ID")[0];
        _services.AddSingleton(provider => new AppKeyRepository(
            appId, provider.GetRequiredService<IKeyStore>(), provider.GetRequiredService<ILogger<AppKeyRepository>>()));
        _services.AddSingleton(provider => new RegisteredApp(
            appId, provider.GetRequiredService<OAuth2Endpoints>(), provider.GetRequiredService<AppKeyRepository>(),
            provider.GetRequiredService<TimeProvider>()));
        _services.AddSingleton<CallerApiTokens>();
        _services.AddSingleton(provider => new SystemUserTokens(
            provider.GetRequiredService<RegisteredApp>(), _configuration, provider.GetRequiredService<TimeProvider>()));
        _services.AddAuthentication()
            .AddScheme<AuthenticationSchemeOptions, SetupHandler>(SetupHandler.Scheme, null);
        return this;
    }
}
