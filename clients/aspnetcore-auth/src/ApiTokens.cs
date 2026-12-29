using System.Collections.Concurrent;

namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Those this process holds for the APIs of other apps, each traded for the access token of a session.
/// </summary>
internal sealed class ApiTokens(AuthApp authApp, TimeProvider time)
{
    // The access token of a session is replaced as often, so what the person or the API's owner took back
    // stops here as soon as the sign-in would.
    private static readonly TimeSpan KeepFor = TimeSpan.FromMinutes(5);
    private static readonly TimeSpan RenewBefore = TimeSpan.FromMinutes(1);

    private readonly ConcurrentDictionary<(string AccessToken, string Api), (string Token, DateTimeOffset Until)> _kept = new();

    public async Task<string> GetAsync(string accessToken, string apiIdentifier)
    {
        var askedAt = time.GetUtcNow();
        if (_kept.TryGetValue((accessToken, apiIdentifier), out var kept) && askedAt < kept.Until)
        {
            return kept.Token;
        }
        var (token, lasts) = await authApp.TradeAsync(accessToken, apiIdentifier);
        foreach (var (key, _) in _kept.Where(other => askedAt >= other.Value.Until))
        {
            _kept.TryRemove(key, out _);
        }
        var usable = lasts - RenewBefore;
        _kept[(accessToken, apiIdentifier)] = (token, askedAt + (usable < KeepFor ? usable : KeepFor));
        return token;
    }
}
