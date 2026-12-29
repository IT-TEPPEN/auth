using System.Buffers.Text;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;
using Microsoft.Extensions.Logging;

namespace Teppen.AspNetCore.Auth;

/// <summary>All times are of the clock, in seconds, as every process of the app reads them.</summary>
internal sealed record Session
{
    public required SignedInUser User { get; init; }
    public required string AccessToken { get; init; }
    public required string RefreshToken { get; init; }
    public required string IdToken { get; init; }
    public required double CheckedAt { get; init; }
    public required double ExpiresAt { get; init; }

    /// <summary>
    /// One request checks at a time: a refresh token used twice stops every sign-in of the person.
    /// </summary>
    public double ClaimedUntil { get; init; }

    /// <summary>What the sign-in asked for (AuthApp.AsksFor).</summary>
    public required string AskedFor { get; init; }
}

/// <summary>Nobody is signed in any more, or has yet to be asked for something the app now needs.</summary>
internal sealed class NotSignedInException : Exception;

/// <summary>Who is signed in to this app, by the session ID in the browser's cookie.</summary>
internal sealed partial class AppSessions(
    ISessionStore store, AuthApp authApp, TimeProvider time, ILogger<AppSessions> logger)
{
    /// <summary>As long as a sign-in of the auth app lasts at most (its ADR-027 §2).</summary>
    public static readonly TimeSpan Lasts = TimeSpan.FromDays(30);

    private static readonly TimeSpan CheckAfter = TimeSpan.FromMinutes(5);
    // Longer than the requests of one check may take.
    private static readonly TimeSpan ClaimFor = TimeSpan.FromSeconds(25);
    private static readonly TimeSpan WaitForCheck = TimeSpan.FromSeconds(10);

    /// <returns>The ID of a new session.</returns>
    /// <exception cref="AuthAppException"></exception>
    public async Task<string> StartAsync(long userId, Tokens tokens, string askedFor)
    {
        var user = await authApp.ReadUserAsync(tokens.AccessToken, userId);
        var expiresAt = time.GetUtcNow() + Lasts;
        var id = RandomText(32);
        await store.AddAsync(KeyOf(id), TextOf(new Session
        {
            User = user,
            AccessToken = tokens.AccessToken,
            RefreshToken = tokens.RefreshToken,
            IdToken = tokens.IdToken,
            CheckedAt = Now(),
            ExpiresAt = expiresAt.ToUnixTimeSeconds(),
            AskedFor = askedFor,
        }), expiresAt);
        return id;
    }

    /// <returns>null if there is no such session.</returns>
    public async Task<string?> FindIdTokenAsync(string id) => Parse(await store.ReadAsync(KeyOf(id)))?.IdToken;

    public Task EndAsync(string id) => store.DeleteAsync(KeyOf(id));

    /// <returns>One whose access token is another than refusedToken.</returns>
    /// <exception cref="NotSignedInException"></exception>
    /// <exception cref="AuthAppException">The auth app cannot be asked when it has to be.</exception>
    public async Task<Session> FindAsync(string id, string? refusedToken, CancellationToken browserLeft)
    {
        var key = KeyOf(id);
        var startedAt = time.GetTimestamp();
        while (true)
        {
            var text = await store.ReadAsync(key);
            var stored = Parse(text);
            var now = Now();
            if (text is null || stored is null || now >= stored.ExpiresAt || !IncludesAll(stored.AskedFor, authApp.AsksFor))
            {
                throw new NotSignedInException();
            }
            if (now < stored.CheckedAt + CheckAfter.TotalSeconds && stored.AccessToken != refusedToken)
            {
                return stored;
            }
            if (now >= stored.ClaimedUntil)
            {
                var claimed = TextOf(Claimed(stored));
                if (await store.ReplaceAsync(key, text, claimed))
                {
                    return await CheckAsync(key, claimed, stored);
                }
                continue;
            }
            if (time.GetElapsedTime(startedAt) > WaitForCheck)
            {
                throw new AuthAppException("another request is still asking");
            }
            await Task.Delay(TimeSpan.FromMilliseconds(100), time, browserLeft);
        }
    }

    /// <summary>Asks the auth app whether the person is still signed in, and who they are now.</summary>
    /// <param name="key"></param>
    /// <param name="text">The claimed one.</param>
    /// <param name="current">What text holds without the claim.</param>
    private async Task<Session> CheckAsync(string key, string text, Session current)
    {
        try
        {
            var tokens = await authApp.RefreshAsync(current.RefreshToken);
            current = current with
            {
                AccessToken = tokens.AccessToken,
                RefreshToken = tokens.RefreshToken,
                IdToken = tokens.IdToken,
            };
            // Kept before anything else can fail: the one before may not be used again.
            var kept = TextOf(Claimed(current));
            await ReplaceAsync(key, text, kept);
            text = kept;
            var user = await authApp.ReadUserAsync(current.AccessToken, current.User.Id);
            var checkedNow = current with { User = user, CheckedAt = Now() };
            await ReplaceAsync(key, text, TextOf(checkedNow));
            return checkedNow;
        }
        catch (AuthAppException e) when (e.RefusedWith == "invalid_grant")
        {
            await store.DeleteAsync(key);
            throw new NotSignedInException();
        }
        catch (AuthAppException)
        {
            // For the next request to ask again.
            await store.ReplaceAsync(key, text, TextOf(current));
            throw;
        }
    }

    /// <exception cref="NotSignedInException">The person signed out meanwhile.</exception>
    private async Task ReplaceAsync(string key, string text, string newText)
    {
        if (!await store.ReplaceAsync(key, text, newText))
        {
            throw new NotSignedInException();
        }
    }

    private Session Claimed(Session session) => session with { ClaimedUntil = Now() + ClaimFor.TotalSeconds };

    private Session? Parse(string? text)
    {
        try
        {
            return text is null ? null : JsonSerializer.Deserialize<Session>(text, Json.Options);
        }
        catch (JsonException)
        {
            LogUnreadable(logger); // without the text, which is a secret
            return null;
        }
    }

    private double Now() => time.GetUtcNow().ToUnixTimeMilliseconds() / 1000.0;

    private static string TextOf(Session session) => JsonSerializer.Serialize(session, Json.Options);

    /// <summary>Of lists separated by spaces.</summary>
    private static bool IncludesAll(string asked, string needed) => !needed.Split(' ').Except(asked.Split(' ')).Any();

    /// <summary>Only the hash: who reads the store cannot take over a session.</summary>
    private static string KeyOf(string id) => Convert.ToHexStringLower(SHA256.HashData(Encoding.UTF8.GetBytes(id)));

    public static string RandomText(int bytes) => Base64Url.EncodeToString(RandomNumberGenerator.GetBytes(bytes));

    [LoggerMessage(LogLevel.Error, "A session in the session store cannot be read")]
    private static partial void LogUnreadable(ILogger logger);
}
