package ctr

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestRunSkipsWithoutCreatives(t *testing.T) {
	p := Pass{
		List: func(context.Context) ([]uuid.UUID, error) { return nil, nil },
		Read: func(context.Context) (Report, error) {
			t.Fatal("read")
			return Report{}, nil
		},
		Save: func(context.Context, []uuid.UUID, []float64) (int64, error) {
			t.Fatal("save")
			return 0, nil
		},
	}
	if err := p.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRunSkipsWhenClickHouseOff(t *testing.T) {
	p := Pass{
		List: func(context.Context) ([]uuid.UUID, error) { return []uuid.UUID{uuid.New()}, nil },
		Read: func(context.Context) (Report, error) { return Report{}, nil },
		Save: func(context.Context, []uuid.UUID, []float64) (int64, error) {
			t.Fatal("save")
			return 0, nil
		},
	}
	if err := p.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRunWritesPriorAndNotices(t *testing.T) {
	known := uuid.New()
	fresh := uuid.New()
	var got []float64
	reloads, notices := 0, 0
	p := Pass{
		List: func(context.Context) ([]uuid.UUID, error) {
			return []uuid.UUID{known, fresh}, nil
		},
		Read: func(context.Context) (Report, error) {
			return Report{Live: true, ByID: map[uuid.UUID]Counts{
				known: {Impressions: 100, Clicks: 10},
			}}, nil
		},
		Save: func(_ context.Context, ids []uuid.UUID, ctrs []float64) (int64, error) {
			if len(ids) != 2 || ids[0] != known || ids[1] != fresh {
				t.Fatalf("ids %v", ids)
			}
			got = ctrs
			return 2, nil
		},
		Reload: func(context.Context) error { reloads++; return nil },
		Fanout: func() { notices++ },
	}
	if err := p.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != Smooth(10, 100) || got[1] != Smooth(0, 0) {
		t.Fatalf("ctr %v", got)
	}
	if reloads != 1 || notices != 1 {
		t.Fatalf("reload %d fanout %d", reloads, notices)
	}
}

func TestRunNoChangeSkipsNotice(t *testing.T) {
	p := Pass{
		List: func(context.Context) ([]uuid.UUID, error) { return []uuid.UUID{uuid.New()}, nil },
		Read: func(context.Context) (Report, error) { return Report{Live: true}, nil },
		Save: func(context.Context, []uuid.UUID, []float64) (int64, error) { return 0, nil },
		Reload: func(context.Context) error {
			t.Fatal("reload")
			return nil
		},
		Fanout: func() { t.Fatal("fanout") },
	}
	if err := p.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRunReloadErrorStillNotices(t *testing.T) {
	notices := 0
	p := Pass{
		List:   func(context.Context) ([]uuid.UUID, error) { return []uuid.UUID{uuid.New()}, nil },
		Read:   func(context.Context) (Report, error) { return Report{Live: true}, nil },
		Save:   func(context.Context, []uuid.UUID, []float64) (int64, error) { return 1, nil },
		Reload: func(context.Context) error { return errors.New("reload") },
		Fanout: func() { notices++ },
	}
	if err := p.Run(context.Background()); err == nil || notices != 1 {
		t.Fatalf("err %v notices %d", err, notices)
	}
}

func TestRunReadErrorDoesNotSave(t *testing.T) {
	p := Pass{
		List: func(context.Context) ([]uuid.UUID, error) { return []uuid.UUID{uuid.New()}, nil },
		Read: func(context.Context) (Report, error) { return Report{}, errors.New("ch") },
		Save: func(context.Context, []uuid.UUID, []float64) (int64, error) {
			t.Fatal("save")
			return 0, nil
		},
	}
	if err := p.Run(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}
