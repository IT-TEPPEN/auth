using System.Globalization;
using System.Security.Claims;

namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Who is signed in, as the auth app said within the last minutes. All but Id can be null for a person who
/// has not registered a profile on the auth app; Organizations also until an owner of the app requests
/// own-organization:read.
/// </summary>
public sealed record SignedInUser(
    long Id,
    string? Email,
    string? Name,
    string? LastName,
    string? FirstName,
    string? EmployeeNum,
    string? PhsNumber,
    IReadOnlyList<UserOrganization>? Organizations);

public sealed record UserOrganization(long Id, string Name, string FullName);

internal sealed class SignedInIdentity(SignedInUser user) : ClaimsIdentity(ClaimsOf(user), SignInHandler.Scheme)
{
    public SignedInUser User { get; } = user;

    private static IEnumerable<Claim> ClaimsOf(SignedInUser user)
    {
        yield return new Claim(ClaimTypes.NameIdentifier, user.Id.ToString(CultureInfo.InvariantCulture));
        if (user.Name is not null)
        {
            yield return new Claim(ClaimTypes.Name, user.Name);
        }
        if (user.Email is not null)
        {
            yield return new Claim(ClaimTypes.Email, user.Email);
        }
    }
}
