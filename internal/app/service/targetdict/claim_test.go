package targetdict

import (
	"context"
	"errors"
	"testing"

	mapping "ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestClaimTargetBrowserKeepsID(t *testing.T) {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://root:root@127.0.0.1:5452/dsp_db?sslmode=disable")
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { conn.Close(ctx) })

	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })

	q := mapping.New(tx)
	base := "claim-" + uuid.NewString()
	created, err := q.GetOrCreateTargetBrowser(ctx, base)
	if err != nil || created == nil {
		t.Fatal(err)
	}

	webview := base + " (Webview)"
	claimed, err := q.ClaimTargetBrowser(ctx, mapping.ClaimTargetBrowserParams{Name: webview, Base: base})
	if err != nil || claimed == nil {
		t.Fatal(err)
	}
	if claimed.ID != created.ID || claimed.Name != webview {
		t.Fatalf("claim id %d name %q, created %d", claimed.ID, claimed.Name, created.ID)
	}
	if _, err := q.GetTargetBrowserByName(ctx, base); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("base row: %v", err)
	}

	browserName := base + " (Browser)"
	other, err := q.ClaimTargetBrowser(ctx, mapping.ClaimTargetBrowserParams{Name: browserName, Base: base})
	if err != nil || other == nil {
		t.Fatal(err)
	}
	if other.ID == created.ID || other.Name != browserName {
		t.Fatalf("second kind id %d name %q", other.ID, other.Name)
	}

	again, err := q.ClaimTargetBrowser(ctx, mapping.ClaimTargetBrowserParams{Name: webview, Base: base})
	if err != nil || again == nil {
		t.Fatal(err)
	}
	if again.ID != created.ID || again.Name != webview {
		t.Fatalf("repeat id %d name %q", again.ID, again.Name)
	}
}
