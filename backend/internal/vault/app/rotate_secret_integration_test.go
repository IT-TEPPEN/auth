//go:build integration

package app_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/vault/app"
	"github.com/IT-TEPPEN/auth/internal/vault/domain"
	"github.com/IT-TEPPEN/auth/internal/vault/infra"
)

// rotations is an item of a real database user, who is not an administrator there.
type rotations struct {
	*itemsFixture
	t      *testing.T
	server *url.URL
	admin  func(sql string)
	role   string
	id     string
}

const firstPassword = "first-password"

func newRotations(t *testing.T) *rotations {
	f := newItems(t, groups{"group-a": {1: app.Manager, 2: app.Member}, "group-b": {3: app.Manager}})
	server, err := url.Parse(pg.URL(t, "postgres"))
	if err != nil {
		t.Fatal(err)
	}
	pool := pg.Connect(t, "postgres")
	r := &rotations{itemsFixture: f, t: t, server: server, role: fmt.Sprintf("app_%d", time.Now().UnixNano())}
	r.admin = func(sql string) {
		t.Helper()
		if _, err := pool.Exec(context.Background(), sql); err != nil {
			t.Fatal(err)
		}
	}
	r.admin("CREATE ROLE " + r.role + " LOGIN PASSWORD '" + firstPassword + "'")
	r.id = r.item("db", server.Port())
	return r
}

func (r *rotations) item(name, port string) string {
	r.t.Helper()
	in := input(principaltest.User(2, false), "group-a", name)
	in.Kind = "db:postgres"
	in.Attributes = map[string]string{"host": r.server.Hostname(), "port": port, "database": "postgres", "username": r.role, "sslmode": "disable"}
	in.Secrets = map[string]string{"password": firstPassword}
	out, err := r.register.Run(context.Background(), in)
	if err != nil {
		r.t.Fatal(err)
	}
	return out.Item.ID().String()
}

func (r *rotations) usecase(items domain.ItemRepository, passwords app.PostgresPasswordPort) *app.RotateSecretUsecase {
	return app.NewRotateSecretUsecase(app.RotateSecretDeps{
		ItemRepository: items, GroupPort: groups{"group-a": {1: app.Manager, 2: app.Member}, "group-b": {3: app.Manager}},
		PostgresPasswordPort: passwords, AuditLogPort: r.events,
	})
}

func (r *rotations) rotate(id string) (app.RotateSecretOutput, error) {
	return r.usecase(r.items, infra.NewPostgresPasswords(true)).Run(context.Background(), app.RotateSecretInput{Actor: principaltest.User(2, false), ItemID: id})
}

func (r *rotations) password(version int64) string {
	r.t.Helper()
	id, _ := domain.NewItemID(r.id)
	secret, err := r.items.OpenSecret(context.Background(), id, version)
	if err != nil {
		r.t.Fatal(err)
	}
	return secret.RevealPostgresPassword()
}

func (r *rotations) signsIn(password string) bool {
	u := *r.server
	u.User = url.UserPassword(r.role, password)
	conn, err := pgx.Connect(context.Background(), u.String())
	if err != nil {
		return false
	}
	_ = conn.Close(context.Background())
	return true
}

func (r *rotations) lastEvent() audit.Event { return r.events.events[len(r.events.events)-1] }

func TestADatabaseUserChangesItsPassword(t *testing.T) {
	r := newRotations(t)
	r.admin("ALTER ROLE " + r.role + " VALID UNTIL '2099-01-01T00:00:00Z'")
	out, err := r.rotate(r.id)
	if err != nil {
		t.Fatal(err)
	}
	if out.Item.Version() != 2 || out.Item.ExpiresAt() == nil || out.Item.ExpiresAt().UTC().Year() != 2099 {
		t.Errorf("item: version %d, expires %v", out.Item.Version(), out.Item.ExpiresAt())
	}
	if next := r.password(2); next == firstPassword || !r.signsIn(next) || r.signsIn(firstPassword) {
		t.Error("the item's password is not the user's")
	}
	e := r.lastEvent()
	if e.Action != "secrets:rotate" || e.Result != audit.Success || e.Actor != audit.UserActor(2) || e.Details["downstream"] != r.server.Host || e.Details["version"] != int64(2) {
		t.Errorf("event %+v", e)
	}
	if all := fmt.Sprintf("%+v", r.events.events); strings.Contains(all, r.password(2)) {
		t.Error("the password is in the audit log")
	}

	r.admin("ALTER ROLE " + r.role + " VALID UNTIL 'infinity'")
	if out, err = r.rotate(r.id); err != nil || out.Item.ExpiresAt() != nil || !r.signsIn(r.password(3)) {
		t.Errorf("again: %v", err)
	}
}

// A server set to keep md5 may have clients that know no SCRAM. This server only takes SCRAM, so the
// test reads what it keeps.
func TestTheServerSaysHowItKeepsThePassword(t *testing.T) {
	r := newRotations(t)
	r.admin("ALTER ROLE " + r.role + " SET password_encryption = 'md5'")
	attributes, err := domain.NewAttributes(map[string]string{
		"host": r.server.Hostname(), "port": r.server.Port(), "database": "postgres", "username": r.role, "sslmode": "disable",
	})
	if err != nil {
		t.Fatal(err)
	}
	user, _ := domain.NewPostgresUser(domain.ItemKindPostgres, attributes)
	current, _ := domain.NewPostgresPassword(firstPassword)
	next, _ := domain.NewPostgresPassword("next")
	if err := infra.NewPostgresPasswords(true).ChangePassword(context.Background(), user, current, next); err != nil {
		t.Fatal(err)
	}
	var kept bool
	err = pg.Connect(t, "postgres").QueryRow(context.Background(),
		"SELECT rolpassword = 'md5' || md5('next' || rolname) FROM pg_authid WHERE rolname = $1", r.role).Scan(&kept)
	if err != nil || !kept {
		t.Errorf("not kept as md5: %v", err)
	}
}

func TestRotationsThatDoNotReachTheDatabaseAreRecorded(t *testing.T) {
	r := newRotations(t)
	for _, tc := range []struct{ id, reason string }{
		{r.item("closed port", "1"), "unreachable"},
		{r.id, "sign_in_refused"},
	} {
		if tc.id == r.id {
			r.admin("ALTER ROLE " + r.role + " PASSWORD 'changed by hand'")
		}
		if _, err := r.rotate(tc.id); !errors.Is(err, app.ErrNotRotated) {
			t.Errorf("%s: %v", tc.reason, err)
		}
		e := r.lastEvent()
		if e.Action != "secrets:rotate" || e.Result != audit.Failure || e.Reason != tc.reason || e.Actor != audit.UserActor(2) || e.Details["downstream"] == "" || e.Target.ID != tc.id {
			t.Errorf("event %+v", e)
		}
	}
	if r.password(1) != firstPassword {
		t.Error("the item changed")
	}
	// The auth app's own host is not connected to outside development.
	_, err := r.usecase(r.items, infra.NewPostgresPasswords(false)).Run(context.Background(), app.RotateSecretInput{Actor: principaltest.User(2, false), ItemID: r.id})
	if host := r.server.Hostname(); (host == "localhost" || host == "127.0.0.1") && !errors.Is(err, app.ErrDownstreamUnreachable) {
		t.Errorf("own host: %v", err)
	}

	// The password a person puts in takes the place of the prepared one, and rotates.
	if _, err := r.replace.Run(context.Background(), app.ReplaceSecretInput{Actor: principaltest.User(2, false), ItemID: r.id, Secrets: map[string]string{"password": "changed by hand"}}); err != nil {
		t.Fatal(err)
	}
	if r.password(2) != "changed by hand" {
		t.Error("the prepared password is current")
	}
	if _, err := r.rotate(r.id); err != nil || !r.signsIn(r.password(3)) {
		t.Errorf("after replacing: %v", err)
	}
}

// stopsBeforeStoring is a server that stops once the database has the new password.
type stopsBeforeStoring struct{ domain.ItemRepository }

var errStopped = errors.New("stopped")

func (stopsBeforeStoring) Update(context.Context, domain.ItemID, func(context.Context, *domain.Item) error) error {
	return errStopped
}

func TestARotationThatStoppedGoesOn(t *testing.T) {
	r := newRotations(t)
	_, err := r.usecase(stopsBeforeStoring{r.items}, infra.NewPostgresPasswords(true)).Run(context.Background(), app.RotateSecretInput{Actor: principaltest.User(2, false), ItemID: r.id})
	if !errors.Is(err, errStopped) || r.signsIn(firstPassword) || r.lastEvent().Reason != "not_stored" {
		t.Fatalf("stopped: %v, %+v", err, r.lastEvent())
	}
	out, err := r.rotate(r.id)
	if err != nil || out.Item.Version() != 2 || !r.signsIn(r.password(2)) {
		t.Errorf("went on: %v", err)
	}
}

// replacesMeanwhile has a person replace the secret once the database has the new password.
type replacesMeanwhile struct {
	app.PostgresPasswordPort
	replace func()
}

func (p replacesMeanwhile) PasswordExpiresAt(ctx context.Context, user domain.PostgresUser, password domain.SecretFields) (*time.Time, error) {
	p.replace()
	return p.PostgresPasswordPort.PasswordExpiresAt(ctx, user, password)
}

func TestTheItemEndsWithThePasswordTheDatabaseTakes(t *testing.T) {
	r := newRotations(t)
	member := principaltest.User(2, false)
	passwords := replacesMeanwhile{infra.NewPostgresPasswords(true), func() {
		if _, err := r.replace.Run(context.Background(), app.ReplaceSecretInput{Actor: member, ItemID: r.id, Secrets: map[string]string{"password": "by hand"}}); err != nil {
			t.Error(err)
		}
	}}
	out, err := r.usecase(r.items, passwords).Run(context.Background(), app.RotateSecretInput{Actor: member, ItemID: r.id})
	if err != nil || out.Item.Version() != 3 || !r.signsIn(r.password(3)) {
		t.Errorf("replaced meanwhile: %v", err)
	}

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			// Who comes late may be told that the item changed.
			if _, err := r.usecase(r.items, infra.NewPostgresPasswords(true)).Run(context.Background(), app.RotateSecretInput{Actor: member, ItemID: r.id}); err != nil && !errors.Is(err, domain.ErrItemChanged) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	id, _ := domain.NewItemID(r.id)
	item, err := r.items.Find(context.Background(), id)
	if err != nil || !r.signsIn(r.password(item.Version())) {
		t.Errorf("at the same time: %v", err)
	}
}

func TestWhatIsNotRotated(t *testing.T) {
	ctx := context.Background()
	r := newRotations(t)
	usecase := r.usecase(r.items, infra.NewPostgresPasswords(true))
	generic, err := r.register.Run(ctx, input(principaltest.User(2, false), "group-a", "generic"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := usecase.Run(ctx, app.RotateSecretInput{Actor: principaltest.User(3, false), ItemID: r.id}); !errors.Is(err, app.ErrNotAllowedReplaceSecret) {
		t.Errorf("outsider: %v", err)
	}
	if _, err := r.rotate(generic.Item.ID().String()); !errors.Is(err, domain.ErrNotRotatable) {
		t.Errorf("generic: %v", err)
	}
	if _, err := r.setActive.Run(ctx, app.SetItemActiveInput{Actor: principaltest.User(1, false), ItemID: r.id}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.rotate(r.id); !errors.Is(err, domain.ErrItemSuspended) {
		t.Errorf("suspended: %v", err)
	}
	if !r.signsIn(firstPassword) {
		t.Error("the password changed")
	}
}
