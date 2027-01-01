using System.Reflection;
using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Hosting;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.Mvc.Controllers;
using Microsoft.AspNetCore.Routing;
using Microsoft.Extensions.DependencyInjection;

namespace Teppen.AspNetCore.Auth;

/// <summary>Keeps the app from starting with an endpoint that cannot let in whom it is for.</summary>
internal sealed class EntranceCheck : IStartupFilter
{
    // The endpoints are there once the app is put together, and it takes no requests yet.
    public Action<IApplicationBuilder> Configure(Action<IApplicationBuilder> next) => app =>
    {
        next(app);
        foreach (var endpoint in app.ApplicationServices.GetRequiredService<EndpointDataSource>().Endpoints)
        {
            if (WhatIsWrong(endpoint, app.ApplicationServices) is { } wrong)
            {
                throw new InvalidOperationException($"{endpoint.DisplayName}: {wrong}");
            }
        }
    };

    private static string? WhatIsWrong(Endpoint endpoint, IServiceProvider services)
    {
        var action = endpoint.Metadata.GetMetadata<ControllerActionDescriptor>();
        var handler = action?.MethodInfo ?? endpoint.Metadata.GetMetadata<MethodInfo>();
        if (NamesSeveral(handler) || NamesSeveral(action?.ControllerTypeInfo))
        {
            return "Authorize… は 1 つだけ付けてください。";
        }
        var whom = AuthorizeWhoAttribute.Of(endpoint);
        if (whom is { Scopes.Count: 0 } && services.GetService<SignInSettings>() is null)
        {
            return "画面から来た人を通すには、AddTeppenAuth に続けて AddSignIn が必要です。";
        }
        if (whom is { Scopes.Count: > 0 })
        {
            services.GetRequiredService<ApiSettings>(); // throws if it is missing
        }
        var letsInAnybody = endpoint.Metadata.GetMetadata<IAllowAnonymous>() is not null;
        var takes = handler?.GetParameters().Select(parameter => parameter.ParameterType)
            .FirstOrDefault(type => type.IsAssignableTo(typeof(Who))
                && (whom is null || letsInAnybody || !type.IsAssignableFrom(whom.LetsIn)));
        return takes is null ? null : $"{takes.Name} を受け取りますが、それだけを通す Authorize… が付いていません。";
    }

    private static bool NamesSeveral(MemberInfo? member) =>
        member?.GetCustomAttributes<AuthorizeWhoAttribute>().Skip(1).Any() ?? false;
}
