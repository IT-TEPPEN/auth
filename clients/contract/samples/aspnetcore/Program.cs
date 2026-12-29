using System.Security.Claims;
using Microsoft.EntityFrameworkCore;
using Teppen.AspNetCore.Auth;

var builder = WebApplication.CreateBuilder(args);
var stock = new OtherApi(builder.Configuration["STOCK_API"]!, ["items:read", "items:write"]);

builder.Services.AddDbContextFactory<AppDb>(db => db.UseSqlite($"Data Source={builder.Configuration["SESSION_DB"]}"));
builder.Services.AddTeppenSignIn<Sessions>(builder.Configuration, stock);
builder.Services.AddTeppenApi(builder.Configuration);
builder.Services.AddProblemDetails();

var app = builder.Build();
app.UseExceptionHandler();

var people = app.MapGroup("").RequireAuthorization();
people.MapGet("/orders", ShowUser);
people.MapPost("/orders", ShowUser);
people.MapGet("/stock-token", async (HttpContext context) => new { token = await context.GetApiTokenAsync(stock) });

app.MapGet("/api/orders", ShowCaller).RequireScopes("orders:read");
app.MapPost("/api/orders", ShowCaller).RequireScopes("orders:read", "orders:write");

app.Run();

static object ShowUser(ClaimsPrincipal user) => new { user_id = user.GetSignedInUser().Id };

static object ShowCaller(ClaimsPrincipal user)
{
    var caller = user.GetCaller();
    return new
    {
        client_id = caller.ClientId,
        user_id = caller.UserId,
        system_user_id = caller.SystemUserId,
        scopes = caller.Scopes,
        jti = caller.Jti,
    };
}
