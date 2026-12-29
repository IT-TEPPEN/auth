using System.Buffers.Text;
using System.Net.Http.Json;
using System.Text.Json;
using Microsoft.IdentityModel.JsonWebTokens;
using Microsoft.IdentityModel.Tokens;

namespace Teppen.AspNetCore.Auth;

/// <summary>Whether a token is right cannot be told.</summary>
internal sealed class NoKeysException(Exception? inner) : Exception("the auth app gives no keys", inner);

/// <summary>The keys the auth app signs standard tokens with (its ADR-021).</summary>
internal sealed class IssuerKeys(string issuerUrl, IHttpClientFactory clients, TimeProvider time) : IDisposable
{
    public const string HttpClientName = "Teppen.AspNetCore.Auth.IssuerKeys";

    private static readonly TimeSpan UseFor = TimeSpan.FromHours(1); // the auth app's Cache-Control
    // A token can name any key, so an unknown one must not ask each time.
    private static readonly TimeSpan AskAgainAfter = TimeSpan.FromMinutes(1);
    private static readonly TimeSpan RetryAfter = TimeSpan.FromSeconds(5);
    private static readonly TimeSpan ClockSkew = TimeSpan.FromSeconds(30);

    private readonly SemaphoreSlim _oneAtATime = new(1);
    private Dictionary<string, SecurityKey> _keys = [];
    private DateTimeOffset _expireAt;
    private DateTimeOffset _askAgainAt;

    /// <summary>Checks a token of the auth app for audience, and returns its claims.</summary>
    /// <exception cref="NoKeysException"></exception>
    /// <exception cref="SecurityTokenException">The token is wrong.</exception>
    public async Task<T> ReadAsync<T>(string token, string audience, Predicate<string> isType)
    {
        var handler = new JsonWebTokenHandler();
        JsonWebToken parsed;
        try
        {
            parsed = handler.ReadJsonWebToken(token);
        }
        catch (ArgumentException e)
        {
            throw new SecurityTokenException("not a token", e);
        }
        if (!isType(parsed.Typ))
        {
            throw new SecurityTokenInvalidTypeException();
        }
        var result = await handler.ValidateTokenAsync(parsed, new TokenValidationParameters
        {
            ValidIssuer = issuerUrl,
            ValidAudience = audience,
            ValidAlgorithms = [SecurityAlgorithms.RsaSha256],
            IssuerSigningKey = await FindAsync(parsed.Kid) ?? throw new SecurityTokenSignatureKeyNotFoundException(),
            ClockSkew = ClockSkew,
        });
        if (!result.IsValid)
        {
            throw result.Exception as SecurityTokenException
                ?? new SecurityTokenException("cannot be read", result.Exception);
        }
        if (!parsed.TryGetPayloadValue<long>(JwtRegisteredClaimNames.Iat, out _))
        {
            throw new SecurityTokenException("no iat");
        }
        try
        {
            return JsonSerializer.Deserialize<T>(Base64Url.DecodeFromChars(parsed.EncodedPayload), Json.Options)!;
        }
        catch (JsonException e)
        {
            throw new SecurityTokenException("a claim is missing or of another type", e);
        }
    }

    /// <returns>null if the auth app has no such key.</returns>
    internal async Task<SecurityKey?> FindAsync(string id)
    {
        await _oneAtATime.WaitAsync();
        try
        {
            var now = time.GetUtcNow();
            var expired = now >= _expireAt;
            if (!expired && _keys.TryGetValue(id, out var known))
            {
                return known;
            }
            if (now < _askAgainAt)
            {
                return expired ? throw new NoKeysException(null) : null;
            }
            _askAgainAt = now + RetryAfter;
            try
            {
                _keys = await FetchAsync();
            }
            catch (Exception e) when (e is HttpRequestException or OperationCanceledException or JsonException)
            {
                return expired ? throw new NoKeysException(e) : null;
            }
            (_expireAt, _askAgainAt) = (now + UseFor, now + AskAgainAfter);
            return _keys.GetValueOrDefault(id);
        }
        finally
        {
            _oneAtATime.Release();
        }
    }

    // It goes on when the request it is for ends: others use the keys too.
    private async Task<Dictionary<string, SecurityKey>> FetchAsync()
    {
        using var client = clients.CreateClient(HttpClientName);
        var set = await client.GetFromJsonAsync<KeySet>($"{issuerUrl}/.well-known/jwks.json", Json.Options);
        return set!.Keys.Where(key => key is { Kty: "RSA", Kid: not null, N: not null, E: not null })
            .ToDictionary(key => key.Kid!, SecurityKey (key) => new JsonWebKey { Kty = key.Kty, Kid = key.Kid, N = key.N, E = key.E });
    }

    public void Dispose() => _oneAtATime.Dispose();

    private sealed record KeySet(IReadOnlyList<Key> Keys);

    private sealed record Key(string? Kty, string? Kid, string? N, string? E);
}
