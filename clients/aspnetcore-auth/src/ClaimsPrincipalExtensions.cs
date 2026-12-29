using System.Security.Claims;

namespace Teppen.AspNetCore.Auth;

public static class ClaimsPrincipalExtensions
{
    /// <exception cref="InvalidOperationException">Nobody is signed in: the endpoint does not ask for it.</exception>
    public static SignedInUser GetSignedInUser(this ClaimsPrincipal principal) =>
        principal.Identities.OfType<SignedInIdentity>().FirstOrDefault()?.User
        ?? throw new InvalidOperationException(
            "GetSignedInUser は、[Authorize] か RequireAuthorization を付けた処理の中で使ってください。");

    /// <exception cref="InvalidOperationException">No app calls: the endpoint does not ask for scopes.</exception>
    public static Caller GetCaller(this ClaimsPrincipal principal) =>
        principal.Identities.OfType<CallerIdentity>().FirstOrDefault()?.Caller
        ?? throw new InvalidOperationException("GetCaller は、RequireScopes を付けた API の中で使ってください。");
}
