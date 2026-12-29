# Teppen.AspNetCore.Auth

ASP.NET Core のアプリに、認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）のシングルサインオンでサインインする。認証アプリの `OIDC_ENABLED=true` のときに使える。ASP.NET Core の認証と認可の仕組みに載るので、`[Authorize]` や `RequireAuthorization` がそのまま使える。

.NET 10 以上。まだ公開していない。

## 使い方

1. 入れる。

   ```bash
   dotnet add package Teppen.AspNetCore.Auth
   ```

2. 持ち主が、認証アプリで SSO の設定を作り（`client_type` は `confidential`、サインインの戻り先は `<アプリの URL>/auth/callback`、サインアウトの戻り先は `<アプリの URL>/`。末尾の `/` も要る）、`client_secret` を発行する。
3. 環境変数を設定する（アプリの設定 `IConfiguration` から読むので、ユーザーシークレットなどでもよい）。

   | 名前 | 説明 | 例 |
   | --- | --- | --- |
   | AUTH_ISSUER_URL | 認証アプリの公開 URL | https://auth.example.com |
   | AUTH_APP_ID | 認証アプリでの、アプリの ID | app-3Fq9LmT2 |
   | AUTH_CLIENT_SECRET | 2 で発行した値。秘密なので、リポジトリに入れない | auth_cs_… |
   | AUTH_APP_URL | ブラウザから見た、このアプリの URL（末尾の `/` なし） | https://orders.example.com |

4. サインイン状態の置き場（`ISessionStore`）を用意する（下の「サインイン状態の置き場」）。
5. アプリに組み込む。

   ```csharp
   using Teppen.AspNetCore.Auth;

   builder.Services.AddTeppenSignIn<Sessions>(builder.Configuration);
   builder.Services.AddProblemDetails();

   var app = builder.Build();
   app.UseExceptionHandler();

   app.MapGet("/orders", (ClaimsPrincipal user) => OrdersOf(user.GetSignedInUser().Id)).RequireAuthorization();
   ```

   コントローラーと Razor Pages では `[Authorize]` を付け、`User.GetSignedInUser()` で読む。アプリ全体で求めるときは、ASP.NET Core の `FallbackPolicy` を使う。サインインの入口は、このときも通る。

`/auth/sign-in` などの入口は、`UseAuthentication` が受け持つ。`WebApplication` を使うアプリでは自動で入る。自分で書くアプリでは、`UseAuthorization` より前に置く。

サインアウトは、`/auth/sign-out` に POST するフォームを置く。認証アプリからもサインアウトして、アプリのトップに戻る。スクリプトから呼ぶと `{"next_url": …}` を返すので、画面をその URL に移す。

```html
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>
```

## サインイン状態の置き場

アプリのすべてのプロセスから同じ場所を使う。中身は秘密。

```csharp
// Entity Framework Core の例
public class AppSession
{
    [Key] public required string Key { get; set; }
    public required string Value { get; set; }
    public DateTimeOffset ExpiresAt { get; set; }
}

public class Sessions(IDbContextFactory<AppDb> databases) : ISessionStore
{
    public async Task<string?> ReadAsync(string key)
    {
        await using var db = await databases.CreateDbContextAsync();
        return await db.AppSessions.Where(s => s.Key == key).Select(s => s.Value).SingleOrDefaultAsync();
    }

    public async Task AddAsync(string key, string value, DateTimeOffset expiresAt)
    {
        await using var db = await databases.CreateDbContextAsync();
        var now = DateTimeOffset.UtcNow;
        await db.AppSessions.Where(s => s.ExpiresAt < now).ExecuteDeleteAsync();
        db.AppSessions.Add(new AppSession { Key = key, Value = value, ExpiresAt = expiresAt });
        await db.SaveChangesAsync();
    }

    public async Task<bool> ReplaceAsync(string key, string oldValue, string newValue)
    {
        await using var db = await databases.CreateDbContextAsync();
        return await db.AppSessions.Where(s => s.Key == key && s.Value == oldValue)
            .ExecuteUpdateAsync(set => set.SetProperty(s => s.Value, newValue)) == 1;
    }

    public async Task DeleteAsync(string key)
    {
        await using var db = await databases.CreateDbContextAsync();
        await db.AppSessions.Where(s => s.Key == key).ExecuteDeleteAsync();
    }
}
```

`AppDb` は、`AddDbContext` の代わりに `AddDbContextFactory` で登録する（`AppDb` をそのまま受け取る使い方も続けられる）。

- `ReplaceAsync` は、値が `oldValue` のままのときだけ書き換え、書き換えたかを返す。**読んでから書く 2 つの文に分けない。** 同じリフレッシュトークンを 2 回使うと、認証アプリは盗まれたとみなし、その人のサインインをすべてのアプリで止めるため。
- **アプリのトランザクションに入れない。** 取り消されると、新しいリフレッシュトークンを失い、同じことが起きる。上の例は、毎回別の `AppDb` を作ることで避けている。

## サインインした人の代わりに、ほかのアプリの API を呼ぶ

呼ぶ API を `AddTeppenSignIn` に渡しておくと、サインインのときにまとめて許可を求める。

```csharp
var stock = new OtherApi("https://auth.example.com/apis/api-a1b2c3d4", ["items:read"]); // 呼ぶ API の識別子
builder.Services.AddTeppenSignIn<Sessions>(builder.Configuration, stock);
```

```csharp
var token = await context.GetApiTokenAsync(stock); // コントローラーでは HttpContext.GetApiTokenAsync
// Authorization: Bearer <token> を付けて呼ぶ
```

- 取れないときは `RequestRefusedException` を投げる。`UseExceptionHandler` があれば、サインインに移すか、401・403・503 の答えになる。なければ 500 になる。
- 持ち主が、認証アプリの画面で、そのスコープを「人の代わり」として申し込んでおく。
- トークンは使い回されるので、呼ぶたびに `GetApiTokenAsync` を使ってよい。ブラウザには渡さない。

## ほかのアプリに API を提供する

認証アプリに登録したほかのアプリが、認証アプリのトークンで呼ぶ API を作る。サインインの設定をしていないアプリでも使える。

1. 持ち主が、認証アプリの画面で API とスコープを登録する。
2. 環境変数 `AUTH_ISSUER_URL`（認証アプリの公開 URL）と `AUTH_API_IDENTIFIER`（登録した API の識別子）を設定する。
3. 必要なスコープを書く。

   ```csharp
   builder.Services.AddTeppenApi(builder.Configuration);

   app.MapGet("/api/orders", (ClaimsPrincipal user) => OrdersFor(user.GetCaller())).RequireScopes("orders:read");
   ```

   コントローラーでは `[RequireScopes("orders:read")]` を付け、`User.GetCaller()` で読む。

- `Caller` の項目は `ClientId`（呼んできたアプリの ID）・`UserId`（人の代わりに呼んだとき）・`SystemUserId`（システムユーザーとして呼んだとき）・`Scopes`・`Jti`。
- どのデータを見せてよいかは、このライブラリは確かめない。`Caller` を見て、アプリが決める。
- `[Authorize]` だけでは、ほかのアプリは通らない。

## 動き

- サインインしていない人が画面を開くと、サインインに移り、終わると同じ画面に戻る。スクリプトからの呼び出しには 401 を返す。
- 入口、答えのステータス、5 分ごとの確認は、[すべてのライブラリに共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) のとおり。
- `SignedInUser` の `Id` のほかは `null` がありうる。`Organizations` は、持ち主が認証アプリの画面で `own-organization:read` を「人の代わり」として申し込むまで `null`。
- 5 分ごとの確認は、リクエストが来たときに行う。Blazor Server や SignalR のように接続を開いたままにするものでは、つないだあとにサインインが終わっても、その接続には伝わらない。
- 同じホスト名でポートだけが違うアプリとは、Cookie が共有される。アプリごとにホスト名を分ける。

## 開発（メンテナー向け）

```bash
cd clients/aspnetcore-auth
dotnet test tests
```

HTTP を通したテストは、`clients/contract` にある。
