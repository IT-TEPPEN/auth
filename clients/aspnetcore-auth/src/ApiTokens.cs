using System.Collections.Concurrent;

namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Those this process holds for the APIs of other apps, each traded for the access token of a session, or for
/// the one a caller of this app came with.
/// </summary>
/// <param name="trade">Returns the token for the API of this identifier (RFC 8693).</param>
/// <param name="time"></param>
internal sealed class ApiTokens(Func<string, string, Task<IssuedToken>> trade, TimeProvider time)
{
    // The access token of a session is replaced as often, so what the person or the API's owner took back
    // stops here as soon as the sign-in would.
    private static readonly TimeSpan KeepFor = TimeSpan.FromMinutes(5);
    internal static readonly TimeSpan RenewBefore = TimeSpan.FromMinutes(1);

    private readonly ConcurrentDictionary<(string AccessToken, string Api), (string Token, DateTimeOffset Until)> _kept = new();

    public async Task<string> GetAsync(string accessToken, string apiIdentifier)
    {
        var askedAt = time.GetUtcNow();
        if (_kept.TryGetValue((accessToken, apiIdentifier), out var kept) && askedAt < kept.Until)
        {
            return kept.Token;
        }
        var (token, lasts) = await trade(accessToken, apiIdentifier);
        foreach (var (key, _) in _kept.Where(other => askedAt >= other.Value.Until))
        {
            _kept.TryRemove(key, out _);
        }
        var usable = lasts - RenewBefore;
        _kept[(accessToken, apiIdentifier)] = (token, askedAt + (usable < KeepFor ? usable : KeepFor));
        return token;
    }
}
