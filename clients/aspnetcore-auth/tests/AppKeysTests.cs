using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Logging.Abstractions;

namespace Teppen.AspNetCore.Auth.Tests;

/// <summary>How the auth app approves a key is tested through HTTP in clients/contract.</summary>
public sealed class AppKeysTests : IDisposable
{
    private readonly string _directory = Directory.CreateTempSubdirectory().FullName;

    private string File => Path.Combine(_directory, "secret", "app-key.json");

    private AppKeyRepository Keys(string appId = "app-a", ILogger<AppKeyRepository>? logger = null) =>
        new(appId, new FileKeyStore(File), logger ?? NullLogger<AppKeyRepository>.Instance);

    public void Dispose() => Directory.Delete(_directory, recursive: true);

    [Fact]
    public async Task Goes_on_with_the_same_key_after_a_restart()
    {
        var next = await Keys().FindOrMakeNextAsync();
        Assert.True(next.Is(await Keys().FindOrMakeNextAsync()));

        await Keys().ApproveNextAsync(next);

        var keys = await Keys().FindAsync();
        Assert.True(next.Is(keys.Approved));
        Assert.Null(keys.Next);
    }

    [Fact]
    public async Task Approves_no_other_key_than_the_next_one()
    {
        var first = await Keys().FindOrMakeNextAsync();
        await Keys().ApproveNextAsync(first);
        await Keys().FindOrMakeNextAsync();

        await Keys().ApproveNextAsync(first);

        Assert.NotNull((await Keys().FindAsync()).Next);
    }

    [Fact]
    public async Task Keeps_the_key_to_the_owner_of_the_file_and_out_of_the_repository()
    {
        await Keys().FindOrMakeNextAsync();

        if (!OperatingSystem.IsWindows())
        {
            Assert.Equal(UnixFileMode.UserRead | UnixFileMode.UserWrite, System.IO.File.GetUnixFileMode(File));
        }
        var directory = Path.GetDirectoryName(File)!;
        Assert.Equal([".gitignore", "app-key.json"], Directory.GetFiles(directory).Select(Path.GetFileName).Order());
        Assert.Equal("*\n", await System.IO.File.ReadAllTextAsync(Path.Combine(directory, ".gitignore")));
    }

    [Theory]
    [InlineData("""{"app_id": "app-a", "approved_key": "a secret", "next_key": null}""")]
    [InlineData("a secret")]
    [InlineData("""{"app_id": "app-other", "approved_key": "a secret", "next_key": null}""")]
    public async Task Has_no_key_where_it_cannot_be_read_and_does_not_log_it(string text)
    {
        await new FileKeyStore(File).WriteAsync(text);
        var log = new LogOfTest();

        Assert.Equal(AppKeys.None, await Keys(logger: log).FindAsync());

        Assert.NotEmpty(log.Lines);
        Assert.DoesNotContain(log.Lines, line => line.Contains("a secret"));
    }

    private sealed class LogOfTest : ILogger<AppKeyRepository>
    {
        public List<string> Lines { get; } = [];

        public IDisposable? BeginScope<TState>(TState state) where TState : notnull => null;
        public bool IsEnabled(LogLevel logLevel) => true;
        public void Log<TState>(LogLevel logLevel, EventId eventId, TState state, Exception? exception, Func<TState, Exception?, string> formatter) =>
            Lines.Add($"{formatter(state, exception)} {exception}");
    }
}
