package rpc

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/api"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/app"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type server struct {
	api.UnimplementedCalendarServer
	service app.App
}

// New создаёт сервер gRPC для работы с календарём.
func New(service app.App) *grpc.Server {
	s := grpc.NewServer(grpc.UnaryInterceptor(logRPC))
	api.RegisterCalendarServer(s, &server{service: service})

	return s
}

// logRPC записывает в журнал сведения о вызове gRPC.
func logRPC(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	start := time.Now()
	res, err := next(ctx, req)
	var client string
	if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		client = p.Addr.String()
	}

	slog.Info("grpc", "client", client, "start", start, "method", info.FullMethod,
		"latency", time.Since(start), "code", status.Code(err), "agent", metadata.ValueFromIncomingContext(ctx, "user-agent"))

	return res, err
}

// translate преобразует ошибку календаря в ошибку gRPC.
func translate(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, storage.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, storage.ErrMissing):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, storage.ErrDuplicate), errors.Is(err, storage.ErrBusy):
		return status.Error(codes.AlreadyExists, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func save(ctx context.Context, v *api.Event, fn func(context.Context, storage.Event) error) (*emptypb.Empty, error) {
	start, err := time.Parse(time.RFC3339Nano, v.Start)
	if err != nil {
		return nil, translate(storage.ErrInvalid)
	}

	end, err := time.Parse(time.RFC3339Nano, v.End)
	if err != nil {
		return nil, translate(storage.ErrInvalid)
	}

	e := storage.Event{
		ID: v.Id, Title: v.Title, UserID: v.UserId, Description: v.Description,
		Start: start, End: end, RemindBefore: (*time.Duration)(v.ReminderNs),
	}

	return &emptypb.Empty{}, translate(fn(ctx, e))
}

// Create добавляет событие в календарь.
func (s *server) Create(ctx context.Context, v *api.Event) (*emptypb.Empty, error) {
	return save(ctx, v, s.service.Create)
}

// Update изменяет существующее событие.
func (s *server) Update(ctx context.Context, v *api.Event) (*emptypb.Empty, error) {
	return save(ctx, v, s.service.Update)
}

// Delete удаляет событие по его идентификатору.
func (s *server) Delete(ctx context.Context, v *api.Key) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, translate(s.service.Delete(ctx, v.Id, v.UserId))
}

// list возвращает события за выбранный период в формате gRPC.
func (s *server) list(ctx context.Context, d *api.Date, period string) (*api.Events, error) {
	date, err := time.Parse(time.DateOnly, d.Value)
	if err != nil {
		return nil, translate(storage.ErrInvalid)
	}

	items, err := s.service.Period(ctx, date, period)
	if err != nil {
		return nil, translate(err)
	}

	res := &api.Events{}

	for _, e := range items {
		res.Events = append(res.Events, &api.Event{
			Id: e.ID, Title: e.Title, UserId: e.UserID, Description: e.Description,
			Start: e.Start.Format(time.RFC3339Nano), End: e.End.Format(time.RFC3339Nano), ReminderNs: (*int64)(e.RemindBefore),
		})
	}

	return res, nil
}

// Day возвращает события за указанный день.
func (s *server) Day(ctx context.Context, d *api.Date) (*api.Events, error) {
	return s.list(ctx, d, "day")
}

// Week возвращает события за семь дней, начиная с указанной даты.
func (s *server) Week(ctx context.Context, d *api.Date) (*api.Events, error) {
	return s.list(ctx, d, "week")
}

// Month возвращает события за месяц, начиная с указанной даты.
func (s *server) Month(ctx context.Context, d *api.Date) (*api.Events, error) {
	return s.list(ctx, d, "month")
}
