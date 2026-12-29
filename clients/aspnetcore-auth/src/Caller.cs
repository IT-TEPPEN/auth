using System.Security.Claims;

namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Who calls the app's API: another app, for a person (UserId) or as one of its system users (SystemUserId).
/// </summary>
public sealed record Caller(
    string ClientId, long? UserId, string? SystemUserId, IReadOnlyList<string> Scopes, string Jti);

internal sealed class CallerIdentity(Caller caller)
    : ClaimsIdentity([new Claim("client_id", caller.ClientId)], ApiHandler.Scheme)
{
    public Caller Caller { get; } = caller;
}
