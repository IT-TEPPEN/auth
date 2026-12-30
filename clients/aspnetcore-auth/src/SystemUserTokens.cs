using System.Collections.Concurrent;
using Microsoft.Extensions.Configuration;

namespace Teppen.AspNetCore.Auth;

/// <summary>Those this process holds as the system users of the app. Only for an approved app.</summary>
internal sealed class SystemUserTokens(RegisteredApp app, IConfiguration configuration, TimeProvider time)
{
    private readonly ConcurrentDictionary<(string SystemUserId, string ApiIdentifier), SystemUserToken> _tokens = new();

    /// <param name="systemUserId">null: that of AUTH_SYSTEM_USER_ID.</param>
    /// <param name="apiIdentifier"></param>
    public SystemUserToken Of(string? systemUserId, string apiIdentifier)
    {
        systemUserId ??= configuration["AUTH_SYSTEM_USER_ID"];
        // Refused only when it is used: an app has none until it has run and been approved.
        return string.IsNullOrEmpty(systemUserId)
            ? throw new InvalidOperationException(
                "API を呼ぶには、環境変数 AUTH_SYSTEM_USER_ID が必要です。認証アプリのアプリの画面で作ったシステムユーザーの ID を設定してください。")
            : _tokens.GetOrAdd((systemUserId, apiIdentifier),
                key => new SystemUserToken(() => IssueAsync(key.SystemUserId, key.ApiIdentifier), time));
    }

    private Task<IssuedToken> IssueAsync(string systemUserId, string apiIdentifier) => app.TokenAsync(
        key => new Dictionary<string, string>
        {
            ["grant_type"] = "urn:ietf:params:oauth:grant-type:jwt-bearer",
            ["assertion"] = app.Assertion(key, systemUserId),
            ["resource"] = apiIdentifier,
        }, "invalid_grant");
}

/// <summary>The app's token for an API, as one of its system users (the auth app's ADR-026 §8).</summary>
internal sealed class SystemUserToken(Func<Task<IssuedToken>> issue, TimeProvider time)
{
    private readonly Lock _changing = new();
    private Request? _latest;

    /// <exception cref="AuthAppException"></exception>
    /// <exception cref="AppNotApprovedException"></exception>
    public async Task<string> GetAsync(CancellationToken cancellationToken) =>
        (await Latest().WaitAsync(cancellationToken)).Token;

    /// <summary>Another request may have got a new one since token was refused.</summary>
    public void Discard(string token)
    {
        lock (_changing)
        {
            if (_latest?.Answer is { IsCompletedSuccessfully: true } answer && answer.Result.Token == token)
            {
                _latest = null;
            }
        }
    }

    private Task<IssuedToken> Latest()
    {
        lock (_changing)
        {
            var now = time.GetUtcNow();
            if (_latest is null || !_latest.IsOfUse(now))
            {
                // It goes on when the request it is for ends: others use the token too.
                _latest = new Request(now, Task.Run(issue));
            }
            return _latest.Answer;
        }
    }

    /// <summary>One to the auth app, which is enough for all who wait for the token.</summary>
    private sealed record Request(DateTimeOffset AskedAt, Task<IssuedToken> Answer)
    {
        // A failure is not kept: the next request asks again.
        public bool IsOfUse(DateTimeOffset now) =>
            !Answer.IsCompleted
            || (Answer.IsCompletedSuccessfully && now < AskedAt + Answer.Result.Lasts - ApiTokens.RenewBefore);
    }
}
