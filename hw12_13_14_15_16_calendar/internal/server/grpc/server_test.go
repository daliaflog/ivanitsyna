package rpc

import (
	"context"
	"testing"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/api"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/app"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage/memory"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRPC(t *testing.T) {
	ctx := context.Background()
	s := server{service: app.App{Store: memorystorage.New()}}
	e := &api.Event{Id: "a", Title: "x", UserId: "u", Start: "2026-01-01T10:00:00Z", End: "2026-01-01T11:00:00Z"}
	if _, err := s.Create(ctx, e); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Create(ctx, e); status.Code(err) != codes.AlreadyExists {
		t.Fatal(err)
	}

	e.UserId = "other"
	if _, err := s.Update(ctx, e); status.Code(err) != codes.NotFound {
		t.Fatal(err)
	}

	if _, err := s.Delete(ctx, &api.Key{Id: "a", UserId: "other"}); status.Code(err) != codes.NotFound {
		t.Fatal(err)
	}

	e.UserId = "u"
	e.Title = "y"
	if _, err := s.Update(ctx, e); err != nil {
		t.Fatal(err)
	}

	for _, fn := range []func(context.Context, *api.Date) (*api.Events, error){s.Day, s.Week, s.Month} {
		list, err := fn(ctx, &api.Date{Value: "2026-01-01"})
		if err != nil || len(list.Events) != 1 || list.Events[0].Title != "y" {
			t.Fatal(list, err)
		}
	}

	if _, err := s.Delete(ctx, &api.Key{Id: "a", UserId: "u"}); err != nil {
		t.Fatal(err)
	}
}
