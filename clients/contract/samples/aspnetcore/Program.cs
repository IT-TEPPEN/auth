using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Teppen.AspNetCore.Auth;

var builder = WebApplication.CreateBuilder(args);
var stock = new OtherApi(builder.Configuration["STOCK_API"]!, ["items:read", "items:write"]);

builder.Services.AddDbContextFactory<AppDb>(db => db.UseSqlite($"Data Source={builder.Configuration["SESSION_DB"]}"));
builder.Services.AddTeppenAuth(builder.Configuration)
    .AddSignIn<Sessions>(stock)
    .AddFileKeyStore(builder.Configuration["KEY_FILE"]!);
builder.Services.AddHttpClient("stock").CallAsSystemUser(stock.Identifier);
builder.Services.AddProblemDetails();
builder.Services.AddControllers();

var app = builder.Build();
app.UseExceptionHandler();

app.MapGet("/orders", (Person who) => new { user_id = who.Id }).AuthorizePerson();
app.MapPost("/orders", (Person who) => new { user_id = who.Id }).AuthorizePerson();
app.MapGet("/stock-token", StockToken).AuthorizePerson();
app.MapGet("/api/stock-token", StockToken).AuthorizePerson("orders:read");
app.MapGet("/api/batch-items", async (string system_user_id, IHttpClientFactory clients) =>
{
    app.Configuration["AUTH_SYSTEM_USER_ID"] = system_user_id; // the tests make it only while the sample runs
    return await clients.CreateClient("stock").GetFromJsonAsync<object>(app.Configuration["STOCK_URL"]);
}).AuthorizeSystemUser("orders:read");
app.MapControllers();

app.Run();

async Task<object> StockToken(Person who) => new { token = await who.TokenForAsync(stock) };

[ApiController]
[Route("api")]
public class OrdersController : ControllerBase
{
    [HttpGet("orders"), AuthorizePersonOrSystemUser("orders:read")]
    public object ShowOrders(Who who) => Show(who);

    [HttpPost("orders"), AuthorizePersonOrSystemUser("orders:read", "orders:write")]
    public object ChangeOrders(Who who) => Show(who);

    [HttpGet("batch"), AuthorizeSystemUser("orders:read")]
    public object RunBatch(SystemUser who) => Show(who);

    private static Dictionary<string, object?> Show(Who who) => new()
    {
        ["client_id"] = who.ClientId,
        ["user_id"] = (who as Person)?.Id,
        ["system_user_id"] = (who as SystemUser)?.Id,
        ["scopes"] = who.Scopes,
        ["jti"] = who.Jti,
    };
}
