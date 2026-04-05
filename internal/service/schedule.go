package service

import (
	"context"
	"fmt"
	"time"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type ScheduleService struct {
	roomRepo     RoomRepo
	scheduleRepo ScheduleRepo
	slotRepo     SlotRepo
}

type ScheduleServiceInterface interface {
	CreateScheduleAndGenerateSlots(ctx context.Context, dto CreateScheduleDTO) error
	GenerateAllFutureSlots(ctx context.Context, windowDays int) error
}

func NewScheduleService(rr RoomRepo, sr ScheduleRepo, slr SlotRepo) *ScheduleService {
	return &ScheduleService{roomRepo: rr, scheduleRepo: sr, slotRepo: slr}
}

type CreateScheduleDTO struct {
	RoomID     uuid.UUID
	DaysOfWeek []int
	StartTime  string
	EndTime    string
}

func (s *ScheduleService) CreateScheduleAndGenerateSlots(ctx context.Context, dto CreateScheduleDTO) error {

	if _, err := s.roomRepo.GetRoomByID(ctx, dto.RoomID); err != nil {
		return err
	}

	exists, err := s.scheduleRepo.CheckScheduleExists(ctx, dto.RoomID)
	if err != nil {
		return err
	}
	if exists {
		return domain.ErrScheduleExists
	}

	startTime, err := time.Parse("15:04", dto.StartTime)
	if err != nil {
		return domain.ErrInvalidRequest.WithError(fmt.Errorf("invalid start time format: %w", err))
	}
	endTime, err := time.Parse("15:04", dto.EndTime)
	if err != nil {
		return domain.ErrInvalidRequest.WithError(fmt.Errorf("invalid end time format: %w", err))
	}
	if !endTime.After(startTime) {
		return domain.ErrInvalidRequest.WithError(fmt.Errorf("end time must be after start time"))
	}
	if int(endTime.Sub(startTime).Minutes())%30 != 0 {
		return domain.ErrInvalidRequest.WithError(fmt.Errorf("time range must be a multiple of 30 minutes"))
	}

	timeToPgTime := func(t time.Time) pgtype.Time {
		micros := int64(t.Hour()*3600+t.Minute()*60+t.Second()) * 1000000
		return pgtype.Time{Microseconds: micros, Valid: true}
	}

	pgStartTime := timeToPgTime(startTime)
	pgEndTime := timeToPgTime(endTime)

	return s.roomRepo.WithinTransaction(ctx, func(ctxTx context.Context) error {

		pgDays := make([]int32, len(dto.DaysOfWeek))
		for i, day := range dto.DaysOfWeek {
			if day < 1 || day > 7 {
				return domain.ErrInvalidRequest.WithError(fmt.Errorf("invalid day of week: %d", day))
			}
			pgDays[i] = int32(day)
		}
		scheduleParams := postgres.CreateScheduleParams{
			RoomID:     dto.RoomID,
			DaysOfWeek: pgDays,
			StartTime:  pgStartTime,
			EndTime:    pgEndTime,
		}

		if _, err := s.scheduleRepo.CreateSchedule(ctxTx, scheduleParams); err != nil {
			return err
		}

		now := time.Now().UTC()
		for i := 0; i < 14; i++ {
			targetDate := now.AddDate(0, 0, i)

			weekday := int(targetDate.Weekday())
			if weekday == 0 {
				weekday = 7
			}

			isDayInSchedule := false
			for _, scheduleDay := range dto.DaysOfWeek {
				if weekday == scheduleDay {
					isDayInSchedule = true
					break
				}
			}

			if !isDayInSchedule {
				continue // День не рабочий, пропускаем
			}

			// Создаем границы рабочего дня (собираем дату + время)
			slotStart := time.Date(targetDate.Year(), targetDate.Month(),
				targetDate.Day(), startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
			dayEnd := time.Date(targetDate.Year(), targetDate.Month(),
				targetDate.Day(), endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)

			// Нарезаем слоты по 30 минут
			for slotStart.Before(dayEnd) {
				slotEnd := slotStart.Add(30 * time.Minute)

				// ПОЛНАЯ ИНИЦИАЛИЗАЦИЯ СТРУКТУРЫ СЛОТА
				slotParams := postgres.CreateSlotParams{
					RoomID: dto.RoomID,
					StartTime: pgtype.Timestamptz{
						Time:  slotStart,
						Valid: true,
					},
					EndTime: pgtype.Timestamptz{
						Time:  slotEnd,
						Valid: true,
					},
				}

				if _, err := s.slotRepo.CreateSlot(ctxTx, slotParams); err != nil {
					return err // Откат (Rollback)
				}

				slotStart = slotEnd // Сдвигаем окно
			}
		}

		return nil // Транзакция успешно коммитится!
	})
}

// Helper function to convert pgtype.Time to time.Time

func (s *ScheduleService) GenerateAllFutureSlots(ctx context.Context, windowDays int) error {
	// 1. Получаем все расписания из базы
	schedules, err := s.scheduleRepo.ListAllSchedules(ctx) // Нужно добавить этот метод в интерфейс
	if err != nil {
		return fmt.Errorf("failed to list schedules: %w", err)
	}

	now := time.Now().UTC()

	// 2. Идем по каждому расписанию
	for _, sch := range schedules {
		// Генерируем слоты на указанное количество дней вперед
		for i := 0; i <= windowDays; i++ {
			targetDate := now.AddDate(0, 0, i)

			// Маппинг дня недели (Go 0=Вс -> Наш 7=Вс)
			weekday := int(targetDate.Weekday())
			if weekday == 0 {
				weekday = 7
			}

			// --- ИСПРАВЛЕНИЕ ЗДЕСЬ: Проверяем, есть ли день в массиве ---
			isDayScheduled := false
			for _, d := range sch.DaysOfWeek {
				if int32(weekday) == d {
					isDayScheduled = true
					break
				}
			}

			// Если этого дня нет в расписании текущей комнаты — пропускаем
			if !isDayScheduled {
				continue
			}

			// Если день совпал — нарезаем слоты
			startTimeDuration := time.Duration(sch.StartTime.Microseconds) * time.Microsecond
			slotStart := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, time.UTC).Add(startTimeDuration)

			endTimeDuration := time.Duration(sch.EndTime.Microseconds) * time.Microsecond
			dayEnd := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, time.UTC).Add(endTimeDuration)

			for slotStart.Before(dayEnd) {
				slotEnd := slotStart.Add(30 * time.Minute)

				_, _ = s.slotRepo.CreateSlot(ctx, postgres.CreateSlotParams{
					RoomID: sch.RoomID,
					StartTime: pgtype.Timestamptz{
						Time:  slotStart,
						Valid: true,
					},
					EndTime: pgtype.Timestamptz{
						Time:  slotEnd,
						Valid: true,
					},
				})

				slotStart = slotEnd
			}
		}
	}
	return nil
}
