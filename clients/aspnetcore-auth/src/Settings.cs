using Microsoft.Extensions.Configuration;

namespace Teppen.AspNetCore.Auth;

internal sealed record SignInSettings(
    string IssuerUrl, string AppId, string ClientSecret, string AppUrl, IReadOnlyList<OtherApi> OtherApis)
{
    /// <summary>As browsers write it in the Origin header (RFC 6454 §6.2).</summary>
    public string Origin { get; } = OriginOf(AppUrl);

    public bool IsHttps => Origin.StartsWith("https://", StringComparison.Ordinal);

    // With __Host- no other host of the domain can set it.
    public string SessionCookie => $"{(IsHttps ? "__Host-" : "")}teppen_auth_{AppId}";

    public static SignInSettings Read(IConfiguration configuration, IReadOnlyList<OtherApi> otherApis)
    {
        var values = configuration.ReadAll(
            "サインイン", "AUTH_ISSUER_URL", "AUTH_APP_ID", "AUTH_CLIENT_SECRET", "AUTH_APP_URL");
        return new SignInSettings(values[0], values[1], values[2], values[3], otherApis);
    }

    private static string OriginOf(string appUrl)
    {
        if (!Uri.TryCreate(appUrl, UriKind.Absolute, out var url)
            || (url.Scheme != Uri.UriSchemeHttp && url.Scheme != Uri.UriSchemeHttps)
            || url.Query != "" || url.Fragment != "" || appUrl.EndsWith('/'))
        {
            throw new InvalidOperationException(
                $"AUTH_APP_URL は、http か https の URL を、末尾の / なしで設定してください: {appUrl}");
        }
        return url.GetLeftPart(UriPartial.Authority);
    }
}

internal sealed record ApiSettings(string IssuerUrl, string Identifier)
{
    public static ApiSettings Read(IConfiguration configuration)
    {
        var values = configuration.ReadAll("ほかのアプリへの API の提供", "AUTH_ISSUER_URL", "AUTH_API_IDENTIFIER");
        return new ApiSettings(values[0], values[1]);
    }
}

file static class ConfigurationExtensions
{
    public static string[] ReadAll(this IConfiguration configuration, string what, params string[] names)
    {
        var missing = names.Where(name => string.IsNullOrEmpty(configuration[name])).ToArray();
        return missing.Length == 0
            ? [.. names.Select(name => configuration[name]!)]
            : throw new InvalidOperationException($"{what}には、環境変数 {string.Join("・", missing)} が必要です。");
    }
}
