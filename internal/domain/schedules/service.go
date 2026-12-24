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

	if schedule.isPracticeDate(date) {
		return nil, nil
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
	if weekday == time.Sunday {
		return nil, nil
	}

	var result []ScheduleItem

	dayItems := schedule.ListItemByWeekday(weekday)
	for _, item := range dayItems {
		if item.Weektype == nil {
			continue
		}

		switch *item.Weektype {
		case WeekTypeDateSpecific:
			if item.Date != nil && item.Date.Truncate(24*time.Hour).Equal(date.Truncate(24*time.Hour)) {
				result = append(result, item)
			}
		default:
			if *item.Weektype == weekType || *item.Weektype == WeekTypeBoth {
				item.Date = &date
				item.Weeknum = &weekNumber
				result = append(result, item)
			}
		}
	}

	return result, nil
}
