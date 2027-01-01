using System.Buffers.Text;
using System.Security.Cryptography;
using System.Text.Json;
using Microsoft.IdentityModel.Tokens;

namespace Teppen.AspNetCore.Auth;

/// <summary>What the auth app may know of an AppKey.</summary>
internal sealed record PublicJwk(string Kty, string Crv, string X, string Y);

/// <summary>The key the app proves itself with to the auth app (ES256).</summary>
internal sealed class AppKey
{
    private AppKey(ECDsa key)
    {
        Pem = key.ExportPkcs8PrivateKeyPem();
        var point = key.ExportParameters(includePrivateParameters: false).Q;
        PublicJwk = new PublicJwk("EC", "P-256", Base64Url.EncodeToString(point.X), Base64Url.EncodeToString(point.Y));
    }

    /// <summary>A secret.</summary>
    public string Pem { get; }

    public PublicJwk PublicJwk { get; }

    /// <summary>That of RFC 7638, as the auth app's screens show it.</summary>
    public string Thumbprint => Base64Url.EncodeToString(
        new JsonWebKey { Kty = PublicJwk.Kty, Crv = PublicJwk.Crv, X = PublicJwk.X, Y = PublicJwk.Y }.ComputeJwkThumbprint());

    public static AppKey Generate()
    {
        using var key = ECDsa.Create(ECCurve.NamedCurves.nistP256);
        return new AppKey(key);
    }

    /// <exception cref="CryptographicException"></exception>
    public static AppKey Parse(string pem)
    {
        using var key = ECDsa.Create();
        try
        {
            key.ImportFromPem(pem);
        }
        catch (ArgumentException)
        {
            throw new CryptographicException("not PEM"); // without the text, which is a secret
        }
        return key.ExportParameters(includePrivateParameters: false).Curve.Oid.Value == ECCurve.NamedCurves.nistP256.Oid.Value
            ? new AppKey(key)
            : throw new CryptographicException("not a key of ES256");
    }

    public bool Is(AppKey? other) => PublicJwk == other?.PublicJwk;

    /// <summary>
    /// That of RFC 7523, with the public key in the header for a key the auth app does not know yet.
    /// </summary>
    public string Assertion(string appId, string subject, string issuerUrl, DateTimeOffset now)
    {
        var issuedAt = now.ToUnixTimeSeconds();
        var header = new { alg = "ES256", jwk = PublicJwk };
        var claims = new { iss = appId, sub = subject, aud = issuerUrl, iat = issuedAt, exp = issuedAt + 60 };
        var signed = $"{Encode(header)}.{Encode(claims)}";
        using var key = ECDsa.Create();
        key.ImportFromPem(Pem);
        return $"{signed}.{Base64Url.EncodeToString(key.SignData(System.Text.Encoding.ASCII.GetBytes(signed), HashAlgorithmName.SHA256))}";
    }

    private static string Encode<T>(T part) => Base64Url.EncodeToString(JsonSerializer.SerializeToUtf8Bytes(part, Json.Options));
}
