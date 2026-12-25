package db

import (
	"context"
	"testing"
)

func TestEventNames(t *testing.T) {
	t.Parallel()

	repo := NewPostgresGuestReadModelRepository(testDB)
	ctx := context.Background()

	assertName := func(t *testing.T, want string) {
		t.Helper()

		got, err := repo.FindEventName(ctx, "event-names-event")
		if err != nil {
			t.Fatalf("FindEventName() error = %v", err)
		}

		if got != want {
			t.Errorf("FindEventName() = %q, want %q", got, want)
		}
	}

	assertName(t, "")

	for _, name := range []string{"夏祭り", "秋祭り"} {
		if err := repo.SaveEventName(ctx, "event-names-event", name); err != nil {
			t.Fatalf("SaveEventName() error = %v", err)
		}

		assertName(t, name)
	}
}
