namespace Teppen.AspNetCore.Auth;

/// <summary>
/// An API of another app that this app calls as the person who is signed in (the auth app's ADR-010 §2.1),
/// and the scopes it needs there.
/// </summary>
public sealed record OtherApi(string Identifier, IReadOnlyList<string> Scopes);
