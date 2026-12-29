using Microsoft.AspNetCore.Authentication;
using Microsoft.Extensions.Configuration;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.DependencyInjection.Extensions;

namespace Teppen.AspNetCore.Auth;

public static class ServiceCollectionExtensions
{
    /// <summary>
    /// Lets people sign in with the auth app. [Authorize] and RequireAuthorization then ask for it.
    /// </summary>
    /// <param name="services"></param>
    /// <param name="configuration">Has AUTH_ISSUER_URL, AUTH_APP_ID, AUTH_CLIENT_SECRET and AUTH_APP_URL.</param>
    /// <param name="otherApis">Those the app calls as the person who is signed in (GetApiTokenAsync).</param>
    public static IServiceCollection AddTeppenSignIn<TSessionStore>(
        this IServiceCollection services, IConfiguration configuration, params OtherApi[] otherApis)
        where TSessionStore : class, ISessionStore
    {
        var settings = SignInSettings.Read(configuration, otherApis);
        services.AddIssuerKeys(settings.IssuerUrl);
        services.AddClient(AuthApp.HttpClientName, TimeSpan.FromSeconds(10));
        services.AddSingleton(settings);
        services.AddSingleton<AuthApp>();
        services.AddSingleton<ApiTokens>();
        services.TryAddScoped<ISessionStore, TSessionStore>();
        services.AddScoped<AppSessions>();
        services.AddScoped<SignIn>();
        services.AddExceptionHandler<RequestRefusedHandler>();
        services.AddAuthorization();
        services.AddAuthentication(SignInHandler.Scheme)
            .AddScheme<AuthenticationSchemeOptions, SignInHandler>(SignInHandler.Scheme, null);
        return services;
    }

    /// <summary>Lets other apps call the APIs that have RequireScopes.</summary>
    /// <param name="services"></param>
    /// <param name="configuration">Has AUTH_ISSUER_URL and AUTH_API_IDENTIFIER.</param>
    public static IServiceCollection AddTeppenApi(this IServiceCollection services, IConfiguration configuration)
    {
        var settings = ApiSettings.Read(configuration);
        services.AddIssuerKeys(settings.IssuerUrl);
        services.AddSingleton(settings);
        services.AddAuthorization();
        services.AddAuthentication()
            .AddScheme<AuthenticationSchemeOptions, ApiHandler>(ApiHandler.Scheme, null);
        return services;
    }

    private static void AddIssuerKeys(this IServiceCollection services, string issuerUrl)
    {
        services.TryAddSingleton(TimeProvider.System);
        services.AddClient(IssuerKeys.HttpClientName, TimeSpan.FromSeconds(5));
        services.TryAddSingleton(provider => new IssuerKeys(
            issuerUrl, provider.GetRequiredService<IHttpClientFactory>(), provider.GetRequiredService<TimeProvider>()));
    }

    private static void AddClient(this IServiceCollection services, string name, TimeSpan timeout) =>
        services.AddHttpClient(name, client => client.Timeout = timeout)
            .ConfigurePrimaryHttpMessageHandler(() => new SocketsHttpHandler { AllowAutoRedirect = false, UseCookies = false });
}
