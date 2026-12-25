package schedules

import (
	"errors"
	"time"
)

type ScheduleService struct{}

func NewScheduleService() *ScheduleService {
	return &ScheduleService{}
}

// ListScheduleItemByDate
func (s *ScheduleService) ListScheduleItemByDate(schedule *CycledSchedule, educationStartDate time.Time, date time.Time) ([]ScheduleItem, error) {
	if s == nil {
		return nil, errors.New("schedule can not be nil")
	}

	if date.Before(educationStartDate) {
		return nil, errors.New("invalid date")
	}

	offset := (int(educationStartDate.Weekday()) + 6) % 7
	weekstart := educationStartDate.Truncate(24*time.Hour).AddDate(0, 0, -offset)

	days := int(date.Truncate(24*time.Hour).Sub(weekstart).Hours() / 24)
	weekNumber := days/7 + 1

	weekType := WeekTypeUneven
	if weekNumber%2 == 0 {
		weekType = WeekTypeEven
	}

	weekday := date.Weekday()

	var result []ScheduleItem

	if weekday != time.Sunday && !schedule.isPracticeDate(date) {
		dayItems := schedule.ListItemByWeekday(weekday)
		for _, item := range dayItems {
			if item.Date != nil {
				continue
			}

			if item.Weektype == nil {
				continue
			}

			switch *item.Weektype {
			case WeekTypeDateSpecific:
				continue
			default:
				if *item.Weektype == weekType || *item.Weektype == WeekTypeBoth {
					itemCopy := item
					itemCopy.Date = &date
					itemCopy.Weeknum = &weekNumber
					result = append(result, itemCopy)
				}
			}
		}
	}

	// Разовые занятия — ищутся по ВСЕМ дням недели, сравнение по дате
	// гарантирует, что найдётся разовое занятие, даже если оно хранится
	// под "неправильным" weekday из-за особенностей сохранения в БД
	normalizedDate := date.Truncate(24 * time.Hour)
	for _, dayItems := range schedule.Items {
		for _, item := range dayItems {
			if item.Date != nil {
				itemNormalizedDate := item.Date.Truncate(24 * time.Hour)
				if itemNormalizedDate.Equal(normalizedDate) {
					itemCopy := item
					itemCopy.Weeknum = &weekNumber
					result = append(result, itemCopy)
				}
			}
		}
	}

	return result, nil
}
