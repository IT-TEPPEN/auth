using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.Mvc.Controllers;

namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Whom an endpoint lets in, and nobody else. That of an endpoint takes the place of that of its controller
/// or group.
/// </summary>
[AttributeUsage(AttributeTargets.Class | AttributeTargets.Method)]
public abstract class AuthorizeWhoAttribute : AuthorizeAttribute, IAuthorizationRequirementData
{
    private protected AuthorizeWhoAttribute(Type letsIn, string[] scopes)
    {
        if (scopes.Any(string.IsNullOrWhiteSpace))
        {
            throw new ArgumentException("空のスコープは書けません。", nameof(scopes));
        }
        (LetsIn, Scopes) = (letsIn, scopes);
        AuthenticationSchemes = EntranceScheme.Name;
    }

    /// <summary>Those the token of another app must have. Without any, no other app gets in.</summary>
    public IReadOnlyList<string> Scopes { get; }

    internal Type LetsIn { get; }

    internal static AuthorizeWhoAttribute? Of(Endpoint? endpoint) =>
        endpoint?.Metadata.GetMetadata<AuthorizeWhoAttribute>();

    IEnumerable<IAuthorizationRequirement> IAuthorizationRequirementData.GetRequirements() => [new WhoRequirement()];
}

/// <summary>
/// Lets in people who use this app themselves. With scopes it also lets in those another app calls for, if
/// its token has all of the scopes.
/// </summary>
public sealed class AuthorizePersonAttribute(params string[] scopes)
    : AuthorizeWhoAttribute(typeof(Person), scopes);

/// <summary>Lets in the system users of other apps, if the token has all of the scopes.</summary>
public sealed class AuthorizeSystemUserAttribute(string scope, params string[] more)
    : AuthorizeWhoAttribute(typeof(SystemUser), [scope, .. more]);

/// <summary>Lets in whom AuthorizePerson or AuthorizeSystemUser would.</summary>
public sealed class AuthorizePersonOrSystemUserAttribute(string scope, params string[] more)
    : AuthorizeWhoAttribute(typeof(Who), [scope, .. more]);

public static class AuthorizeExtensions
{
    /// <inheritdoc cref="AuthorizePersonAttribute"/>
    public static TBuilder AuthorizePerson<TBuilder>(this TBuilder builder, params string[] scopes)
        where TBuilder : IEndpointConventionBuilder => builder.LetIn(new AuthorizePersonAttribute(scopes));

    /// <inheritdoc cref="AuthorizeSystemUserAttribute"/>
    public static TBuilder AuthorizeSystemUser<TBuilder>(this TBuilder builder, string scope, params string[] more)
        where TBuilder : IEndpointConventionBuilder => builder.LetIn(new AuthorizeSystemUserAttribute(scope, more));

    /// <inheritdoc cref="AuthorizePersonOrSystemUserAttribute"/>
    public static TBuilder AuthorizePersonOrSystemUser<TBuilder>(this TBuilder builder, string scope, params string[] more)
        where TBuilder : IEndpointConventionBuilder => builder.LetIn(new AuthorizePersonOrSystemUserAttribute(scope, more));

    private static TBuilder LetIn<TBuilder>(this TBuilder builder, AuthorizeWhoAttribute whom)
        where TBuilder : IEndpointConventionBuilder
    {
        builder.Add(endpoint =>
        {
            // What is added to MapControllers comes after the attributes of the controllers, which are closer.
            var isOfController = endpoint.Metadata.OfType<ControllerActionDescriptor>().Any();
            if (!isOfController || !endpoint.Metadata.OfType<AuthorizeWhoAttribute>().Any())
            {
                endpoint.Metadata.Add(whom);
            }
        });
        return builder;
    }
}

/// <summary>Holds also where the app has a default policy of its own.</summary>
internal sealed class WhoRequirement : AuthorizationHandler<WhoRequirement>, IAuthorizationRequirement
{
    protected override Task HandleRequirementAsync(AuthorizationHandlerContext context, WhoRequirement requirement)
    {
        var whom = AuthorizeWhoAttribute.Of((context.Resource as HttpContext)?.GetEndpoint());
        if (whom is not null
            && context.User.Identities.OfType<WhoIdentity>().Any(identity => whom.LetsIn.IsInstanceOfType(identity.Who)))
        {
            context.Succeed(requirement);
        }
        return Task.CompletedTask;
    }
}
