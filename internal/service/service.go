package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/Tigr195/Aibolit/internal/domain"
)

const (
	dayStartHour = 8
	dayEndHour   = 22
	roundStep    = 15 * time.Minute
)

var ErrInvalidInput = errors.New("invalid input")

type Store interface {
	Create(ctx context.Context, s domain.Schedule) (int64, error)
	GetByID(ctx context.Context, userID string, id int64) (domain.Schedule, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Schedule, error)
}

type Service struct {
	store  Store
	window time.Duration
	now    func() time.Time
}

func New(store Store, window time.Duration) *Service {
	return &Service{store: store, window: window, now: time.Now}
}

func (s *Service) Create(ctx context.Context, userID, medicine string, freqHours, durationDays int) (int64, error) {
	if userID == "" || medicine == "" ||
		freqHours < 1 || freqHours > dayEndHour-dayStartHour || durationDays < 0 {
		return 0, ErrInvalidInput
	}
	return s.store.Create(ctx, domain.Schedule{
		UserID:         userID,
		Medicine:       medicine,
		FrequencyHours: freqHours,
		DurationDays:   durationDays,
		CreatedAt:      s.now(),
	})
}

func (s *Service) ListIDs(ctx context.Context, userID string) ([]int64, error) {
	list, err := s.store.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(list))
	for _, sch := range list {
		ids = append(ids, sch.ID)
	}
	return ids, nil
}

func (s *Service) Get(ctx context.Context, userID string, id int64) (domain.Schedule, []string, error) {
	sch, err := s.store.GetByID(ctx, userID, id)
	if err != nil {
		return domain.Schedule{}, nil, err
	}
	var times []string
	for _, t := range dailyTimes(sch, s.now()) {
		times = append(times, t.Format("15:04"))
	}
	return sch, times, nil
}

func (s *Service) NextTakings(ctx context.Context, userID string) ([]domain.Taking, error) {
	list, err := s.store.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	until := now.Add(s.window)

	takings := []domain.Taking{}
	for _, sch := range list {
		if !isActive(sch, now) {
			continue
		}
		for _, t := range dailyTimes(sch, now) {
			if !t.Before(now) && !t.After(until) {
				takings = append(takings, domain.Taking{
					ScheduleID: sch.ID,
					Medicine:   sch.Medicine,
					Time:       t.Format("15:04"),
				})
			}
		}
	}
	sort.Slice(takings, func(i, j int) bool { return takings[i].Time < takings[j].Time })
	return takings, nil
}

func isActive(sch domain.Schedule, now time.Time) bool {
	return sch.DurationDays == 0 || now.Before(sch.CreatedAt.AddDate(0, 0, sch.DurationDays))
}

func dailyTimes(sch domain.Schedule, day time.Time) []time.Time {
	y, m, d := day.Date()
	loc := day.Location()
	start := time.Date(y, m, d, dayStartHour, 0, 0, 0, loc)
	end := time.Date(y, m, d, dayEndHour, 0, 0, 0, loc)

	created := sch.CreatedAt.In(loc)
	first := roundUp(time.Date(y, m, d, created.Hour(), created.Minute(), created.Second(), 0, loc))
	if first.Before(start) || first.After(end) {
		first = start
	}

	step := time.Duration(sch.FrequencyHours) * time.Hour
	var times []time.Time
	for t := first; !t.After(end); t = t.Add(step) {
		times = append(times, roundUp(t))
	}
	return times
}

func roundUp(t time.Time) time.Time {
	rem := time.Duration(t.Minute()%15)*time.Minute +
		time.Duration(t.Second())*time.Second +
		time.Duration(t.Nanosecond())
	if rem == 0 {
		return t
	}
	return t.Add(roundStep - rem)
}
