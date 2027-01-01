namespace Teppen.AspNetCore.Auth;

/// <summary>
/// What the auth app said about a person within the last minutes. All but Id can be null for a person who
/// has not registered a profile on the auth app; Organizations also until an owner of the app requests
/// own-organization:read.
/// </summary>
public sealed record Profile(
    long Id,
    string? Email,
    string? Name,
    string? LastName,
    string? FirstName,
    string? EmployeeNum,
    string? PhsNumber,
    IReadOnlyList<UserOrganization>? Organizations);

public sealed record UserOrganization(long Id, string Name, string FullName);
