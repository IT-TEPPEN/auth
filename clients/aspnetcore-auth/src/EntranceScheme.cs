using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.DependencyInjection;

namespace Teppen.AspNetCore.Auth;

/// <summary>The scheme of AuthorizeWhoAttribute: one of the two others for each request.</summary>
internal static class EntranceScheme
{
    public const string Name = "TeppenAuth";

    public static string Select(HttpContext context)
    {
        var hasSignIn = context.RequestServices.GetService<SignInSettings>() is not null;
        return AuthorizeWhoAttribute.Of(context.GetEndpoint()) switch
        {
            { Scopes.Count: 0 } => SignInHandler.Scheme,
            // A token is never made up for by a sign-in, as the app that sent it must learn that it is wrong.
            { } whom when hasSignIn && whom.LetsIn != typeof(SystemUser) && ApiHandler.TokenOf(context.Request) is null =>
                SignInHandler.Scheme,
            _ => ApiHandler.Scheme,
        };
    }
}
