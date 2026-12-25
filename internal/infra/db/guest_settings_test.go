package db

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	internaljwt "github.com/pj-hoakari/internal-jwt-handling"

	"github.com/pj-hoakari/tolo-guest/internal/domain"
	"github.com/pj-hoakari/tolo-guest/internal/repository"
	"github.com/pj-hoakari/tolo-guest/internal/tenantctx"
)

func TestGuestSettingsRepository(t *testing.T) {
	t.Parallel()

	repo := NewPostgresGuestSettingsRepository(testDB)
	ctx := context.Background()

	settings := domain.GuestSettings{
		EventID:        "guest-settings-event",
		TenantPublicID: "guest-settings-tenant",
		PageCompositions: []domain.PageComposition{
			{Kind: "exit", Components: []domain.Component{domain.ComponentStaffMessages, domain.ComponentCrowd}},
			{Kind: "entrance", Components: []domain.Component{domain.ComponentQueues, domain.ComponentStaffMessages, domain.ComponentCrowd}},
		},
		EventPageComponents: []domain.Component{domain.ComponentCrowd, domain.ComponentGuideMap},
	}

	t.Run("reports an event without settings as not found", func(t *testing.T) {
		if _, err := repo.Find(ctx, "guest-settings-unknown"); !errors.Is(err, repository.ErrGuestSettingsNotFound) {
			t.Errorf("Find() error = %v, want %v", err, repository.ErrGuestSettingsNotFound)
		}
	})

	t.Run("finds the saved settings with their order and tenant", func(t *testing.T) {
		if err := repo.Save(ctx, domain.GuestSettings{
			EventID:             settings.EventID,
			TenantPublicID:      settings.TenantPublicID,
			PageCompositions:    []domain.PageComposition{{Kind: "gone", Components: []domain.Component{domain.ComponentCrowd}}},
			EventPageComponents: []domain.Component{domain.ComponentQueues},
		}); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		if err := repo.Save(ctx, settings); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.Find(ctx, settings.EventID)
		if err != nil {
			t.Fatalf("Find() error = %v", err)
		}

		if !reflect.DeepEqual(got, settings) {
			t.Errorf("Find() = %+v, want %+v", got, settings)
		}
	})

	t.Run("refuses to move an event to another tenant", func(t *testing.T) {
		moved := settings
		moved.TenantPublicID = "guest-settings-other-tenant"
		moved.PageCompositions = nil
		moved.EventPageComponents = nil

		if err := repo.Save(ctx, moved); !errors.Is(err, tenantctx.ErrMismatch) {
			t.Errorf("Save() error = %v, want %v", err, tenantctx.ErrMismatch)
		}

		foreign := internaljwt.ContextWithClaims(ctx, internaljwt.Claims{TenantPublicID: moved.TenantPublicID})
		if _, err := repo.Find(foreign, settings.EventID); !errors.Is(err, tenantctx.ErrMismatch) {
			t.Errorf("Find() for another tenant error = %v, want %v", err, tenantctx.ErrMismatch)
		}

		got, err := repo.Find(ctx, settings.EventID)
		if err != nil {
			t.Fatalf("Find() error = %v", err)
		}

		if !reflect.DeepEqual(got, settings) {
			t.Errorf("Find() after the refused save = %+v, want %+v", got, settings)
		}
	})

	t.Run("finds settings saved without an event page composition with an empty one", func(t *testing.T) {
		unset := domain.GuestSettings{
			EventID:             "guest-settings-unset-event-page",
			TenantPublicID:      settings.TenantPublicID,
			PageCompositions:    []domain.PageComposition{},
			EventPageComponents: nil,
		}
		if err := repo.Save(ctx, unset); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.Find(ctx, unset.EventID)
		if err != nil {
			t.Fatalf("Find() error = %v", err)
		}

		if len(got.EventPageComponents) != 0 {
			t.Errorf("Find() event page components = %v, want none", got.EventPageComponents)
		}
	})

	t.Run("lists the tenant of every event with settings", func(t *testing.T) {
		if err := repo.Save(ctx, domain.GuestSettings{
			EventID:          "guest-settings-second-event",
			TenantPublicID:   "guest-settings-second-tenant",
			PageCompositions: nil,
		}); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.ListEventTenants(ctx)
		if err != nil {
			t.Fatalf("ListEventTenants() error = %v", err)
		}

		for _, want := range []domain.EventTenant{
			{EventID: settings.EventID, TenantPublicID: settings.TenantPublicID},
			{EventID: "guest-settings-second-event", TenantPublicID: "guest-settings-second-tenant"},
		} {
			if !slices.Contains(got, want) {
				t.Errorf("ListEventTenants() = %v, want it to contain %v", got, want)
			}
		}
	})
}

func TestRegisterEventTenant(t *testing.T) {
	t.Parallel()

	repo := NewPostgresGuestSettingsRepository(testDB)
	ctx := context.Background()

	t.Run("lists the tenant of an event without saved settings and keeps the default settings", func(t *testing.T) {
		tenant := domain.EventTenant{EventID: "register-new-event", TenantPublicID: "register-tenant"}
		for range 2 {
			if err := repo.RegisterEventTenant(ctx, tenant); err != nil {
				t.Fatalf("RegisterEventTenant() error = %v", err)
			}
		}

		tenants, err := repo.ListEventTenants(ctx)
		if err != nil {
			t.Fatalf("ListEventTenants() error = %v", err)
		}

		if !slices.Contains(tenants, tenant) {
			t.Errorf("ListEventTenants() = %v, want it to contain %v", tenants, tenant)
		}

		got, err := repo.Find(ctx, tenant.EventID)
		if err != nil {
			t.Fatalf("Find() error = %v", err)
		}

		if !slices.Equal(got.EventComponents(), domain.DefaultComponents()) ||
			!slices.Equal(got.Components("entrance"), domain.DefaultComponents()) {
			t.Errorf("Find() = %+v, want the default compositions", got)
		}

		saved := domain.GuestSettings{
			EventID:             tenant.EventID,
			TenantPublicID:      tenant.TenantPublicID,
			PageCompositions:    []domain.PageComposition{},
			EventPageComponents: []domain.Component{domain.ComponentQueues},
		}
		if err := repo.Save(ctx, saved); err != nil {
			t.Fatalf("Save() after the registration error = %v", err)
		}
	})

	t.Run("keeps the saved settings and tenant", func(t *testing.T) {
		saved := domain.GuestSettings{
			EventID:             "register-saved-event",
			TenantPublicID:      "register-tenant",
			PageCompositions:    []domain.PageComposition{{Kind: "exit", Components: []domain.Component{domain.ComponentCrowd}}},
			EventPageComponents: []domain.Component{domain.ComponentQueues},
		}
		if err := repo.Save(ctx, saved); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		for _, tenantPublicID := range []string{saved.TenantPublicID, "register-other-tenant"} {
			if err := repo.RegisterEventTenant(ctx, domain.EventTenant{EventID: saved.EventID, TenantPublicID: tenantPublicID}); err != nil {
				t.Fatalf("RegisterEventTenant() error = %v", err)
			}
		}

		got, err := repo.Find(ctx, saved.EventID)
		if err != nil {
			t.Fatalf("Find() error = %v", err)
		}

		if !reflect.DeepEqual(got, saved) {
			t.Errorf("Find() = %+v, want %+v", got, saved)
		}
	})
}

func TestEventPageComponentsMigration(t *testing.T) {
	ctx := context.Background()

	migration := func(t *testing.T, name string) string {
		t.Helper()

		body, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", name))
		if err != nil {
			t.Fatalf("read migration %s: %v", name, err)
		}

		return string(body)
	}

	up := migration(t, "000003_guest_event_page_components.up.sql")
	down := migration(t, "000003_guest_event_page_components.down.sql")

	tx, err := testDB.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}

	defer func() { _ = tx.Rollback() }()

	before := `[
		{"kind": "exit", "components": ["staff_messages", "crowd"]},
		{"kind": "entrance", "components": ["queues", "guide_map", "crowd"]}
	]`
	migrated := `[
		{"kind": "exit", "components": ["guide_map", "staff_messages", "crowd"]},
		{"kind": "entrance", "components": ["queues", "guide_map", "crowd"]}
	]`
	reverted := `[
		{"kind": "exit", "components": ["staff_messages", "crowd"]},
		{"kind": "entrance", "components": ["queues", "crowd"]}
	]`

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO guest_settings (event_id, tenant_public_id, page_compositions)
		VALUES ('migration-event', 'migration-tenant', $1), ('migration-empty-event', 'migration-tenant', '[]')`,
		before); err != nil {
		t.Fatalf("insert settings: %v", err)
	}

	assertCompositions := func(t *testing.T, label, want string) {
		t.Helper()

		var equal bool
		if err := tx.GetContext(ctx, &equal, `
			SELECT page_compositions = $1::jsonb FROM guest_settings WHERE event_id = 'migration-event'`, want); err != nil {
			t.Fatalf("%s: select page compositions: %v", label, err)
		}

		if !equal {
			t.Errorf("%s: page compositions differ from %s", label, want)
		}
	}

	for _, label := range []string{"first up", "second up"} {
		if _, err := tx.ExecContext(ctx, up); err != nil {
			t.Fatalf("%s: %v", label, err)
		}

		assertCompositions(t, label, migrated)
	}

	if _, err := tx.ExecContext(ctx, down); err != nil {
		t.Fatalf("down: %v", err)
	}

	assertCompositions(t, "down", reverted)

	var empty string
	if err := tx.GetContext(ctx, &empty, `
		SELECT page_compositions::text FROM guest_settings WHERE event_id = 'migration-empty-event'`); err != nil {
		t.Fatalf("select empty compositions: %v", err)
	}

	if empty != "[]" {
		t.Errorf("empty page compositions = %s, want []", empty)
	}

	var columns int
	if err := tx.GetContext(ctx, &columns, `
		SELECT count(*) FROM information_schema.columns
		WHERE table_name = 'guest_settings' AND column_name = 'event_page_components'`); err != nil {
		t.Fatalf("count columns: %v", err)
	}

	if columns != 0 {
		t.Errorf("event_page_components columns after down = %d, want 0", columns)
	}
}
