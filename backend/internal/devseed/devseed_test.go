package devseed_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/areas"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/auth"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/devseed"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/testsupport"
)

func TestRun(t *testing.T) {
	pool := testsupport.NewDatabase(t)
	ctx := context.Background()

	if err := devseed.Run(ctx, pool); err != nil {
		t.Fatalf("seed: %v", err)
	}

	authSvc, err := auth.NewService(pool, auth.Options{SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	areaSvc := areas.NewService(pool)
	client := auth.Client{IP: "127.0.0.1"}
	for _, acc := range devseed.Accounts {
		p, _, err := authSvc.Login(ctx, acc.Username, acc.Password, client)
		if err != nil {
			t.Fatalf("login %s: %v", acc.Username, err)
		}
		if p.MustChangePassword {
			t.Errorf("%s must change password", acc.Username)
		}
		visible, err := areaSvc.List(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		want := len(acc.Areas)
		if acc.Areas == nil {
			want = 3
		}
		if len(visible) != want {
			t.Errorf("%s sees %d areas, want %d", acc.Username, len(visible), want)
		}
	}

	if err := devseed.Run(ctx, pool); !errors.Is(err, devseed.ErrNotEmpty) {
		t.Fatalf("second run: got %v, want ErrNotEmpty", err)
	}
}
