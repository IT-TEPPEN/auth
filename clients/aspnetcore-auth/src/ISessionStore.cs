namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Where the app keeps who is signed in: texts, which are secrets, by key. Every process of the app uses
/// the same place. No call may be part of a transaction of the app.
/// </summary>
public interface ISessionStore
{
    /// <returns>null if there is none.</returns>
    Task<string?> ReadAsync(string key);

    /// <param name="key"></param>
    /// <param name="value"></param>
    /// <param name="expiresAt">After this, the app may delete it.</param>
    Task AddAsync(string key, string value, DateTimeOffset expiresAt);

    /// <summary>Atomic: writes newValue only where the value is still oldValue.</summary>
    /// <returns>Whether it did.</returns>
    Task<bool> ReplaceAsync(string key, string oldValue, string newValue);

    Task DeleteAsync(string key);
}
