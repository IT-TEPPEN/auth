using System.Security.Cryptography;
using System.Text.Json;
using Microsoft.Extensions.Logging;

namespace Teppen.AspNetCore.Auth;

/// <param name="Approved"></param>
/// <param name="Next">The key to be approved next; the approved one stays in use until then.</param>
internal sealed record AppKeys(AppKey? Approved, AppKey? Next)
{
    public static readonly AppKeys None = new(null, null);
}

/// <summary>Keeps the app's keys in the key store, from which every process of the app goes on.</summary>
internal sealed partial class AppKeyRepository(string appId, IKeyStore store, ILogger<AppKeyRepository> logger) : IDisposable
{
    private readonly SemaphoreSlim _changing = new(1);

    /// <summary>Keys that cannot be read are no keys, and the app goes on by having a new one approved.</summary>
    public async Task<AppKeys> FindAsync()
    {
        if (await store.ReadAsync() is not { Length: > 0 } text)
        {
            return AppKeys.None;
        }
        try
        {
            var stored = JsonSerializer.Deserialize<Stored>(text, Json.Options)
                ?? throw new JsonException();
            if (stored.AppId != appId)
            {
                LogOfAnotherApp(logger, stored.AppId);
                return AppKeys.None;
            }
            return new AppKeys(Parse(stored.ApprovedKey), Parse(stored.NextKey));
        }
        catch (Exception e) when (e is JsonException or CryptographicException)
        {
            LogUnreadable(logger); // without the exception: it could quote the secret
            return AppKeys.None;
        }
    }

    /// <summary>Makes the next key unless there is one: a key an owner requested the approval of must stay.</summary>
    /// <returns>The next key as stored, whichever process made it: another would be approved in vain.</returns>
    public async Task<AppKey> FindOrMakeNextAsync()
    {
        await _changing.WaitAsync();
        try
        {
            var keys = await FindAsync();
            if (keys.Next is null)
            {
                await SaveAsync(keys with { Next = AppKey.Generate() });
            }
        }
        finally
        {
            _changing.Release();
        }
        return (await FindAsync()).Next ?? throw new InvalidOperationException(
            "アプリの鍵を保存できません。IKeyStore の WriteAsync で書いたものを、ReadAsync で読めるか確かめてください。");
    }

    /// <summary>Does nothing unless key is still the next one.</summary>
    public async Task ApproveNextAsync(AppKey key)
    {
        await _changing.WaitAsync();
        try
        {
            if (key.Is((await FindAsync()).Next))
            {
                await SaveAsync(new AppKeys(Approved: key, Next: null));
            }
        }
        finally
        {
            _changing.Release();
        }
    }

    public void Dispose() => _changing.Dispose();

    private Task SaveAsync(AppKeys keys) =>
        store.WriteAsync(JsonSerializer.Serialize(new Stored(appId, keys.Approved?.Pem, keys.Next?.Pem), Json.Options));

    private static AppKey? Parse(string? pem) => pem is null ? null : AppKey.Parse(pem);

    private sealed record Stored(string? AppId, string? ApprovedKey, string? NextKey);

    [LoggerMessage(LogLevel.Error, "The key store holds the keys of another app: {AppId}")]
    private static partial void LogOfAnotherApp(ILogger logger, string? appId);

    [LoggerMessage(LogLevel.Error, "The app's keys in the key store cannot be read")]
    private static partial void LogUnreadable(ILogger logger);
}
