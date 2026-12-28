//go:build integration

package postgres

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/kms"
	"github.com/IT-TEPPEN/auth/internal/platform/kms/local"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
)

var pg *pgtest.Server

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	if pg, err = pgtest.Start(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	pg.Stop(ctx)
	os.Exit(code)
}

func newEnvelope(t *testing.T) *kms.Envelope {
	t.Helper()
	masterKey := make([]byte, kms.DataKeySize)
	if _, err := rand.Read(masterKey); err != nil {
		t.Fatal(err)
	}
	keys, err := local.New(masterKey)
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := kms.NewEnvelope(keys)
	if err != nil {
		t.Fatal(err)
	}
	return envelope
}

func newDB(t *testing.T) *database.DB {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	return database.NewDB(pool)
}

var now = time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

type auditEvents struct{ events []audit.Event }

func (a *auditEvents) Record(_ context.Context, e audit.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	a.events = append(a.events, e)
	return nil
}

func newItem(t *testing.T, items *PostgresItemRepository, group, name string, secrets map[string]string) *domain.Item {
	t.Helper()
	expiresAt := now.Add(90 * 24 * time.Hour)
	attributes, err := domain.NewAttributes(map[string]string{"host": "db.internal", "user": "app", "port": "5432"})
	if err != nil {
		t.Fatal(err)
	}
	secretFields, err := domain.NewSecretFields(secrets)
	if err != nil {
		t.Fatal(err)
	}
	values := domain.ItemValues{
		GroupID: domain.RestoreGroupID(group), Kind: domain.ItemKindGeneric, Name: domain.RestoreItemName(name),
		Tags: []domain.Tag{domain.RestoreTag("prod"), domain.RestoreTag("db")}, Usage: domain.UsageSystem,
		Attributes: attributes, Secrets: secretFields, ExpiresAt: &expiresAt,
	}
	id, err := items.NextID(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	by, err := domain.NewAccountID(7)
	if err != nil {
		t.Fatal(err)
	}
	item, err := domain.NewItem(id, values, by, now)
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func TestCreateFindAndOpen(t *testing.T) {
	ctx := context.Background()
	items := NewPostgresItemRepository(newDB(t), newEnvelope(t), &auditEvents{})
	secrets := map[string]string{"password": "s3cret", "note": "<&>"}
	item := newItem(t, items, "group-a", "本番 DB", secrets)
	if err := items.Create(ctx, item); err != nil {
		t.Fatal(err)
	}

	found, err := items.Find(ctx, item.ID())
	if err != nil || found == nil {
		t.Fatalf("Find = %v, %v", found, err)
	}
	if found.GroupID() != item.GroupID() || found.Name() != item.Name() || found.Kind() != domain.ItemKindGeneric ||
		found.Usage() != domain.UsageSystem || found.Status() != domain.StatusActive || found.Version() != 1 ||
		found.Attributes() != item.Attributes() || !found.ExpiresAt().Equal(*item.ExpiresAt()) ||
		fmt.Sprint(domain.Tags(found.Tags())) != "[prod db]" {
		t.Errorf("found %+v, created %+v", found, item)
	}
	if _, ok := found.SecretToSeal(); ok {
		t.Error("Find opened the secret")
	}

	opened, err := items.OpenSecret(ctx, item.ID(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(opened.Reveal(), secrets) {
		t.Errorf("opened %v", opened.Reveal())
	}
}

func TestTheSecretIsSealed(t *testing.T) {
	ctx := context.Background()
	db := newDB(t)
	items := NewPostgresItemRepository(db, newEnvelope(t), &auditEvents{})
	item := newItem(t, items, "group-a", "トークン", map[string]string{"token": "glpat-plain-value"})
	if err := items.Create(ctx, item); err != nil {
		t.Fatal(err)
	}
	var found bool
	err := db.Q(ctx).QueryRow(ctx, `
		SELECT position('glpat-plain-value' in encode(ciphertext, 'escape')) > 0 FROM secret_item_versions WHERE item_id = $1`,
		item.ID().String()).Scan(&found)
	if err != nil || found {
		t.Errorf("plaintext in the row: %v, %v", found, err)
	}

	// Another master key (the signing keys' one) does not open it.
	other := NewPostgresItemRepository(db, newEnvelope(t), &auditEvents{})
	if _, err := other.OpenSecret(ctx, item.ID(), 1); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("opened with another master key: %v", err)
	}
}

func TestASealedSecretMovedToAnotherItemDoesNotOpen(t *testing.T) {
	ctx := context.Background()
	db := newDB(t)
	items := NewPostgresItemRepository(db, newEnvelope(t), &auditEvents{})
	a := newItem(t, items, "group-a", "a", map[string]string{"token": "of a"})
	b := newItem(t, items, "group-b", "b", map[string]string{"token": "of b"})
	for _, item := range []*domain.Item{a, b} {
		if err := items.Create(ctx, item); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Q(ctx).Exec(ctx, `
		UPDATE secret_item_versions SET (ciphertext, encrypted_key) =
		       (SELECT ciphertext, encrypted_key FROM secret_item_versions WHERE item_id = $1)
		 WHERE item_id = $2`, a.ID().String(), b.ID().String()); err != nil {
		t.Fatal(err)
	}
	if _, err := items.OpenSecret(ctx, b.ID(), 1); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("opened a moved secret: %v", err)
	}
}

func TestDuplicateNameInAGroup(t *testing.T) {
	ctx := context.Background()
	items := NewPostgresItemRepository(newDB(t), newEnvelope(t), &auditEvents{})
	secrets := map[string]string{"password": "x"}
	if err := items.Create(ctx, newItem(t, items, "group-a", "同じ名前", secrets)); err != nil {
		t.Fatal(err)
	}
	if err := items.Create(ctx, newItem(t, items, "group-a", "同じ名前", secrets)); !errors.Is(err, domain.ErrDuplicateItemName) {
		t.Errorf("same name in a group: %v", err)
	}
	if err := items.Create(ctx, newItem(t, items, "group-b", "同じ名前", secrets)); err != nil {
		t.Errorf("same name in another group: %v", err)
	}
}

func TestNotFound(t *testing.T) {
	ctx := context.Background()
	items := NewPostgresItemRepository(newDB(t), newEnvelope(t), &auditEvents{})
	missing := domain.RestoreItemID("secret-missing1")
	if found, err := items.Find(ctx, missing); found != nil || err != nil {
		t.Errorf("Find = %v, %v", found, err)
	}
	if _, err := items.OpenSecret(ctx, missing, 1); !errors.Is(err, domain.ErrItemNotFound) {
		t.Errorf("OpenSecret of a missing item: %v", err)
	}
	item := newItem(t, items, "group-a", "a", map[string]string{"token": "x"})
	if err := items.Create(ctx, item); err != nil {
		t.Fatal(err)
	}
	if _, err := items.OpenSecret(ctx, item.ID(), 2); !errors.Is(err, domain.ErrItemNotFound) {
		t.Errorf("OpenSecret of a missing version: %v", err)
	}
}

func TestUpdateKeepsOnlyThePreviousVersion(t *testing.T) {
	ctx := context.Background()
	events := &auditEvents{}
	db := newDB(t)
	items := NewPostgresItemRepository(db, newEnvelope(t), events)
	item := newItem(t, items, "group-a", "a", map[string]string{"token": "v1"})
	if err := items.Create(ctx, item); err != nil {
		t.Fatal(err)
	}
	by, _ := domain.NewAccountID(7)
	for i, token := range []string{"v2", "v3"} {
		secret, _ := domain.NewSecretFields(map[string]string{"token": token})
		at := now.Add(time.Duration(i+1) * time.Minute)
		if err := items.Update(ctx, item.ID(), func(_ context.Context, item *domain.Item) error { return item.Replace(by, secret, nil, at) }); err != nil {
			t.Fatal(err)
		}
	}
	found, _ := items.Find(ctx, item.ID())
	if found.Version() != 3 || found.ExpiresAt() != nil {
		t.Errorf("found %+v", found)
	}
	for version, want := range map[int64]string{2: "v2", 3: "v3"} {
		if opened, err := items.OpenSecret(ctx, item.ID(), version); err != nil || opened.Reveal()["token"] != want {
			t.Errorf("version %d: %v", version, err)
		}
	}
	if _, err := items.OpenSecret(ctx, item.ID(), 1); !errors.Is(err, domain.ErrItemNotFound) {
		t.Errorf("version 1 is kept: %v", err)
	}

	// A change that changes nothing stores nothing.
	if err := items.Update(ctx, item.ID(), func(_ context.Context, item *domain.Item) error { item.SetActive(by, true, now); return nil }); err != nil {
		t.Fatal(err)
	}
	if err := items.Update(ctx, item.ID(), func(_ context.Context, item *domain.Item) error { item.Delete(by); return nil }); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := db.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM secret_item_versions WHERE item_id = $1`, item.ID().String()).Scan(&left); err != nil || left != 0 {
		t.Errorf("versions left: %d %v", left, err)
	}
	if found, err := items.Find(ctx, item.ID()); found != nil || err != nil {
		t.Errorf("deleted item: %v %v", found, err)
	}
	if err := items.Update(ctx, item.ID(), func(_ context.Context, _ *domain.Item) error { return nil }); !errors.Is(err, domain.ErrItemNotFound) {
		t.Errorf("update a deleted item: %v", err)
	}
	if len(events.events) != 4 {
		t.Errorf("events = %+v", events.events)
	}
}

func TestUpdateRefusesAnItemChangedMeanwhile(t *testing.T) {
	ctx := context.Background()
	items := NewPostgresItemRepository(newDB(t), newEnvelope(t), &auditEvents{})
	item := newItem(t, items, "group-a", "a", map[string]string{"token": "v1"})
	if err := items.Create(ctx, item); err != nil {
		t.Fatal(err)
	}
	by, _ := domain.NewAccountID(7)
	err := items.Update(ctx, item.ID(), func(ctx context.Context, item *domain.Item) error {
		// Another request suspends it first.
		if err := items.Update(ctx, item.ID(), func(_ context.Context, other *domain.Item) error {
			other.SetActive(by, false, now.Add(time.Second))
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		item.ChangeUsage(by, domain.UsageShown, now.Add(2*time.Second))
		return nil
	})
	if !errors.Is(err, domain.ErrItemChanged) {
		t.Errorf("err = %v", err)
	}
}

func TestSharesAreStoredWithTheItemAndGoWithIt(t *testing.T) {
	ctx := context.Background()
	db := newDB(t)
	items := NewPostgresItemRepository(db, newEnvelope(t), &auditEvents{})
	shared := newItem(t, items, "group-a", "shared", map[string]string{"token": "x"})
	owned := newItem(t, items, "group-b", "owned", map[string]string{"token": "y"})
	other := newItem(t, items, "group-c", "other", map[string]string{"token": "z"})
	for _, item := range []*domain.Item{shared, owned, other} {
		if err := items.Create(ctx, item); err != nil {
			t.Fatal(err)
		}
	}
	by, _ := domain.NewAccountID(7)
	groupB, _ := domain.NewGroupID("group-b")
	groupC, _ := domain.NewGroupID("group-c")
	until := now.Add(24 * time.Hour)
	share := func(group domain.GroupID, expiresAt *time.Time, at time.Time) {
		t.Helper()
		if err := items.Update(ctx, shared.ID(), func(_ context.Context, item *domain.Item) error { return item.Share(by, group, expiresAt, at) }); err != nil {
			t.Fatal(err)
		}
	}
	share(groupB, &until, now.Add(time.Minute))
	share(groupC, nil, now.Add(2*time.Minute))

	found, _ := items.Find(ctx, shared.ID())
	shares := found.Shares()
	if len(shares) != 2 || shares[0].Group() != groupB || !shares[0].ExpiresAt().Equal(until) || shares[1].Group() != groupC || shares[1].ExpiresAt() != nil {
		t.Fatalf("shares = %+v", shares)
	}

	usable, err := items.ListOwnedOrSharedWith(ctx, []domain.GroupID{groupB})
	// Both were created at the same time, so their order is that of their random ids.
	if err != nil || len(usable) != 2 || !slices.ContainsFunc(usable, func(i *domain.Item) bool { return i.ID() == shared.ID() }) ||
		!slices.ContainsFunc(usable, func(i *domain.Item) bool { return i.ID() == owned.ID() }) {
		t.Errorf("ListOwnedOrSharedWith = %v, %v", usable, err)
	}
	if owns, err := items.ListOf(ctx, []domain.GroupID{groupB}); err != nil || len(owns) != 1 {
		t.Errorf("ListOf = %v, %v", owns, err)
	}

	if err := items.Update(ctx, shared.ID(), func(_ context.Context, item *domain.Item) error {
		return item.Unshare(by, groupB, now.Add(3*time.Minute))
	}); err != nil {
		t.Fatal(err)
	}
	if found, _ := items.Find(ctx, shared.ID()); len(found.Shares()) != 1 || found.Shares()[0].Group() != groupC {
		t.Errorf("after unshare: %+v", found.Shares())
	}
	if err := items.Update(ctx, shared.ID(), func(_ context.Context, item *domain.Item) error { item.Delete(by); return nil }); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := db.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM secret_item_shares`).Scan(&left); err != nil || left != 0 {
		t.Errorf("shares left: %d %v", left, err)
	}
}
