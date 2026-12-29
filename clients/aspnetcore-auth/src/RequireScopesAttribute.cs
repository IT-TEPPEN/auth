using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Builder;

namespace Teppen.AspNetCore.Auth;

/// <summary>Lets in the apps whose token has all of the scopes, and nobody else.</summary>
[AttributeUsage(AttributeTargets.Class | AttributeTargets.Method, AllowMultiple = true)]
public sealed class RequireScopesAttribute : AuthorizeAttribute, IAuthorizationRequirementData
{
    public RequireScopesAttribute(string scope, params string[] more)
    {
        Scopes = [scope, .. more];
        AuthenticationSchemes = ApiHandler.Scheme;
    }

    public IReadOnlyList<string> Scopes { get; }

    public IEnumerable<IAuthorizationRequirement> GetRequirements() => [new ScopesRequirement(Scopes)];
}

public static class RequireScopesExtensions
{
    /// <inheritdoc cref="RequireScopesAttribute"/>
    public static TBuilder RequireScopes<TBuilder>(this TBuilder builder, string scope, params string[] more)
        where TBuilder : IEndpointConventionBuilder =>
        builder.RequireAuthorization(new RequireScopesAttribute(scope, more));
}

internal sealed class ScopesRequirement(IReadOnlyList<string> scopes)
    : AuthorizationHandler<ScopesRequirement>, IAuthorizationRequirement
{
    protected override Task HandleRequirementAsync(
        AuthorizationHandlerContext context, ScopesRequirement requirement)
    {
        var caller = context.User.Identities.OfType<CallerIdentity>().FirstOrDefault()?.Caller;
        if (caller is not null && scopes.All(caller.Scopes.Contains))
        {
            context.Succeed(this);
        }
        return Task.CompletedTask;
    }
}
