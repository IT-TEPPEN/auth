using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.DependencyInjection;

namespace Teppen.AspNetCore.Auth;

public static class HttpContextExtensions
{
    /// <summary>The token to call api with, as the person who makes the request.</summary>
    /// <exception cref="RequestRefusedException">
    /// Nobody is signed in, the app may not use the API, or the auth app gives no token.
    /// </exception>
    public static Task<string> GetApiTokenAsync(this HttpContext context, OtherApi api) =>
        context.RequestServices.GetRequiredService<SignIn>().GetApiTokenAsync(context, api);
}
