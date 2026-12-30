using System.Text.Encodings.Web;
using Microsoft.AspNetCore.Authentication;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;

namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Serves /auth-setup, which shows whether the app is approved, and /auth-setup/jwks.json, from which the
/// auth app takes the key when an owner requests the approval.
/// </summary>
/// <remarks>
/// They need no sign-in: they give only what is public, and no visit changes a key that is requested or
/// approved. It is a scheme only for UseAuthentication to call it before the authorization.
/// </remarks>
internal sealed partial class SetupHandler(
    IOptionsMonitor<AuthenticationSchemeOptions> options, ILoggerFactory loggerFactory, UrlEncoder encoder,
    RegisteredApp app)
    : AuthenticationHandler<AuthenticationSchemeOptions>(options, loggerFactory, encoder), IAuthenticationRequestHandler
{
    public new const string Scheme = "TeppenSetup";

    public async Task<bool> HandleRequestAsync()
    {
        switch (Request.Method, Request.Path.Value)
        {
            case ("GET", "/auth-setup"):
                await Response.WritePageAsync(StatusCodes.Status200OK, await PageAsync());
                return true;
            case ("GET", "/auth-setup/jwks.json"):
                var key = await app.Keys.FindOrMakeNextAsync();
                Response.Headers.CacheControl = "no-store";
                await Response.WriteAsJsonAsync(new { keys = new[] { key.PublicJwk } }, Json.Options, "application/jwk-set+json");
                return true;
            default:
                return false;
        }
    }

    protected override Task<AuthenticateResult> HandleAuthenticateAsync() => Task.FromResult(AuthenticateResult.NoResult());

    private async Task<string> PageAsync()
    {
        Approval approval;
        try
        {
            approval = await app.CheckApprovalAsync();
        }
        catch (AuthAppException e)
        {
            LogNoAnswer(Logger, e);
            return Page("確かめられません", "", reloads: true, Alert(e.RefusedWith is null
                ? "認証アプリにつながりませんでした。AUTH_ISSUER_URL と、このアプリのサーバーから認証アプリにつながるかを確かめてください。"
                : $"認証アプリに断られました。AUTH_APP_ID・AUTH_ISSUER_URL と、サーバーの時刻を確かめてください。（{e.Message}）"));
        }
        var alerts = approval.NextStatus switch
        {
            KeyStatus.Rejected => Alert("管理者が、前の申し込みを断りました。"),
            KeyStatus.Expired => Alert("前の申し込みは、期限が切れました。"),
            _ => "",
        };
        var requested = approval.NextStatus == KeyStatus.Requested ? approval.Keys.Next?.Thumbprint : null;
        if (approval.Usable is { } usable)
        {
            var change = requested is null ? "" : $"""
                <p>新しい鍵への入れ替えを、管理者が決めるのを待っています。承認されるまで、いまの鍵を使います。</p>
                <dl><dt>新しい鍵の指紋</dt><dd>{requested}</dd></dl>
                """;
            return Page("承認済み", "approved", reloads: requested is not null, $"""
                {alerts}
                <p>管理者がこのアプリを承認しました。することはありません。</p>
                <dl><dt>鍵の指紋</dt><dd>{usable.Thumbprint}</dd></dl>
                {change}
                <p class="hint">鍵を入れ替えるときは、認証アプリの画面で「鍵を入れ替える」を押します。</p>
                """);
        }
        if (requested is not null)
        {
            return Page("承認待ち", "requested", reloads: true, $"""
                <p>管理者が決めるのを待っています。決まると、この画面は自動で変わります。</p>
                <dl><dt>申し込んだ鍵の指紋</dt><dd>{requested}</dd></dl>
                {OpenAuthApp()}
                """);
        }
        if (approval.Keys.Approved is not null)
        {
            alerts += Alert("前に承認された鍵は、使えなくなっています。管理者が承認を外したか、別の鍵に入れ替わりました。");
        }
        return Page("承認前", "", reloads: true, $"""
            {alerts}
            <p>このアプリが認証アプリの API を呼ぶには、管理者の承認が要ります。アプリの持ち主が、認証アプリの画面で申し込んでください。</p>
            <ol><li>「アプリの URL」に、このアプリの URL を登録する</li><li>「承認」で、リポジトリの URL を入れて申し込む</li></ol>
            {OpenAuthApp()}
            <p class="hint">鍵は、申し込むと認証アプリがこのアプリから取ります。作ったり貼ったりする必要はありません。</p>
            <p class="hint">認証アプリの画面で承認待ちか承認済みなのに、ここが「承認前」のままなら、このアプリは申し込んだ鍵を持っていません。鍵の置き場を確かめて、申し込み直してください。</p>
            """);
    }

    private string OpenAuthApp() =>
        $"""<p><a class="button" href="{Encode($"{app.IssuerUrl}/apps/{app.AppId}")}" target="_blank" rel="noreferrer">認証アプリの画面を開く</a></p>""";

    private string Page(string state, string badge, bool reloads, string section) => $$"""
        <!DOCTYPE html>
        <html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
        {{(reloads ? """<meta http-equiv="refresh" content="10">""" : "")}}
        <title>アプリの承認</title><style>
        *{box-sizing:border-box;margin:0}
        body{font:15px/1.7 system-ui,sans-serif;color:#0f172a;background:#f8fafc}
        main{max-width:720px;margin:0 auto;padding:32px 20px;display:grid;gap:16px}
        h1{font-size:22px;display:flex;align-items:center;gap:12px}
        section{background:#fff;border:1px solid #e2e8f0;border-radius:8px;padding:20px;display:grid;gap:14px}
        dl{display:grid;grid-template-columns:auto 1fr;gap:4px 18px;font-size:14px}
        dt{color:#64748b}
        dd{font-family:ui-monospace,monospace;font-size:13px;word-break:break-all;align-self:center}
        .badge{font-size:13px;padding:1px 10px;border-radius:5px;background:#e2e8f0;color:#334155}
        .requested{background:#fef3c7;color:#92400e}.approved{background:#d1fae5;color:#065f46}
        .hint{color:#64748b;font-size:13px}
        .note{background:#fef2f2;color:#991b1b;border-radius:6px;padding:10px 12px;font-size:14px}
        .button{display:inline-block;justify-self:start;font:600 14px system-ui,sans-serif;background:#0284c7;color:#fff;border:1px solid #0284c7;border-radius:6px;padding:8px 14px;text-decoration:none}
        ol{padding-left:1.4em}
        </style></head><body><main>
        <h1>アプリの承認 <span class="badge {{badge}}">{{state}}</span></h1>
        <dl><dt>アプリの ID</dt><dd>{{Encode(app.AppId)}}</dd><dt>認証アプリ</dt><dd>{{Encode(app.IssuerUrl)}}</dd></dl>
        <section>
        {{section}}
        </section>
        </main></body></html>
        """;

    private static string Alert(string text) => $"""<p class="note" role="alert">{Encode(text)}</p>""";

    private static string Encode(string text) => HtmlEncoder.Default.Encode(text);

    [LoggerMessage(LogLevel.Error, "The auth app did not answer about the approval")]
    private static partial void LogNoAnswer(ILogger logger, Exception exception);
}
