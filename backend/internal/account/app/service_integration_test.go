//go:build integration

// External test package: infra imports app to implement its ports.
package app_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/account/infra"
	"github.com/IT-TEPPEN/auth/internal/platform/audit"
	"github.com/IT-TEPPEN/auth/internal/platform/database"
	"github.com/IT-TEPPEN/auth/internal/platform/pgtest"
	"github.com/IT-TEPPEN/auth/internal/platform/principal"
	"github.com/IT-TEPPEN/auth/internal/platform/principal/principaltest"
	"github.com/IT-TEPPEN/auth/internal/platform/validation"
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

// auditEvents stands in for the audit context. The writer itself is tested there.
type auditEvents struct {
	mu     sync.Mutex
	events []audit.Event
}

func (a *auditEvents) Record(_ context.Context, e audit.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, e)
	return nil
}

// summary lists the events as "actor action target result reason".
func (a *auditEvents) summary() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for _, e := range a.events {
		target := "-"
		if e.Target != nil {
			target = e.Target.Type + "/" + e.Target.ID
		}
		out = append(out, strings.TrimSpace(fmt.Sprintf("%s%s %s %s %s %s",
			e.Actor.Type, prefixed(e.Actor.ID), e.Action, target, e.Result, e.Reason)))
	}
	return out
}

// details prints the details of the last event with the action (fmt prints map keys sorted).
func (a *auditEvents) details(action string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := len(a.events) - 1; i >= 0; i-- {
		if a.events[i].Action == action {
			return fmt.Sprint(a.events[i].Details)
		}
	}
	return "(not recorded)"
}

// organizations stands in for the organization context: organization 5 exists.
type organizations struct{}

func (organizations) Exists(_ context.Context, id int64) (bool, error) { return id == 5, nil }

func (organizations) NamesOf(_ context.Context, ids []int64) (map[int64]string, error) {
	out := map[int64]string{}
	for _, id := range ids {
		if id == 5 {
			out[id] = "総務課"
		}
	}
	return out, nil
}

func prefixed(id string) string {
	if id == "" {
		return ""
	}
	return "/" + id
}

type sentMail struct {
	mu       sync.Mutex
	messages []domain.Notification
}

func (s *sentMail) Notify(_ context.Context, n domain.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = append(s.messages, n)
	return nil
}

func (s *sentMail) subjects() string {
	var out []string
	for _, m := range s.messages {
		out = append(out, m.Subject())
	}
	return strings.Join(out, ",")
}

func (s *sentMail) linkCode(t *testing.T) string {
	t.Helper()
	body := s.messages[len(s.messages)-1].Body()
	start, end := strings.Index(body, "code="), strings.Index(body, "\n※")
	if start < 0 || end < 0 {
		t.Fatalf("リンクがありません: %s", body)
	}
	return body[start+5 : end]
}

// revokedSessions stands in for the session context.
type revokedSessions struct {
	mu       sync.Mutex
	accounts []int64
	// signedOut lists the accounts whose sign-ins ended, with nothing else revoked.
	signedOut []int64
	err       error
}

func (r *revokedSessions) EndAllSignIns(_ context.Context, accountID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	r.signedOut = append(r.signedOut, accountID)
	return nil
}

func (r *revokedSessions) RevokeAll(_ context.Context, accountID int64) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return 0, r.err
	}
	r.accounts = append(r.accounts, accountID)
	return 2, nil
}

// managedSystemUsers stands in for the systemuser context: solely maps an account to the system users
// it alone manages.
type managedSystemUsers struct {
	mu          sync.Mutex
	solely      map[int64][]app.SystemUserRef
	deactivated []string
	deleted     []string
	// unmanaged lists the accounts removed from the managers of system users.
	unmanaged []int64
	err       error
}

func (m *managedSystemUsers) Delete(_ context.Context, _ int64, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.deleted = append(m.deleted, id)
	return nil
}

func (m *managedSystemUsers) RemoveManager(_ context.Context, _, accountID int64) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unmanaged = append(m.unmanaged, accountID)
	return nil, nil
}

func (m *managedSystemUsers) SolelyManaged(_ context.Context, accountID int64) ([]app.SystemUserRef, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.solely[accountID], nil
}

func (m *managedSystemUsers) Deactivate(_ context.Context, _ int64, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.deactivated = append(m.deactivated, id)
	return nil
}

// managedGroups stands in for the group context: solely maps an account to the groups it alone
// manages.
type managedGroups struct {
	mu     sync.Mutex
	solely map[int64][]app.GroupRef
	// removed lists the accounts taken out of every group.
	removed []int64
	// unmanaged lists the groups told they lost their only manager.
	unmanaged []string
}

func (m *managedGroups) SolelyManaged(_ context.Context, accountID int64) ([]app.GroupRef, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.solely[accountID], nil
}

func (m *managedGroups) RemoveAccount(_ context.Context, _, accountID int64) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.removed = append(m.removed, accountID)
	return nil, nil
}

func (m *managedGroups) LeftWithoutManager(_ context.Context, _ int64, groupIDs []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unmanaged = append(m.unmanaged, groupIDs...)
	return nil
}

// managedApps stands in for the client context: solely maps an account to the apps it alone owns.
type managedApps struct {
	solely map[int64][]app.AppRef
	// removed lists the accounts taken off the owners of every app.
	removed []int64
}

func (m *managedApps) SolelyOwned(_ context.Context, accountID int64) ([]app.AppRef, error) {
	return m.solely[accountID], nil
}

func (m *managedApps) RemoveOwner(_ context.Context, _, accountID int64) error {
	m.removed = append(m.removed, accountID)
	return nil
}

// noOrganizations stands in for the organization context, which has no organizations.
type noOrganizations struct{}

func (noOrganizations) Exists(context.Context, int64) (bool, error) { return false, nil }

func (noOrganizations) NamesOf(context.Context, []int64) (map[int64]string, error) {
	return map[int64]string{}, nil
}

type fixture struct {
	svc      service
	pool     *pgxpool.Pool
	accounts *infra.PostgresAccountRepository
	mail     *sentMail
	audit    *auditEvents
	sessions *revokedSessions
	systems  *managedSystemUsers
	groups   *managedGroups
	apps     *managedApps
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	return newFixtureWithAdmin(t, "")
}

// newFixtureWithAdmin sets the startup admin's email (APP_ADMIN_EMAIL).
func newFixtureWithAdmin(t *testing.T, adminEmail string) fixture {
	t.Helper()
	pool := pg.Connect(t, pg.NewDatabase(t))
	if _, err := database.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	db := database.NewDB(pool)
	auditLog := &auditEvents{}
	f := fixture{pool: pool, accounts: infra.NewPostgresAccountRepository(db, auditLog), mail: &sentMail{}, audit: auditLog, sessions: &revokedSessions{},
		systems: &managedSystemUsers{solely: map[int64][]app.SystemUserRef{}}, groups: &managedGroups{solely: map[int64][]app.GroupRef{}},
		apps: &managedApps{solely: map[int64][]app.AppRef{}}}
	organizations := organizations{}
	f.svc.ensureAdmin = app.NewEnsureAdminInternalUsecase(app.EnsureAdminInternalDeps{AccountRepository: f.accounts, PasswordHasherPort: infra.Argon2PasswordHasher{}})
	f.svc.getAccount = app.NewGetAccountInternalUsecase(app.GetAccountInternalDeps{AccountRepository: f.accounts})
	f.svc.setUserActive = app.NewSetUserActiveUsecase(app.SetUserActiveDeps{
		AccountRepository: f.accounts, OrganizationDirectoryPort: organizations, SessionRevokerPort: f.sessions,
		ManagedSystemUsersPort: f.systems, ManagedGroupsPort: f.groups, ManagedAppsPort: f.apps, AdminEmail: adminEmail,
	})
	f.svc.deleteUser = app.NewDeleteUserUsecase(app.DeleteUserDeps{
		AccountRepository: f.accounts, OrganizationDirectoryPort: organizations, SessionRevokerPort: f.sessions,
		ManagedSystemUsersPort: f.systems, ManagedGroupsPort: f.groups, ManagedAppsPort: f.apps, PasswordHasherPort: infra.Argon2PasswordHasher{}, AdminEmail: adminEmail,
	})
	f.svc.listUsers = app.NewListUsersUsecase(app.ListUsersDeps{
		AccountRepository: f.accounts, OrganizationDirectoryPort: organizations, AdminEmail: adminEmail,
	})
	f.svc.getUser = app.NewGetUserUsecase(app.GetUserDeps{AccountRepository: f.accounts, OrganizationDirectoryPort: organizations})
	f.svc.registerProfile = app.NewRegisterProfileUsecase(app.RegisterProfileDeps{AccountRepository: f.accounts, OrganizationDirectoryPort: organizations})
	f.svc.updateProfile = app.NewUpdateProfileUsecase(app.UpdateProfileDeps{AccountRepository: f.accounts, OrganizationDirectoryPort: organizations})
	f.svc.setAdmin = app.NewSetAdminUsecase(app.SetAdminDeps{AccountRepository: f.accounts, OrganizationDirectoryPort: organizations})
	f.svc.assignOrganization = app.NewAssignOrganizationUsecase(app.AssignOrganizationDeps{
		AccountRepository: f.accounts, OrganizationDirectoryPort: organizations,
	})
	f.svc.unassignOrganization = app.NewUnassignOrganizationUsecase(app.UnassignOrganizationDeps{AccountRepository: f.accounts})
	f.svc.sendPasswordResetLink = app.NewSendPasswordResetLinkUsecase(app.SendPasswordResetLinkDeps{
		AccountRepository: f.accounts, NotifierPort: f.mail, AuditLogPort: f.audit, APHost: "auth.example.com",
	})
	f.svc.exchangeResetCode = app.NewExchangeResetCodeUsecase(app.ExchangeResetCodeDeps{
		AccountRepository: f.accounts,
	})
	f.svc.resetPassword = app.NewResetPasswordUsecase(app.ResetPasswordDeps{
		AccountRepository: f.accounts, PasswordHasherPort: infra.Argon2PasswordHasher{}, SessionRevokerPort: f.sessions,
	})
	f.svc.updatePassword = app.NewUpdatePasswordUsecase(app.UpdatePasswordDeps{
		AccountRepository: f.accounts, PasswordHasherPort: infra.Argon2PasswordHasher{}, SessionRevokerPort: f.sessions, AuditLogPort: f.audit,
	})
	f.svc.sendVerificationCode = app.NewSendVerificationCodeUsecase(app.SendVerificationCodeDeps{
		AccountRepository: f.accounts, NotifierPort: f.mail,
	})
	f.svc.verifyEmail = app.NewVerifyEmailUsecase(app.VerifyEmailDeps{
		AccountRepository: f.accounts, NotifierPort: f.mail,
	})
	attempts := infra.NewPostgresSignInAttemptRepository(db)
	f.svc.signUp = app.NewSignUpUsecase(app.SignUpDeps{
		AccountRepository: f.accounts, SignInAttemptRepository: attempts, PasswordHasherPort: infra.Argon2PasswordHasher{},
	})
	f.svc.signIn = app.NewSignInUsecase(app.SignInDeps{
		AccountRepository: f.accounts, SignInAttemptRepository: attempts, PasswordHasherPort: infra.Argon2PasswordHasher{},
		NotifierPort: f.mail, AuditLogPort: f.audit,
	})
	f.svc.createUser = app.NewCreateUserUsecase(app.CreateUserDeps{
		AccountRepository: f.accounts, PasswordHasherPort: infra.Argon2PasswordHasher{}, NotifierPort: f.mail, APHost: "auth.example.com",
	})
	return f
}

// service is the account use cases under test, called as the tests read best: one method each.
type service struct {
	ensureAdmin          *app.EnsureAdminInternalUsecase
	getAccount           *app.GetAccountInternalUsecase
	listUsers            *app.ListUsersUsecase
	getUser              *app.GetUserUsecase
	registerProfile      *app.RegisterProfileUsecase
	updateProfile        *app.UpdateProfileUsecase
	setAdmin             *app.SetAdminUsecase
	assignOrganization   *app.AssignOrganizationUsecase
	unassignOrganization *app.UnassignOrganizationUsecase

	sendPasswordResetLink *app.SendPasswordResetLinkUsecase
	exchangeResetCode     *app.ExchangeResetCodeUsecase
	resetPassword         *app.ResetPasswordUsecase
	updatePassword        *app.UpdatePasswordUsecase
	sendVerificationCode  *app.SendVerificationCodeUsecase
	verifyEmail           *app.VerifyEmailUsecase

	signUp     *app.SignUpUsecase
	signIn     *app.SignInUsecase
	createUser *app.CreateUserUsecase

	setUserActive *app.SetUserActiveUsecase
	deleteUser    *app.DeleteUserUsecase
}

func (s service) EnsureAdmin(ctx context.Context, email, password string) (app.EnsureAdminInternalOutput, error) {
	return s.ensureAdmin.Run(ctx, app.EnsureAdminInternalInput{Email: email, Password: password})
}

func (s service) Account(ctx context.Context, id int64) (*domain.Account, error) {
	output, err := s.getAccount.Run(ctx, app.GetAccountInternalInput{AccountID: id})
	return output.Account, err
}

func (s service) SetActive(ctx context.Context, actor principal.Principal, id int64, active, force bool) (app.User, error) {
	output, err := s.setUserActive.Run(ctx, app.SetUserActiveInput{Actor: actor, UserID: id, Active: active, Force: force})
	return output.User, err
}

func (s service) Delete(ctx context.Context, actor principal.Principal, id int64, force bool) (app.User, error) {
	output, err := s.deleteUser.Run(ctx, app.DeleteUserInput{Actor: actor, UserID: id, Force: force})
	return output.User, err
}

func (s service) SignUp(ctx context.Context, email, password string) (*domain.Account, error) {
	output, err := s.signUp.Run(ctx, app.SignUpInput{Email: email, Password: password})
	return output.Account, err
}

// SignIn returns the account as stored after the sign-in.
func (s service) SignIn(ctx context.Context, email, password string, from app.Origin) (*domain.Account, error) {
	output, err := s.signIn.Run(ctx, app.SignInInput{Email: email, Password: password, Origin: from})
	if err != nil {
		return nil, err
	}
	return s.Account(ctx, output.AccountID.Int64())
}

func (s service) CreateUser(ctx context.Context, actor principal.Principal, in app.CreateUserInput) (*domain.Account, error) {
	in.Actor = actor
	output, err := s.createUser.Run(ctx, in)
	return output.Account, err
}

func (s service) SendPasswordResetLink(ctx context.Context, email string) error {
	return s.sendPasswordResetLink.Run(ctx, app.SendPasswordResetLinkInput{Email: email})
}

func (s service) ExchangeResetCode(ctx context.Context, code string) (string, time.Time, error) {
	output, err := s.exchangeResetCode.Run(ctx, app.ExchangeResetCodeInput{Code: code})
	return output.Token, output.ExpiresAt, err
}

func (s service) ResetPassword(ctx context.Context, token, password string) error {
	return s.resetPassword.Run(ctx, app.ResetPasswordInput{Token: token, Password: password})
}

func (s service) UpdatePassword(ctx context.Context, actor principal.Principal, current, next *string) error {
	return s.updatePassword.Run(ctx, app.UpdatePasswordInput{Actor: actor, Current: current, New: next})
}

func (s service) SendVerificationCode(ctx context.Context, actor principal.Principal) error {
	return s.sendVerificationCode.Run(ctx, app.SendVerificationCodeInput{Actor: actor})
}

func (s service) VerifyEmail(ctx context.Context, actor principal.Principal, code *string) error {
	return s.verifyEmail.Run(ctx, app.VerifyEmailInput{Actor: actor, Code: code})
}

func (s service) Users(ctx context.Context, input app.ListUsersInput) ([]app.User, error) {
	output, err := s.listUsers.Run(ctx, input)
	return output.Users, err
}

func (s service) User(ctx context.Context, id int64) (app.User, error) {
	output, err := s.getUser.Run(ctx, app.GetUserInput{UserID: id})
	return output.User, err
}

func (s service) RegisterProfile(ctx context.Context, actor principal.Principal, in app.ProfileInput) (app.User, error) {
	output, err := s.registerProfile.Run(ctx, app.RegisterProfileInput{Actor: actor, Profile: in})
	return output.User, err
}

func (s service) UpdateProfile(ctx context.Context, actor principal.Principal, in app.ProfileInput) (app.User, error) {
	output, err := s.updateProfile.Run(ctx, app.UpdateProfileInput{Actor: actor, Profile: in})
	return output.User, err
}

func (s service) SetAdmin(ctx context.Context, actor principal.Principal, id int64, admin bool) (app.User, error) {
	output, err := s.setAdmin.Run(ctx, app.SetAdminInput{Actor: actor, UserID: id, Admin: admin})
	return output.User, err
}

func (s service) AssignOrganization(ctx context.Context, actor principal.Principal, userID, organizationID int64) (app.User, error) {
	output, err := s.assignOrganization.Run(ctx, app.AssignOrganizationInput{Actor: actor, UserID: userID, OrganizationID: organizationID})
	return output.User, err
}

func (s service) UnassignOrganization(ctx context.Context, actor principal.Principal, userID int64) error {
	return s.unassignOrganization.Run(ctx, app.UnassignOrganizationInput{Actor: actor, UserID: userID})
}

func (f fixture) count(t *testing.T, table string) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Startup admin

func TestEnsureAdminCreatesAccountAndProfile(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	res, err := f.svc.EnsureAdmin(ctx, "admin@example.com", "admin-password")
	if err != nil || !res.AccountCreated || !res.ProfileCreated {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	a, err := f.accounts.FindByEmail(ctx, "admin@example.com")
	if err != nil || a == nil {
		t.Fatal(err)
	}
	if !a.EmailVerified() || !a.IsAdmin() || a.Profile().EmployeeNum().String() != "admin" || a.Profile().LastName().String() != "admin" {
		t.Errorf("admin = %+v", a.Snapshot())
	}
	if !strings.HasPrefix(a.PasswordHash().Reveal(), "$argon2id$") {
		t.Errorf("hash = %s", a.PasswordHash())
	}
	if _, err := f.svc.SignIn(ctx, "admin@example.com", "admin-password", app.Origin{}); err != nil {
		t.Errorf("作った管理者でサインインできません: %v", err)
	}
}

func TestEnsureAdminKeepsExistingPassword(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if _, err := f.svc.EnsureAdmin(ctx, "admin@example.com", "first-password"); err != nil {
		t.Fatal(err)
	}

	// A different password on restart does not overwrite the existing one, and is not checked.
	res, err := f.svc.EnsureAdmin(ctx, "admin@example.com", "second-password")
	if err != nil || res.AccountCreated || res.ProfileCreated {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if _, err := f.svc.EnsureAdmin(ctx, "admin@example.com", "short"); err != nil {
		t.Fatalf("短いパスワードの設定: err = %v", err)
	}
	if _, err := f.svc.SignIn(ctx, "admin@example.com", "first-password", app.Origin{}); err != nil {
		t.Errorf("元のパスワードでサインインできません: %v", err)
	}
}

func TestEnsureAdminAddsProfileToExistingAccount(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	// Only the account exists, e.g. after a migration.
	if _, err := f.pool.Exec(ctx, `INSERT INTO users (email, password_hash) VALUES ('admin@example.com', '$legacy-sha256$s$00')`); err != nil {
		t.Fatal(err)
	}

	res, err := f.svc.EnsureAdmin(ctx, "admin@example.com", "admin-password")
	if err != nil || res.AccountCreated || !res.ProfileCreated {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	a, _ := f.accounts.FindByEmail(ctx, "admin@example.com")
	if !a.IsAdmin() || !a.Initialized() || a.PasswordHash().Reveal() != "$legacy-sha256$s$00" {
		t.Errorf("admin = %+v", a.Snapshot())
	}
}

func TestEnsureAdminRejectsInvalidSettings(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	// The admin password follows the same 8-character minimum.
	if _, err := f.svc.EnsureAdmin(ctx, "admin@example.com", "short"); err == nil || !strings.Contains(err.Error(), "APP_ADMIN_PASSWORD") {
		t.Errorf("短いパスワード: err = %v", err)
	}
	if _, err := f.svc.EnsureAdmin(ctx, "not-an-email", "admin-password"); err == nil || !strings.Contains(err.Error(), "APP_ADMIN_EMAIL") {
		t.Errorf("正しくないメールアドレス: err = %v", err)
	}
	if n := f.count(t, "users"); n != 0 {
		t.Errorf("users = %d", n)
	}
}

func TestEnsureAdminWithoutEmailDoesNothing(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	res, err := f.svc.EnsureAdmin(ctx, "", "")
	if err != nil || res != (app.EnsureAdminInternalOutput{}) {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	if n := f.count(t, "users"); n != 0 {
		t.Errorf("users = %d", n)
	}
}

func TestEnsureAdminConcurrentStartup(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := f.svc.EnsureAdmin(ctx, "admin@example.com", "admin-password")
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	if n := f.count(t, "users"); n != 1 {
		t.Errorf("users = %d", n)
	}
}

// ID issuance

// IDs are issued before saving and continue after migrated IDs.
func TestNextIDContinuesSequence(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if _, err := f.pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES (41, 'old@example.com', 'x');
		SELECT setval(pg_get_serial_sequence('users', 'id'), 41)`); err != nil {
		t.Fatal(err)
	}

	a, err := f.svc.SignUp(ctx, "new@example.com", "right-password")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID().Int64() != 42 {
		t.Errorf("id = %d", a.ID())
	}
}

// Sign-in

func TestSignInWithLegacyPasswordRehashes(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	sum := sha256.Sum256([]byte("Salt012345" + "legacy-pass"))
	if _, err := f.pool.Exec(ctx, `INSERT INTO users (email, email_verified, password_hash) VALUES ('old@example.com', true, $1)`,
		"$legacy-sha256$Salt012345$"+hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}

	a, err := f.svc.SignIn(ctx, "old@example.com", "legacy-pass", app.Origin{})
	if err != nil {
		t.Fatal(err)
	}
	if a.Email().String() != "old@example.com" || a.Initialized() {
		t.Errorf("account = %+v", a.Snapshot())
	}
	saved, _ := f.accounts.FindByEmail(ctx, "old@example.com")
	if !strings.HasPrefix(saved.PasswordHash().Reveal(), "$argon2id$") {
		t.Errorf("保存し直されていません: %s", saved.PasswordHash())
	}
	if _, err := f.svc.SignIn(ctx, "old@example.com", "legacy-pass", app.Origin{}); err != nil {
		t.Errorf("保存し直した後: err = %v", err)
	}
}

func TestSignInLocksAfterFiveFailuresAndResetUnlocks(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, err := f.svc.SignUp(ctx, "user@example.com", "right-password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.SignIn(ctx, "nobody@example.com", "wrong", app.Origin{}); !errors.Is(err, app.ErrSignInFailed) {
		t.Fatalf("unknown email: err = %v", err)
	}

	for i := 0; i < 5; i++ {
		if _, err := f.svc.SignIn(ctx, "user@example.com", "wrong", app.Origin{}); !errors.Is(err, app.ErrSignInFailed) {
			t.Fatalf("%d 回目: err = %v", i+1, err)
		}
	}
	if _, err := f.svc.SignIn(ctx, "user@example.com", "right-password", app.Origin{}); !errors.Is(err, app.ErrSignInFailed) {
		t.Errorf("ロック後: err = %v", err)
	}
	if got := f.mail.subjects(); got != "3回連続でログインに失敗しました,アカウントがロックされました" {
		t.Errorf("メール: %s", got)
	}

	// A password reset unlocks the account.
	if err := f.svc.SendPasswordResetLink(ctx, "user@example.com"); err != nil {
		t.Fatal(err)
	}
	code := f.mail.linkCode(t)
	next, _, err := f.svc.ExchangeResetCode(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResetPassword(ctx, next, "brand-new-password"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.SignIn(ctx, "user@example.com", "brand-new-password", app.Origin{}); err != nil {
		t.Errorf("再設定後: err = %v", err)
	}

	// The audit log has every attempt and the lock (ADR-012).
	id := fmt.Sprint(user.ID().Int64())
	wrong := "anonymous auth:sign_in users/" + id + " failure incorrect_password"
	want := []string{
		"anonymous users:create users/" + id + " success",
		"anonymous auth:sign_in - failure email_not_found",
		wrong, wrong, wrong, wrong, wrong,
		"system users:lock users/" + id + " success",
		"anonymous auth:sign_in users/" + id + " failure account_locked",
		"anonymous users:request_password_reset users/" + id + " success",
		"anonymous users:open_password_link users/" + id + " success",
		"anonymous users:set_password users/" + id + " success",
		"user/" + id + " auth:sign_in users/" + id + " success",
	}
	if got := f.audit.summary(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("audit log:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// The reset unlocked the account.
	if got := f.audit.details("users:set_password"); got != "map[after:map[is_locked:false] before:map[is_locked:true]]" {
		t.Errorf("users:set_password details = %s", got)
	}
	// Both the link code and the reset token are single-use.
	if _, _, err := f.svc.ExchangeResetCode(ctx, code); !errors.Is(err, app.ErrPasswordTokenNotFound) {
		t.Errorf("リンクの再利用: err = %v", err)
	}
	if err := f.svc.ResetPassword(ctx, next, "another-password"); !errors.Is(err, app.ErrPasswordTokenNotFound) {
		t.Errorf("トークンの再利用: err = %v", err)
	}
}

func TestResetPasswordKeepsTokenWhenPasswordIsInvalid(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if _, err := f.svc.SignUp(ctx, "user@example.com", "right-password"); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SendPasswordResetLink(ctx, "user@example.com"); err != nil {
		t.Fatal(err)
	}
	next, _, err := f.svc.ExchangeResetCode(ctx, f.mail.linkCode(t))
	if err != nil {
		t.Fatal(err)
	}

	var ve *validation.Error
	if err := f.svc.ResetPassword(ctx, next, "short"); !errors.As(err, &ve) || ve.Fields[0].Field != "password" {
		t.Fatalf("短いパスワード: err = %v", err)
	}
	// A failed attempt changes nothing, so the same token can be retried.
	if err := f.svc.ResetPassword(ctx, next, "long-enough-password"); err != nil {
		t.Errorf("やり直し: err = %v", err)
	}
}

// A new password, by changing it or through the emailed link, ends the user's sign-ins and revokes
// nothing else; a refused one does neither. If they cannot end, the password stays (ADR-027 §5).
func TestNewPasswordEndsTheSignIns(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	account, err := f.svc.SignUp(ctx, "user@example.com", "first-password")
	if err != nil {
		t.Fatal(err)
	}
	id := account.ID().Int64()
	user := principaltest.User(id, false)
	signedOut := func(when string, want ...int64) {
		t.Helper()
		if !slices.Equal(f.sessions.signedOut, want) || len(f.sessions.accounts) != 0 {
			t.Errorf("%s: signed out %v and revoked %v, want %v and none", when, f.sessions.signedOut, f.sessions.accounts, want)
		}
	}
	current, wrong, short, second, third := "first-password", "wrong-password", "short", "second-password", "third-password"

	if err := f.svc.UpdatePassword(ctx, user, &wrong, &second); !errors.Is(err, app.ErrWrongCurrentPassword) {
		t.Fatalf("wrong current password: %v", err)
	}
	var ve *validation.Error
	if err := f.svc.UpdatePassword(ctx, user, &current, &short); !errors.As(err, &ve) {
		t.Fatalf("short password: %v", err)
	}
	signedOut("refused")

	f.sessions.err = errors.New("session context down")
	if err := f.svc.UpdatePassword(ctx, user, &current, &second); !errors.Is(err, f.sessions.err) {
		t.Fatalf("sign-ins not ended: %v", err)
	}
	f.sessions.err = nil
	if _, err := f.svc.SignIn(ctx, "user@example.com", current, app.Origin{}); err != nil {
		t.Errorf("the password changed without ending them: %v", err)
	}

	if err := f.svc.UpdatePassword(ctx, user, &current, &second); err != nil {
		t.Fatal(err)
	}
	signedOut("changed", id)

	if err := f.svc.SendPasswordResetLink(ctx, "user@example.com"); err != nil {
		t.Fatal(err)
	}
	token, _, err := f.svc.ExchangeResetCode(ctx, f.mail.linkCode(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResetPassword(ctx, token, short); !errors.As(err, &ve) {
		t.Fatalf("short password: %v", err)
	}
	signedOut("reset refused", id)
	if err := f.svc.ResetPassword(ctx, token, third); err != nil {
		t.Fatal(err)
	}
	signedOut("reset", id, id)
}

func TestCreateUserIsAtomic(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	admin := principaltest.User(1, true)
	in := func(email, num string) app.CreateUserInput {
		last, first := "山田", "太郎"
		return app.CreateUserInput{Email: &email, ProfileInput: app.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first}}
	}
	if _, err := f.svc.CreateUser(ctx, admin, in("a@example.com", "A001")); err != nil {
		t.Fatal(err)
	}

	// A duplicate employee number leaves neither an account nor a password token behind.
	if _, err := f.svc.CreateUser(ctx, admin, in("b@example.com", "A001")); !errors.Is(err, domain.ErrDuplicateEmployeeNum) {
		t.Fatalf("err = %v", err)
	}
	if n := f.count(t, "users"); n != 1 {
		t.Errorf("users = %d", n)
	}
	if n := f.count(t, "password_tokens"); n != 1 {
		t.Errorf("password_tokens = %d", n)
	}
	if got := f.mail.subjects(); got != "ユーザー作成のお知らせ" {
		t.Errorf("メール: %s", got)
	}
	if _, err := f.svc.CreateUser(ctx, principaltest.User(1, false), in("c@example.com", "A003")); !errors.Is(err, app.ErrNotAllowedCreateUser) {
		t.Errorf("管理者でない: err = %v", err)
	}
}

func TestVerifyEmail(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	a, err := f.svc.SignUp(ctx, "user@example.com", "right-password")
	if err != nil {
		t.Fatal(err)
	}
	actor := principaltest.User(a.ID().Int64(), false)
	if err := f.svc.SendVerificationCode(ctx, actor); err != nil {
		t.Fatal(err)
	}
	body := f.mail.messages[0].Body()
	code := body[strings.Index(body, "[")+1 : strings.Index(body, "]")]

	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	if err := f.svc.VerifyEmail(ctx, actor, &wrong); !errors.Is(err, app.ErrVerificationCodeMismatch) {
		t.Errorf("間違い: err = %v", err)
	}
	if err := f.svc.VerifyEmail(ctx, actor, &code); err != nil {
		t.Fatal(err)
	}
	saved, _ := f.accounts.FindByID(ctx, a.ID())
	if !saved.EmailVerified() {
		t.Error("検証済みになっていません")
	}
	id := fmt.Sprint(a.ID().Int64())
	want := []string{
		"anonymous users:create users/" + id + " success",
		"user/" + id + " users:send_verification_code users/" + id + " success",
		"user/" + id + " users:verify_email users/" + id + " failure code_mismatch",
		"user/" + id + " users:verify_email users/" + id + " success",
	}
	if got := f.audit.summary(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("audit log:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := f.audit.details("users:verify_email"); got != "map[after:map[email_verified:true] before:map[email_verified:false]]" {
		t.Errorf("users:verify_email details = %s", got)
	}
}

// Addresses are unique without regard to case (migration 0004): one address, one account.
func TestEmailIgnoresCase(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, err := f.svc.SignUp(ctx, "Taro@Example.com", "right-password"); err != nil {
		t.Fatal(err)
	}

	if _, err := f.svc.SignUp(ctx, "taro@example.com", "other-password"); !errors.Is(err, domain.ErrDuplicateEmail) {
		t.Errorf("same address in another case: err = %v", err)
	}
	a, err := f.svc.SignIn(ctx, "TARO@EXAMPLE.COM", "right-password", app.Origin{})
	if err != nil {
		t.Fatalf("sign-in in another case: %v", err)
	}
	if a.Email().String() != "Taro@example.com" {
		t.Errorf("stored as %q, want the address as entered (domain in lower case)", a.Email().String())
	}

	// Failures in any case count towards the lock.
	for _, email := range []string{"taro@example.com", "TARO@example.com", "Taro@EXAMPLE.com", "tArO@example.com", "taro@Example.COM"} {
		if _, err := f.svc.SignIn(ctx, email, "wrong", app.Origin{}); !errors.Is(err, app.ErrSignInFailed) {
			t.Fatalf("%s: err = %v", email, err)
		}
	}
	if _, err := f.svc.SignIn(ctx, "Taro@Example.com", "right-password", app.Origin{}); !errors.Is(err, app.ErrSignInFailed) {
		t.Errorf("not locked after 5 failures in mixed case: err = %v", err)
	}
}

// Changes keep the values before and after; the password never appears (ADR-012).
func TestUserChangesAreAudited(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if _, err := f.pool.Exec(ctx, "INSERT INTO organizations (id, name) VALUES (5, '総務課')"); err != nil {
		t.Fatal(err)
	}
	admin := principaltest.User(1000, true)
	email, num, last, first := "hanako@example.com", "A001", "山田", "花子"
	created, err := f.svc.CreateUser(ctx, admin, app.CreateUserInput{
		Email: &email, ProfileInput: app.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first},
	})
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID().Int64()
	if _, err := f.svc.SetAdmin(ctx, admin, id, true); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.AssignOrganization(ctx, admin, id, 5); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.UnassignOrganization(ctx, admin, id); err != nil {
		t.Fatal(err)
	}
	user := principaltest.User(id, false)
	newLast := "佐藤"
	if _, err := f.svc.UpdateProfile(ctx, user, app.ProfileInput{EmployeeNum: &num, LastName: &newLast, FirstName: &first}); err != nil {
		t.Fatal(err)
	}
	wrong, next := "not-the-password", "new-password-123"
	if err := f.svc.UpdatePassword(ctx, user, &wrong, &next); !errors.Is(err, app.ErrWrongCurrentPassword) {
		t.Fatalf("wrong current password: %v", err)
	}

	sid := fmt.Sprint(id)
	want := []string{
		"user/1000 users:create users/" + sid + " success",
		"user/1000 users:grant_admin users/" + sid + " success",
		"user/1000 users:assign_organization users/" + sid + " success",
		"user/1000 users:unassign_organization users/" + sid + " success",
		"user/" + sid + " users:update_profile users/" + sid + " success",
		"user/" + sid + " users:change_password users/" + sid + " failure incorrect_password",
	}
	if got := f.audit.summary(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("audit log:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	details := map[string]string{
		"users:create": "map[after:map[email:hanako@example.com email_verified:true employee_num:A001 first_name:花子 " +
			"is_admin:false is_locked:false last_name:山田 organization_id:<nil> phs_number:<nil> status:active]]",
		"users:grant_admin":           "map[after:map[is_admin:true] before:map[is_admin:false]]",
		"users:assign_organization":   "map[after:map[organization_id:5] before:map[organization_id:<nil>]]",
		"users:unassign_organization": "map[after:map[organization_id:<nil>] before:map[organization_id:5]]",
		"users:update_profile":        "map[after:map[last_name:佐藤] before:map[last_name:山田]]",
		"users:change_password":       "map[]",
	}
	for action, want := range details {
		if got := f.audit.details(action); got != want {
			t.Errorf("%s details = %s, want %s", action, got, want)
		}
	}
}

// Each change saves the whole account, so two at once must not undo each other.
func TestConcurrentChangesKeepEachOther(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	admin := principaltest.User(1000, true)
	email, num, first := "hanako@example.com", "A001", "花子"
	created, err := f.svc.CreateUser(ctx, admin, app.CreateUserInput{
		Email: &email, ProfileInput: app.ProfileInput{EmployeeNum: &num, LastName: &first, FirstName: &first},
	})
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID().Int64()
	user := principaltest.User(id, false)

	for round := range 20 {
		if _, err := f.svc.SetAdmin(ctx, admin, id, false); err != nil {
			t.Fatal(err)
		}
		last := fmt.Sprintf("山田%d", round)
		var wg sync.WaitGroup
		wg.Go(func() {
			if _, err := f.svc.SetAdmin(ctx, admin, id, true); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if _, err := f.svc.UpdateProfile(ctx, user, app.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first}); err != nil {
				t.Error(err)
			}
		})
		wg.Wait()
		got, err := f.svc.User(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if !got.Account.IsAdmin() || got.Account.Profile().LastName().String() != last {
			t.Fatalf("round %d: is_admin = %v, last_name = %s", round, got.Account.IsAdmin(), got.Account.Profile().LastName())
		}
	}
}

func TestUpdateProfileNeedsRegisteredProfile(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	a, err := f.svc.SignUp(ctx, "taro@example.com", "password-123")
	if err != nil {
		t.Fatal(err)
	}
	num, last, first := "A001", "山田", "太郎"
	_, err = f.svc.UpdateProfile(ctx, principaltest.User(a.ID().Int64(), false), app.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first})
	if !errors.Is(err, app.ErrUserNotFound) {
		t.Errorf("err = %v", err)
	}
}

// Refused changes leave the user as it was and record nothing but the creation.
func TestUserChangesAreRefused(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	admin := principaltest.User(1000, true)
	newUser := func(email, num string) int64 {
		last, first := "山田", "花子"
		a, err := f.svc.CreateUser(ctx, admin, app.CreateUserInput{
			Email: &email, ProfileInput: app.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first},
		})
		if err != nil {
			t.Fatal(err)
		}
		return a.ID().Int64()
	}
	id := newUser("hanako@example.com", "A001")
	deleted := newUser("deleted@example.com", "A002")
	if _, err := f.svc.Delete(ctx, admin, deleted, false); err != nil {
		t.Fatal(err)
	}
	signedUp, err := f.svc.SignUp(ctx, "taro@example.com", "password-123")
	if err != nil {
		t.Fatal(err)
	}
	before := len(f.audit.summary())

	if _, err := f.svc.SetAdmin(ctx, principaltest.User(id, false), deleted, true); !errors.Is(err, app.ErrNotAllowedSetAdmin) {
		t.Errorf("SetAdmin by a user: %v", err)
	}
	if _, err := f.svc.AssignOrganization(ctx, admin, id, 6); !errors.Is(err, app.ErrOrganizationNotFound) {
		t.Errorf("AssignOrganization to an unknown organization: %v", err)
	}
	if err := f.svc.UnassignOrganization(ctx, admin, deleted); !errors.Is(err, app.ErrUserDeleted) {
		t.Errorf("UnassignOrganization of a deleted user: %v", err)
	}
	if _, err := f.svc.User(ctx, signedUp.ID().Int64()); !errors.Is(err, app.ErrUserNotFound) {
		t.Errorf("User without a profile: %v", err)
	}

	if got := f.audit.summary()[before:]; len(got) != 0 {
		t.Errorf("recorded %v", got)
	}
	u, err := f.svc.User(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if u.Account.Profile().OrganizationID() != nil {
		t.Errorf("organization = %v", *u.Account.Profile().OrganizationID())
	}
}

// A link works once, even when two requests use it at the same time.
func TestLinkWorksOnceUnderConcurrency(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if _, err := f.svc.SignUp(ctx, "taro@example.com", "password-123"); err != nil {
		t.Fatal(err)
	}
	for round := range 10 {
		if err := f.svc.SendPasswordResetLink(ctx, "taro@example.com"); err != nil {
			t.Fatal(err)
		}
		code := f.mail.linkCode(t)
		tokens := make(chan string, 2)
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() {
				if next, _, err := f.svc.ExchangeResetCode(ctx, code); err == nil {
					tokens <- next
				} else if !errors.Is(err, app.ErrPasswordTokenNotFound) {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		close(tokens)
		if len(tokens) != 1 {
			t.Fatalf("round %d: %d exchanges succeeded", round, len(tokens))
		}
		next := <-tokens
		errs := make(chan error, 2)
		for i := range 2 {
			wg.Go(func() { errs <- f.svc.ResetPassword(ctx, next, fmt.Sprintf("new-password-%d-%d", round, i)) })
		}
		wg.Wait()
		close(errs)
		succeeded := 0
		for err := range errs {
			switch {
			case err == nil:
				succeeded++
			case !errors.Is(err, app.ErrPasswordTokenNotFound):
				t.Error(err)
			}
		}
		if succeeded != 1 {
			t.Fatalf("round %d: %d resets succeeded", round, succeeded)
		}
	}
}

// After too many mistakes the code is replaced and mailed again; the old one no longer works.
func TestVerifyEmailReissuesTheCode(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	a, err := f.svc.SignUp(ctx, "user@example.com", "right-password")
	if err != nil {
		t.Fatal(err)
	}
	actor := principaltest.User(a.ID().Int64(), false)
	if err := f.svc.SendVerificationCode(ctx, actor); err != nil {
		t.Fatal(err)
	}
	codeOf := func(i int) string {
		body := f.mail.messages[i].Body()
		return body[strings.Index(body, "[")+1 : strings.Index(body, "]")]
	}
	first := codeOf(0)
	wrong := "000000"
	if first == wrong {
		wrong = "111111"
	}
	for range 2 {
		if err := f.svc.VerifyEmail(ctx, actor, &wrong); !errors.Is(err, app.ErrVerificationCodeMismatch) {
			t.Fatalf("mistake: %v", err)
		}
	}
	if err := f.svc.VerifyEmail(ctx, actor, &wrong); !errors.Is(err, app.ErrVerificationCodeReissued) {
		t.Fatalf("third mistake: %v", err)
	}
	if len(f.mail.messages) != 2 {
		t.Fatalf("%d mails, want the new code mailed", len(f.mail.messages))
	}
	second := codeOf(1)
	if second != first {
		if err := f.svc.VerifyEmail(ctx, actor, &first); !errors.Is(err, app.ErrVerificationCodeMismatch) {
			t.Errorf("old code: %v", err)
		}
	}
	if err := f.svc.VerifyEmail(ctx, actor, &second); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentMistakesAllCount(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	a, err := f.svc.SignUp(ctx, "user@example.com", "right-password")
	if err != nil {
		t.Fatal(err)
	}
	actor := principaltest.User(a.ID().Int64(), false)
	if err := f.svc.SendVerificationCode(ctx, actor); err != nil {
		t.Fatal(err)
	}
	body := f.mail.messages[0].Body()
	wrong := "000000"
	if body[strings.Index(body, "[")+1:strings.Index(body, "]")] == wrong {
		wrong = "111111"
	}
	errs := make(chan error, 3)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() { errs <- f.svc.VerifyEmail(ctx, actor, &wrong) })
	}
	wg.Wait()
	close(errs)
	reissued := 0
	for err := range errs {
		switch {
		case errors.Is(err, app.ErrVerificationCodeReissued):
			reissued++
		case !errors.Is(err, app.ErrVerificationCodeMismatch):
			t.Error(err)
		}
	}
	if reissued != 1 {
		t.Errorf("%d reissues after 3 concurrent mistakes, want 1", reissued)
	}
}

func TestResetLinkAnswers(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if _, err := f.svc.SignUp(ctx, "taro@example.com", "password-123"); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SendPasswordResetLink(ctx, "taro@example.com"); err != nil {
		t.Fatal(err)
	}
	code := f.mail.linkCode(t)
	// The emailed code does not set the password; the link is answered before the (invalid) password.
	if err := f.svc.ResetPassword(ctx, code, ""); !errors.Is(err, app.ErrPasswordTokenNotFound) {
		t.Errorf("ResetPassword with the emailed code: %v", err)
	}
	before := time.Now()
	next, expiresAt, err := f.svc.ExchangeResetCode(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	if d := expiresAt.Sub(before); d < 9*time.Minute || d > 11*time.Minute {
		t.Errorf("the token expires in %v, want 10 minutes", d)
	}
	if err := f.svc.ResetPassword(ctx, next, "new-password-123"); err != nil {
		t.Fatal(err)
	}
}

func TestFailuresCountFromTheLastSuccess(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if _, err := f.svc.SignUp(ctx, "user@example.com", "right-password"); err != nil {
		t.Fatal(err)
	}
	var signUps int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM sign_in_attempts WHERE email = 'user@example.com' AND succeeded`).Scan(&signUps); err != nil {
		t.Fatal(err)
	}
	if signUps != 1 {
		t.Fatalf("the sign-up is %d successful attempts, want 1", signUps)
	}
	wrong := func() {
		t.Helper()
		if _, err := f.svc.SignIn(ctx, "user@example.com", "wrong-password", app.Origin{}); !errors.Is(err, app.ErrSignInFailed) {
			t.Fatal(err)
		}
	}
	for range 3 {
		wrong()
	}
	if _, err := f.svc.SignIn(ctx, "user@example.com", "right-password", app.Origin{}); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		wrong()
	}
	if len(f.mail.messages) != 2 {
		t.Errorf("%d mails, want a warning after each 3 failures in a row", len(f.mail.messages))
	}
	if _, err := f.svc.SignIn(ctx, "user@example.com", "right-password", app.Origin{}); err != nil {
		t.Errorf("locked after 6 failures with a success between: %v", err)
	}
}

func TestCreatedUserLinkHost(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	email, num, last, first := "new@example.com", "N001", "山田", "花子"
	_, err := f.svc.CreateUser(ctx, principaltest.User(1, true), app.CreateUserInput{
		Email: &email, ProfileInput: app.ProfileInput{EmployeeNum: &num, LastName: &last, FirstName: &first},
	})
	if err != nil {
		t.Fatal(err)
	}
	if body := f.mail.messages[0].Body(); !strings.Contains(body, "http://auth.example.com/") {
		t.Errorf("the link is not on AP_HOST: %s", body)
	}
}
