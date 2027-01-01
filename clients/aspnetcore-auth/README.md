# Teppen.AspNetCore.Auth

ASP.NET Core のアプリに、認証アプリ（[IT-TEPPEN/auth](https://github.com/IT-TEPPEN/auth)）のシングルサインオンでサインインする。認証アプリの `OIDC_ENABLED=true` のときに使える。通す相手を書く `Authorize…` は、ASP.NET Core の認証と認可の仕組みに載る。

.NET 10 以上。認証アプリは 1.5.0 以上の 1.x。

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

   builder.Services.AddTeppenAuth(builder.Configuration)
       .AddSignIn<Sessions>();
   builder.Services.AddProblemDetails();

   var app = builder.Build();
   app.UseExceptionHandler();

   app.MapGet("/orders", (Person who) => OrdersOf(who.Id)).AuthorizePerson();
   ```

`/auth/sign-in` や `/auth-setup` は、`UseAuthentication` が受け持つ。`WebApplication` を使うアプリでは自動で入る。自分で書くアプリでは、`UseAuthorization` より前に置く。

サインアウトは、`/auth/sign-out` に POST するフォームを置く。認証アプリからもサインアウトして、アプリのトップに戻る。スクリプトから呼ぶと `{"next_url": …}` を返すので、画面をその URL に移す。

```html
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>
```

## 通す相手を決める（`Authorize…`）

API や画面ごとに、通す相手を書く。書いた相手だけが通る。だれが来たかは、引数で受け取る。

```csharp
// 人。画面からだけ
app.MapGet("/settings", (Person who) => ...).AuthorizePerson();

// 人。画面からも、ほかのアプリ経由でも
app.MapGet("/orders/{id}", (Person who, int id) => ...).AuthorizePerson("orders:read");

// システムユーザーだけ
app.MapPost("/import", (SystemUser who) => ...).AuthorizeSystemUser("orders:write");

// どちらも
app.MapGet("/summary", (Who who) => who switch
{
    Person person => ...,
    SystemUser systemUser => ...,
}).AuthorizePersonOrSystemUser("orders:read");
```

コントローラーと Razor Pages では、属性で書く。

```csharp
[HttpGet("{id}"), AuthorizePerson("orders:read")]
public IActionResult Show(Person who, int id) => ...
```

| 項目 | `Person`（人） | `SystemUser`（システムユーザー。人はいない） |
| --- | --- | --- |
| `Id` | その人の ID | システムユーザーの ID（`sysuser-…`） |
| `ClientId` | 呼んできたアプリの ID。画面から直接なら `null` | 呼んできたアプリの ID |
| `Scopes`・`Jti` | そのアプリのトークンのスコープと ID。直接なら空と `null` | 同じ |
| `Profile` | 画面から直接のときだけ：`Email`・`Name`・`LastName`・`FirstName`・`EmployeeNum`・`PhsNumber`・`Organizations`。ほかのアプリ経由なら `null` | ない |
| `TokenForAsync(API)` | その人として、ほかのアプリの API を呼ぶトークン | ない |

- スコープを書くと、ほかのアプリに開く。書かなければ、ほかのアプリは通らない。
- `AuthorizeSystemUser` のスコープの書き忘れは、コンパイルのエラーになる。引数の型が通す相手と合わない、`Authorize…` を書き忘れたのに `who` を受け取る、設定が足りない、というときは、アプリが起動しない（Razor Pages の引数だけは、開いたときに 500 になる）。
- コントローラーやグループにも書ける。処理にも書くと、その処理では処理のものだけが効く。
- どのデータを見せてよいかは、このライブラリは確かめない。`who` を見て、アプリが決める。
- 認証アプリでプロフィールを登録していない人は、氏名と番号が `null`。`Organizations` は、持ち主が認証アプリの画面で `own-organization:read` を「人の代わり」として申し込むまで `null`。
- 監査ログに `ClientId`・`Id`・`Jti` を残すと、`Jti` から、認証アプリがトークンを出したときの記録をたどれる。
- 画面を開く GET で、サインインしていなければ、サインインに移る。それ以外は 401。ほかのアプリは、トークンが正しくなければ 401、スコープが足りないか、書いていない相手なら 403。認証アプリに確かめられなければ 503。

### 全体でサインインを求める

`Authorize…` を書き忘れた処理も守るには、ASP.NET Core の `FallbackPolicy` を使う。何も書いていない処理は、サインインした人だけを通す。`Authorize…` を書いた処理には影響しない。

```csharp
builder.Services.AddAuthorizationBuilder()
    .SetFallbackPolicy(new AuthorizationPolicyBuilder().RequireAuthenticatedUser().Build());
```

標準の `[Authorize]` と `RequireAuthorization()` も、画面からサインインした人だけを通す。`who` は受け取れない。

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

## 来た人として、ほかのアプリの API を呼ぶ

1. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「人の代わり」で申し込む。許すかは、その API の持ち主が決める。
2. 呼ぶ API の識別子と、そこで使うスコープを `AddSignIn` に渡す。

   ```csharp
   var stock = new OtherApi("https://auth.example.com/apis/api-3Fq9LmT2", ["items:read"]);

   builder.Services.AddTeppenAuth(builder.Configuration)
       .AddSignIn<Sessions>(stock);
   ```

3. `TokenForAsync` でトークンを受け取って呼ぶ。来た人が画面から直接でも、ほかのアプリ経由でも、同じ書き方。

   ```csharp
   var token = await who.TokenForAsync(stock);
   // Authorization: Bearer <token> を付けて呼ぶ
   ```

- 取れないときは `RequestRefusedException` を投げる。`UseExceptionHandler` があれば、サインインに移すか、401・403・503 の答えになる。なければ 500 になる。
- 画面から直接来た人は、サインインのときに、書いた API すべての同意をまとめて求める。API かスコープを書き足すと、サインイン済みの人も、次の操作でサインインに移る（認証アプリにサインイン済みなら、必要なときに同意画面だけが出る）。
- ほかのアプリ経由で来た人として、さらに次の API を呼ぶ（例：勤怠 → 経費 → 会計の、経費）には、「アプリの承認」も要る。本人の同意画面は出ない。
- トークンは 5 分まで使い回し、ライブラリが取り直す。アプリで保管しない。ブラウザにも渡さない。
- 許されたスコープだけが渡る。足りないと、呼んだ API が 403 を返す。1 つも許されていない API なら 403。
- サインインや許可が続いていなければ 401、認証アプリからトークンを取れない（承認が済んでいないときも）なら 503。503 のわけはログに出る。
- サインインしたあとに API の持ち主が許したときは、その人がサインインし直すと使えるようになる。
- トークンは、送った相手がそのまま使える。識別子と違うアプリの URL に送らない。

## システムユーザーとして、ほかのアプリの API を呼ぶ

夜間の集計など、人がいない処理から呼ぶときに使う。**人から来た操作では、必ず `who.TokenForAsync` を使う。** アプリのシステムユーザーで呼ぶと、その人には見えないはずのデータまで取れてしまう。`SystemUser` から呼ばれたときは `TokenForAsync` がない。次の API も、アプリ自身のシステムユーザーで呼ぶ。

1. アプリの承認を済ませる（下）。
2. 持ち主が、認証アプリのアプリの画面で、呼ぶ API のスコープを「システムユーザー」として申し込む。許すかは、その API の持ち主が決める。
3. 持ち主が、システムユーザーを作り、2 のスコープを割り当てる。
4. システムユーザーの ID を、環境変数 `AUTH_SYSTEM_USER_ID` に設定する（例：`sysuser-…`）。
5. `AddHttpClient` で作る `HttpClient` に `CallAsSystemUser` を付ける。

   ```csharp
   builder.Services.AddHttpClient<StockClient>(client => client.BaseAddress = new Uri("https://stock.example.com"))
       .CallAsSystemUser("https://auth.example.com/apis/api-3Fq9LmT2"); // 呼ぶ API の識別子
   ```

   ```csharp
   public class StockClient(HttpClient http)
   {
       public Task<Item[]?> ItemsAsync() => http.GetFromJsonAsync<Item[]>("/items");
   }
   ```

- トークンは期限の前まで使い回す。401 で断られたら、取り直して 1 回だけ送り直す。それでも断られたときと、403 などは、答えをそのまま返す。
- `StreamContent` など、もう一度読めるとは限らない本文は送り直さず、401 をそのまま返す。次の呼び出しは、新しいトークンで送る。
- トークンが取れないときは、送らずに例外を投げる。承認されていなければ `AppNotApprovedException`、ほかは `AuthAppException`（断られたときは `RefusedWith` にわけが入る。スコープが割り当てられていないなど）。
- API ごとにシステムユーザーを分けるときは、`CallAsSystemUser(識別子, "sysuser-…")` と書く。
- トークンは、書いた URL の相手に渡る。識別子と違うアプリの URL を呼ばない。転送された先には渡さない。
- 同期の `Send` では使えない。

## ほかのアプリに API を提供する

認証アプリに登録したほかのアプリが、認証アプリのトークンで呼ぶ API を作る。サインインを使わないアプリでは、`AddSignIn` を書かなくてよい。

1. 持ち主が、認証アプリの画面で API とスコープを登録する。
2. 環境変数 `AUTH_ISSUER_URL`（認証アプリの公開 URL）と `AUTH_API_IDENTIFIER`（登録した API の識別子）を設定する。
3. 必要なスコープを `Authorize…` に書く（「通す相手を決める」）。

## アプリの承認

ほかのアプリ経由で来た人として、さらに次のアプリの API を呼ぶときと、システムユーザーとしてほかのアプリの API を呼ぶときは、認証アプリの管理者にアプリを承認してもらう。鍵を作ることと、公開鍵を認証アプリに見せることは、このライブラリがする。

1. 環境変数 `AUTH_ISSUER_URL` と `AUTH_APP_ID`（認証アプリが払い出したアプリの ID）を設定する。
2. 鍵の置き場を渡す。

   ```csharp
   builder.Services.AddTeppenAuth(builder.Configuration)
       .AddSignIn<Sessions>(stock)
       .AddFileKeyStore("/data/auth/app-key.json");
   ```

3. 持ち主が、認証アプリのアプリの画面で「アプリの URL」を入れ、「承認」で申し込む。認証アプリのサーバーが、`<アプリの URL>/auth-setup/jwks.json` から公開鍵を取る。
4. 管理者が承認すると使えるようになる。`<アプリの URL>/auth-setup` に「承認済み」と出る。

- **鍵の置き場は、コンテナを作り直しても消えず、アプリのすべてのサーバーが同じものを読み書きする場所にする。** 秘密の鍵が入る。Windows では、アプリを動かすユーザーだけが読めるフォルダーにする。DB などに置くなら、`IKeyStore` を作って `AddKeyStore<…>()` で渡す（`ReadAsync` は、まだなければ `null` を返す。`WriteAsync` は、渡された文字列で丸ごと置き換える。シングルトンで使うので、EF Core は `IDbContextFactory` から）。
- どちらの URL も、サインインなしで開ける。出すのは公開してよい情報だけ。
- 鍵を入れ替えるときは、認証アプリの画面で「鍵を入れ替える」を押す。承認されるまでは、いまの鍵を使う。鍵がもれたときは、先に管理者に承認を外してもらう。

## 動き

- サインインしていない人が画面を開くと、サインインに移り、終わると同じ画面に戻る。スクリプトからの呼び出しには 401 を返す。
- 入口、答えのステータス、5 分ごとの確認は、[すべてのライブラリに共通の決まり](https://github.com/IT-TEPPEN/auth/tree/main/clients/contract) のとおり。
- 5 分ごとの確認は、リクエストが来たときに行う。Blazor Server や SignalR のように接続を開いたままにするものでは、つないだあとにサインインが終わっても、その接続には伝わらない。
- 同じホスト名でポートだけが違うアプリとは、Cookie が共有される。アプリごとにホスト名を分ける。

## 開発（メンテナー向け）

```bash
cd clients/aspnetcore-auth
dotnet test tests
```

HTTP を通したテストは、`clients/contract` にある。
