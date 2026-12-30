using System.Globalization;
using System.Reflection;
using System.Security.Claims;
using Microsoft.AspNetCore.Http;

namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Who makes a request that an Authorize… of this library let in: a Person or a SystemUser. An endpoint takes
/// it as a parameter.
/// </summary>
[FromEntrance]
public abstract class Who : IBindableFromHttpContext<Who>
{
    private protected Who() { }

    /// <summary>The app that calls; null if a person uses this app themselves.</summary>
    public string? ClientId { get; init; }

    public IReadOnlyList<string> Scopes { get; init; } = [];

    /// <summary>The ID of the token, for the audit log; null if a person uses this app themselves.</summary>
    public string? Jti { get; init; }

    static ValueTask<Who?> IBindableFromHttpContext<Who>.BindAsync(HttpContext context, ParameterInfo parameter) =>
        ValueTask.FromResult<Who?>(WhoIdentity.Find<Who>(context.User));
}

/// <summary>Whether they use this app themselves or another app calls it for them.</summary>
[FromEntrance]
public sealed class Person : Who, IBindableFromHttpContext<Person>
{
    public required long Id { get; init; }

    /// <summary>null unless they use this app themselves.</summary>
    public Profile? Profile { get; init; }

    internal Func<OtherApi, Task<string>>? TokenFor { get; init; }

    /// <summary>The token to call api with as this person.</summary>
    /// <exception cref="RequestRefusedException">
    /// The person is not signed in any more, this app may not use the API, or the auth app gives no token.
    /// </exception>
    public Task<string> TokenForAsync(OtherApi api) =>
        TokenFor?.Invoke(api) ?? throw new InvalidOperationException("この Person は、リクエストから受け取ったものではありません。");

    static ValueTask<Person?> IBindableFromHttpContext<Person>.BindAsync(HttpContext context, ParameterInfo parameter) =>
        ValueTask.FromResult<Person?>(WhoIdentity.Find<Person>(context.User));
}

/// <summary>One of another app, which calls for nobody.</summary>
[FromEntrance]
public sealed class SystemUser : Who, IBindableFromHttpContext<SystemUser>
{
    public required string Id { get; init; }

    static ValueTask<SystemUser?> IBindableFromHttpContext<SystemUser>.BindAsync(HttpContext context, ParameterInfo parameter) =>
        ValueTask.FromResult<SystemUser?>(WhoIdentity.Find<SystemUser>(context.User));
}

internal sealed class WhoIdentity(Who who, string scheme) : ClaimsIdentity(ClaimsOf(who), scheme)
{
    public Who Who { get; } = who;

    /// <exception cref="InvalidOperationException">The endpoint does not say that it lets in a T.</exception>
    public static T Find<T>(ClaimsPrincipal principal) where T : Who =>
        principal.Identities.OfType<WhoIdentity>().FirstOrDefault()?.Who as T
        ?? throw new InvalidOperationException(
            $"{typeof(T).Name} を受け取る処理には、それを通す AuthorizePerson・AuthorizeSystemUser・AuthorizePersonOrSystemUser のどれかを付けてください。");

    private static IEnumerable<Claim> ClaimsOf(Who who)
    {
        yield return new Claim(ClaimTypes.NameIdentifier, who switch
        {
            Person person => person.Id.ToString(CultureInfo.InvariantCulture),
            SystemUser systemUser => systemUser.Id,
            _ => throw new ArgumentException("neither a person nor a system user", nameof(who)),
        });
        if (who.ClientId is not null)
        {
            yield return new Claim("client_id", who.ClientId);
        }
        if (who is Person { Profile.Name: { } name })
        {
            yield return new Claim(ClaimTypes.Name, name);
        }
        if (who is Person { Profile.Email: { } email })
        {
            yield return new Claim(ClaimTypes.Email, email);
        }
    }
}
