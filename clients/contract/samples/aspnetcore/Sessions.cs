using Microsoft.EntityFrameworkCore;
using Teppen.AspNetCore.Auth;

public class AppSession
{
    public required string Key { get; set; }
    public required string Value { get; set; }
    public DateTimeOffset ExpiresAt { get; set; }
}

public class AppDb(DbContextOptions<AppDb> options) : DbContext(options)
{
    public DbSet<AppSession> AppSessions => Set<AppSession>();

    protected override void OnModelCreating(ModelBuilder modelBuilder) =>
        modelBuilder.Entity<AppSession>(session =>
        {
            // The table is the one the tests make.
            session.ToTable("app_sessions").HasKey(s => s.Key);
            session.Property(s => s.Key).HasColumnName("key");
            session.Property(s => s.Value).HasColumnName("value");
            session.Property(s => s.ExpiresAt).HasColumnName("expires_at")
                .HasConversion(time => time.ToUnixTimeSeconds(), seconds => DateTimeOffset.FromUnixTimeSeconds(seconds));
        });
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
