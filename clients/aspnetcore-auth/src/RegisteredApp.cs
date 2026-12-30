namespace Teppen.AspNetCore.Auth;

/// <summary>The app needs the approval of an administrator of the auth app (its ADR-026 §8).</summary>
public sealed class AppNotApprovedException : Exception
{
    internal AppNotApprovedException(string appId, string issuerUrl)
        : base($"アプリ {appId} は、認証アプリで承認されていません。{issuerUrl}/apps/{appId} で申し込んでください。") { }
}

/// <summary>This app, as registered on the auth app, with the key it proves itself with.</summary>
internal sealed class RegisteredApp(string appId, OAuth2Endpoints oauth2, AppKeyRepository keys, TimeProvider time)
{
    public string AppId => appId;

    public string IssuerUrl => oauth2.IssuerUrl;

    public AppKeyRepository Keys => keys;

    /// <summary>Asks the auth app, and puts a newly approved key in the place of the one before.</summary>
    /// <returns>What it was before that.</returns>
    /// <exception cref="AuthAppException"></exception>
    public async Task<Approval> CheckApprovalAsync()
    {
        var found = await keys.FindAsync();
        var approval = new Approval(found, await StatusOfAsync(found.Approved), await StatusOfAsync(found.Next));
        if (approval.NewlyApproved is { } key)
        {
            await keys.ApproveNextAsync(key);
        }
        return approval;
    }

    /// <summary>By which this app shows with key that it is itself (RFC 7523 §2.2).</summary>
    public Dictionary<string, string> ClientAssertion(AppKey key) => new()
    {
        ["client_assertion_type"] = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
        ["client_assertion"] = Assertion(key, appId),
    };

    /// <summary>What the app says of subject, signed with key (RFC 7523 §3).</summary>
    public string Assertion(AppKey key, string subject) =>
        key.Assertion(appId, subject, oauth2.IssuerUrl, time.GetUtcNow());

    /// <summary>The token the auth app gives for form, signed with the approved key.</summary>
    /// <param name="form"></param>
    /// <param name="keyRefused">The error code by which the auth app refuses the key.</param>
    /// <exception cref="AuthAppException"></exception>
    /// <exception cref="AppNotApprovedException"></exception>
    public async Task<IssuedToken> TokenAsync(Func<AppKey, Dictionary<string, string>> form, string keyRefused)
    {
        var approved = (await keys.FindAsync()).Approved;
        AuthAppException? refused = null;
        if (approved is not null)
        {
            try
            {
                return await AskAsync(form(approved));
            }
            catch (AuthAppException e) when (e.RefusedWith == keyRefused)
            {
                refused = e;
            }
        }
        // Perhaps the next key has been approved since.
        var usable = (await CheckApprovalAsync()).Usable ?? throw new AppNotApprovedException(appId, oauth2.IssuerUrl);
        return refused is not null && usable.Is(approved)
            ? throw refused // not about the key
            : await AskAsync(form(usable));
    }

    private async Task<IssuedToken> AskAsync(Dictionary<string, string> form) =>
        (await oauth2.PostAsync<TokenAnswer>("/oauth2/token", form)).Issued();

    private async Task<KeyStatus> StatusOfAsync(AppKey? key)
    {
        if (key is null)
        {
            return KeyStatus.Unknown;
        }
        var form = new Dictionary<string, string>(ClientAssertion(key)) { ["client_id"] = appId };
        var answer = await oauth2.PostAsync<StatusAnswer>("/oauth2/key-status", form);
        return answer.Status ?? throw new AuthAppException("no key status");
    }

    private sealed record StatusAnswer(KeyStatus? Status);
}
