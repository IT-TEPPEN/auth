using System.Text.Encodings.Web;
using System.Text.Json;

namespace Teppen.AspNetCore.Auth;

internal static class Json
{
    public static readonly JsonSerializerOptions Options = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.SnakeCaseLower,
        // A null where the type has none is an error, not a surprise later.
        RespectNullableAnnotations = true,
        RespectRequiredConstructorParameters = false,
        // No JSON of this library is put into HTML, and a cookie has little room.
        Encoder = JavaScriptEncoder.UnsafeRelaxedJsonEscaping,
    };
}
