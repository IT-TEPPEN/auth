namespace Teppen.AspNetCore.Auth;

/// <summary>
/// Where the app keeps its private key: one text, a secret. Every process of the app uses the same place.
/// </summary>
public interface IKeyStore
{
    /// <returns>null until the first WriteAsync.</returns>
    Task<string?> ReadAsync();

    /// <summary>Replaces the text as a whole.</summary>
    Task WriteAsync(string text);
}

internal sealed class FileKeyStore(string path) : IKeyStore
{
    private readonly string _path = Path.GetFullPath(path);

    public async Task<string?> ReadAsync()
    {
        try
        {
            // Else Windows would not let another process replace the file meanwhile.
            const FileShare Others = FileShare.ReadWrite | FileShare.Delete;
            await using var file = new FileStream(_path, FileMode.Open, FileAccess.Read, Others);
            using var reader = new StreamReader(file);
            return await reader.ReadToEndAsync();
        }
        catch (Exception e) when (e is FileNotFoundException or DirectoryNotFoundException)
        {
            return null;
        }
    }

    public async Task WriteAsync(string text)
    {
        var directory = Path.GetDirectoryName(_path)!;
        if (!Directory.Exists(directory))
        {
            if (OperatingSystem.IsWindows())
            {
                Directory.CreateDirectory(directory);
            }
            else
            {
                Directory.CreateDirectory(directory, UnixFileMode.UserRead | UnixFileMode.UserWrite | UnixFileMode.UserExecute);
            }
            // A secret stays out of the repository.
            await File.WriteAllTextAsync(Path.Combine(directory, ".gitignore"), "*\n");
        }
        // Renamed into place, so that a reader never sees half of it.
        var temporary = $"{_path}.{Path.GetRandomFileName()}";
        try
        {
            var options = new FileStreamOptions { Mode = FileMode.CreateNew, Access = FileAccess.Write };
            if (!OperatingSystem.IsWindows())
            {
                options.UnixCreateMode = UnixFileMode.UserRead | UnixFileMode.UserWrite;
            }
            await using (var writer = new StreamWriter(temporary, options))
            {
                await writer.WriteAsync(text);
            }
            File.Move(temporary, _path, overwrite: true);
        }
        catch
        {
            File.Delete(temporary);
            throw;
        }
    }
}
