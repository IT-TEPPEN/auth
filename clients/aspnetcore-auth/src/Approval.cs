using System.Text.Json;
using System.Text.Json.Serialization;

namespace Teppen.AspNetCore.Auth;

/// <summary>What the auth app says about a key (its ADR-026 §8).</summary>
[JsonConverter(typeof(KeyStatusConverter))]
internal enum KeyStatus
{
    /// <summary>Not requested, or no longer approved.</summary>
    Unknown,
    Approved,
    Requested,
    Rejected,
    Expired,
}

internal sealed class KeyStatusConverter() : JsonStringEnumConverter<KeyStatus>(JsonNamingPolicy.SnakeCaseLower, allowIntegerValues: false);

/// <summary>That of the app by an administrator of the auth app (its ADR-026 §8), as it is now.</summary>
internal sealed record Approval(AppKeys Keys, KeyStatus ApprovedStatus, KeyStatus NextStatus)
{
    /// <summary>The next key, if it is approved and so takes the place of the approved one.</summary>
    public AppKey? NewlyApproved => NextStatus == KeyStatus.Approved ? Keys.Next : null;

    /// <summary>The key the app can use now.</summary>
    public AppKey? Usable => NewlyApproved ?? (ApprovedStatus == KeyStatus.Approved ? Keys.Approved : null);
}
