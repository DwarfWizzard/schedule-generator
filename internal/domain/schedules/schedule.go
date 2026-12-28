package schedules

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/google/uuid"
)

const (
	MaxPracticeNum = 3
)

var (
	ErrInvalidData      = errors.New("invalid data")
	ErrItemNotFound     = errors.New("item not found")
	ErrPracticeNotFound = errors.New("practice not found")
	ErrItemConflict     = errors.New("item conflict")
)

type ScheduleType int8

const (
	ScheduleTypeCycled ScheduleType = iota + 1
	ScheduleTypeCalendar
)

var scheduleTypeNames = []string{
	"cycled",
	"calendar",
}

func (w ScheduleType) String() string {
	return scheduleTypeNames[w]
}

type Schedule struct {
	ID         uuid.UUID
	EduGroupID uuid.UUID
	Semester   int
	Type       ScheduleType
	Cycled     *CycledSchedule
	Calendar   *CalendarSchedule
}

func (s *Schedule) ListItem() []ScheduleItem {
	if s == nil {
		return nil
	}

	switch s.Type {
	case ScheduleTypeCycled:
		return s.Cycled.ListItem()
	case ScheduleTypeCalendar:
		return s.Calendar.ListItem()
	}

	return nil
}

func (s *Schedule) Practices() []Practice {
	if s == nil {
		return nil
	}

	switch s.Type {
	case ScheduleTypeCycled:
		sort.Slice(s.Cycled.Practices, func(i, j int) bool {
			a := s.Cycled.Practices[i]
			b := s.Cycled.Practices[j]

			if a.Type != b.Type {
				return a.Type < b.Type
			}

			if !a.StartDate.Equal(b.StartDate) {
				return a.StartDate.Before(b.StartDate)
			}

			return a.EndDate.Before(b.EndDate)
		})

		return s.Cycled.Practices
	case ScheduleTypeCalendar:
		return nil
	}

	return nil
}

func (s *Schedule) Validate(admissionYear int) error {
	switch s.Type {
	case ScheduleTypeCycled:
		if err := s.validateSemester(admissionYear, s.Cycled.EndDate); err != nil {
			return err
		}

		return s.Cycled.Validate()
	case ScheduleTypeCalendar:
		return s.Calendar.Validate()
	}

	return fmt.Errorf("unknown schedule")
}

func (s *Schedule) validateSemester(admissionYear int, currentDate time.Time) error {
	if s.Semester < 0 {
		return errors.Join(ErrInvalidData, errors.New("invalid semester value"))
	}

	if currentDate.Year() < admissionYear {
		return errors.Join(ErrInvalidData, fmt.Errorf("admission year %d is in the future", admissionYear))
	}

	calculatedSemester := calculateSemester(admissionYear, currentDate)

	if s.Semester != calculatedSemester {
		return errors.Join(ErrInvalidData, fmt.Errorf("for admission year %d current allowed semester is %d (calculated from date %s), got %d", admissionYear, calculatedSemester, currentDate.Format("2004-01-02"), s.Semester))
	}

	return nil
}

func calculateSemester(admissionYear int, currentDate time.Time) int {

	currentYear := currentDate.Year()
	currentMonth := int(currentDate.Month())

	course := currentYear - admissionYear
	if currentMonth >= 9 {
		course++
	}

	semesterOnCourse := 0
	if currentMonth >= 9 || currentMonth == 1 {
		semesterOnCourse = 1
	}

	semester := course*2 - semesterOnCourse

	return semester
}

type CycledSchedule struct {
	StartDate time.Time
	EndDate   time.Time
	Practices []Practice
	Items     map[time.Weekday][]ScheduleItem
}

// NewCycledSchedule
func NewCycledSchedule(eduGroupID uuid.UUID, semester int, startDate, endDate time.Time, admissionYear int) (*Schedule, error) {
	id := uuid.New()

	schedule := Schedule{
		ID:         id,
		EduGroupID: eduGroupID,
		Semester:   semester,
		Type:       ScheduleTypeCycled,
		Cycled: &CycledSchedule{
			StartDate: startDate,
			EndDate:   endDate,
			Items:     make(map[time.Weekday][]ScheduleItem, 6),
		},
	}

	if err := schedule.validateSemester(admissionYear, endDate); err != nil {
		return nil, err
	}

	return &schedule, nil
}

// ListItem returns ScheduleItem array in weekday ordering
func (s CycledSchedule) ListItem() []ScheduleItem {
	var items []ScheduleItem
	for i := time.Monday; i <= time.Saturday; i++ {
		items = append(items, s.ListItemByWeekday(i)...)
	}

	return items
}

// ListItemByWeekday returns item list for specified weekday
func (s CycledSchedule) ListItemByWeekday(day time.Weekday) []ScheduleItem {
	return s.Items[day]
}

// Validate
func (s CycledSchedule) Validate() error {
	if s.StartDate.IsZero() || s.EndDate.IsZero() {
		return errors.Join(ErrInvalidData, errors.New("both start and end dates can not be empty"))
	}

	if s.StartDate.After(s.EndDate) {
		return errors.Join(ErrInvalidData, errors.New("start date is after end date"))
	}

	return nil
}

// AddItem adds item to schedule
func (s *CycledSchedule) AddItem(
	discipline string,
	teacherID uuid.UUID,
	weekday time.Weekday,
	studentsCount int16,
	lessonNumber int8,
	subgroup int8,
	weektype int8,
	lessonType int8,
	cabinet Cabinet,
	date *time.Time,
) error {
	var argErr error

	if lessonNumber < 0 {
		argErr = errors.Join(argErr, errors.New("invalid lesson number"))
	}

	if subgroup < 0 {
		argErr = errors.Join(argErr, errors.New("invalid subgroup"))
	}

	if weekday == time.Sunday {
		argErr = errors.Join(argErr, errors.New("item can not be created for sunday"))
	}

	if studentsCount < 0 {
		argErr = errors.Join(argErr, errors.New("invalid students count"))
	}

	if len(discipline) == 0 {
		argErr = errors.Join(argErr, errors.New("empty discipline"))
	}

	wt, err := NewWeekType(weektype)
	if err != nil {
		argErr = errors.Join(argErr, err)
	}

	lt, err := NewItemLessonType(lessonType)
	if err != nil {
		argErr = errors.Join(argErr, err)
	}

	if argErr != nil {
		return errors.Join(ErrInvalidData, argErr)
	}

	item := ScheduleItem{
		Discipline:    discipline,
		TeacherID:     teacherID,
		StudentsCount: studentsCount,
		Weekday:       weekday,
		LessonNumber:  lessonNumber,
		Subgroup:      subgroup,
		Weektype:      &wt,
		LessonType:    lt,
		Cabinet:       cabinet,
		Date:          date,
	}

	if vErr := s.validateItem(&item); vErr != nil {
		return errors.Join(ErrInvalidData, vErr)
	}

	s.Items[item.Weekday] = append(s.Items[item.Weekday], item)

	return nil
}

func (s *CycledSchedule) AddExtraItem(
	discipline string,
	teacherID uuid.UUID,
	weekday time.Weekday,
	date *time.Time,
	studentsCount int16,
	lessonNumber int8,
	subgroup int8,
	lessonType int8,
	cabinet Cabinet,
) error {

	var argErr error

	if lessonNumber < 0 {
		argErr = errors.Join(argErr, errors.New("invalid lesson number"))
	}

	if subgroup < 0 {
		argErr = errors.Join(argErr, errors.New("invalid subgroup"))
	}

	if weekday == time.Sunday {
		argErr = errors.Join(argErr, errors.New("item can not be created for sunday"))
	}

	if studentsCount < 0 {
		argErr = errors.Join(argErr, errors.New("invalid students count"))
	}

	if len(discipline) == 0 {
		argErr = errors.Join(argErr, errors.New("empty discipline"))
	}

	lt, err := NewItemLessonType(lessonType)
	if err != nil {
		argErr = errors.Join(argErr, err)
	}

	if argErr != nil {
		return errors.Join(ErrInvalidData, argErr)
	}

	if date == nil {
		return errors.New("date is required for extra lesson")
	}

	if teacherID == uuid.Nil {
		return errors.New("teacherID is required for extra lesson")
	}

	wt := WeekTypeDateSpecific

	item := ScheduleItem{
		Discipline:    discipline,
		TeacherID:     teacherID,
		Weekday:       weekday,
		StudentsCount: studentsCount,
		Date:          date,
		LessonNumber:  lessonNumber,
		Subgroup:      subgroup,
		Weektype:      &wt,
		LessonType:    lt,
		Cabinet:       cabinet,
	}

	if s.Items == nil {
		s.Items = make(map[time.Weekday][]ScheduleItem)
	}

	s.Items[weekday] = append(s.Items[weekday], item)
	return nil
}

// AddPractice
func (s *CycledSchedule) AddPractice(practiceType int8, startDate, endDate time.Time) error {
	if len(s.Practices) >= MaxPracticeNum {
		return fmt.Errorf("max number of practice is %d", MaxPracticeNum)
	}

	t, err := NewPracticeType(practiceType)
	if err != nil {
		return err
	}

	s.Practices = append(s.Practices, Practice{
		Type:      t,
		StartDate: startDate,
		EndDate:   endDate,
	})

	return nil
}

// RemoveItem
func (s *CycledSchedule) RemoveItem(weekday time.Weekday, lessonNumber, subgroup, weektype int8) error {
	var argErr error

	if lessonNumber < 0 {
		argErr = errors.Join(argErr, errors.New("invalid lesson number"))
	}

	if subgroup < 0 {
		argErr = errors.Join(argErr, errors.New("invalid subgroup"))
	}

	wt, err := NewWeekType(weektype)
	if err != nil {
		argErr = errors.Join(argErr, err)
	}

	if argErr != nil {
		return errors.Join(ErrInvalidData, argErr)
	}

	idx := slices.IndexFunc(s.Items[weekday], func(item ScheduleItem) bool {
		return item.LessonNumber == lessonNumber && item.Subgroup == subgroup && *item.Weektype == wt
	})

	if idx < 0 {
		return ErrItemNotFound
	}

	s.Items[weekday] = append(s.Items[weekday][:idx], s.Items[weekday][idx+1:]...)

	return nil
}

func (s *CycledSchedule) RemoveItemByDate(date time.Time, lessonNumber, subgroup int8) error {
	var argErr error

	if lessonNumber < 0 {
		argErr = errors.Join(argErr, errors.New("Invalid lesson number"))
	}

	if subgroup < 0 {
		argErr = errors.Join(argErr, errors.New("Invalid subgroup"))
	}

	if argErr != nil {
		return argErr
	}

	found := false
	for weekday, items := range s.Items {
		for i, item := range items {
			if item.Date != nil && item.Date.Equal(date) && item.LessonNumber == lessonNumber && item.Subgroup == subgroup {
				s.Items[weekday] = append(items[:i], items[i+1:]...)
				found = true
				break
			}
		}
		if found {
			break
		}
	}

	if !found {
		return errors.New("item not found")
	}

	return nil
}

// RemoveItem
func (s *CycledSchedule) RemovePractice(practiceType int8, startDate time.Time, endDate time.Time) error {
	t, err := NewPracticeType(practiceType)
	if err != nil {
		return err
	}

	idx := slices.IndexFunc(s.Practices, func(practice Practice) bool {
		return practice.Type == t && practice.StartDate.Equal(startDate) && practice.EndDate.Equal(endDate)
	})

	if idx < 0 {
		return ErrPracticeNotFound
	}

	s.Practices = append(s.Practices[:idx], s.Practices[idx+1:]...)

	return nil
}

func (s *CycledSchedule) validateItem(item *ScheduleItem) error {
	items := s.Items[item.Weekday]
	if len(items) == 0 {
		return nil
	}

	if item.Weektype == nil {
		return fmt.Errorf("weektype can not be empty in cycled schedule")
	}

	for _, current := range items {
		subgroupConflict :=
			current.Subgroup == item.Subgroup ||
				current.Subgroup == 0 ||
				item.Subgroup == 0

		conflict := (*current.Weektype == *item.Weektype && subgroupConflict) ||
			(*current.Weektype == WeekTypeBoth && (*item.Weektype != WeekTypeBoth || subgroupConflict)) ||
			(*item.Weektype == WeekTypeBoth && (*current.Weektype != WeekTypeBoth || subgroupConflict))

		if current.LessonNumber == item.LessonNumber && conflict {
			return fmt.Errorf("%w: duplicate lesson for this weekday and subgroup on week %v", ErrItemConflict, current.Weektype)
		}
	}

	return nil
}

func (s *CycledSchedule) isPracticeDate(date time.Time) bool {
	for _, practice := range s.Practices {
		if (practice.StartDate.Equal(date) || practice.StartDate.Before(date)) &&
			(practice.EndDate.Equal(date) || practice.EndDate.After(date)) {
			return true
		}
	}

	return false
}

type CalendarSchedule struct {
	Items []ScheduleItem
}

// CalendarScheduleFromCycled returns Calendar Schedule based on Cycled schedule Start and End dates
func CalendarScheduleFromCycled(eduGroupID uuid.UUID, semester int, cycled *CycledSchedule, educationStartDate time.Time) (*Schedule, error) {
	id := uuid.New()

	if cycled == nil {
		return nil, errors.New("nil cycled schedule")
	}

	svc := NewScheduleService()

	var items []ScheduleItem
	for d := cycled.StartDate; !d.After(cycled.EndDate); d = d.AddDate(0, 0, 1) {
		// if d.Weekday() == time.Sunday || cycled.isPracticeDate(d) {
		// 	continue
		// }

		dateItems, err := svc.ListScheduleItemByDate(cycled, educationStartDate, d)
		if err != nil {
			return nil, fmt.Errorf("get item for date %s error: %w", d.Format(time.DateOnly), err)
		}

		if len(dateItems) > 0 {
			items = append(items, dateItems...)
		}
	}

	return &Schedule{
		ID:         id,
		EduGroupID: eduGroupID,
		Semester:   semester,
		Type:       ScheduleTypeCalendar,
		Calendar: &CalendarSchedule{
			Items: items,
		},
	}, nil
}

// CalendarScheduleFromCycledForSession
func CalendarScheduleFromCycledForSession(eduGroupID uuid.UUID, semester int, cycled *CycledSchedule) (*Schedule, error) {
	id := uuid.New()

	if cycled == nil {
		return nil, errors.New("nil cycled schedule")
	}

	var items []ScheduleItem

	for _, dayItems := range cycled.Items {
		for _, item := range dayItems {
			if item.LessonType == ItemTypeExam ||
				item.LessonType == ItemTypeCredit ||
				item.LessonType == ItemTypeGradedCredit {

				if item.Date != nil {
					items = append(items, item)
				}
			}
		}
	}

	return &Schedule{
		ID:         id,
		EduGroupID: eduGroupID,
		Semester:   semester,
		Type:       ScheduleTypeCalendar,
		Calendar: &CalendarSchedule{
			Items: items,
		},
	}, nil
}

// ListItem returns ScheduleItem array
func (s CalendarSchedule) ListItem() []ScheduleItem {
	return s.Items
}

// Validate
func (s *CalendarSchedule) Validate() error {
	return nil
}

// AddItem
func (s *CalendarSchedule) AddItem(
	discipline string,
	teacherID uuid.UUID,
	date time.Time,
	studentsCount int16,
	lessonNumber int8,
	subgroup int8,
	weeknum int,
	lessonType int8,
	cabinet Cabinet,
) error {
	var argErr error

	if lessonNumber < 0 {
		argErr = errors.Join(argErr, errors.New("invalid lesson number"))
	}

	if subgroup < 0 {
		argErr = errors.Join(argErr, errors.New("invalid subgroup"))
	}

	if date.IsZero() {
		argErr = errors.Join(argErr, errors.New("invalid date value"))
	}

	if weeknum < 1 {
		argErr = errors.Join(argErr, errors.New("invalid weeknum value"))
	}

	y, m, d := date.Date()
	date = time.Date(y, m, d, 0, 0, 0, 0, date.Location())

	weekday := date.Weekday()
	if weekday == time.Sunday {
		argErr = errors.Join(argErr, errors.New("schedule item can not be added for sunday"))
	}

	lt, err := NewItemLessonType(lessonType)
	if err != nil {
		argErr = errors.Join(argErr, err)
	}

	if argErr != nil {
		return errors.Join(ErrInvalidData, argErr)
	}

	item := ScheduleItem{
		Discipline:    discipline,
		TeacherID:     teacherID,
		Date:          &date,
		StudentsCount: studentsCount,
		Weekday:       weekday,
		LessonNumber:  lessonNumber,
		Subgroup:      subgroup,
		Weeknum:       &weeknum,
		LessonType:    lt,
		Cabinet:       cabinet,
	}

	if vErr := s.validateItem(&item); vErr != nil {
		return vErr
	}

	s.Items = append(s.Items, item)

	return nil
}

// RemoveItem
func (s *CalendarSchedule) RemoveItem(date time.Time, lessonNumber, subgroup int8) error {
	var argErr error

	if lessonNumber < 0 {
		argErr = errors.Join(argErr, errors.New("invalid lesson number"))
	}

	if subgroup < 0 {
		argErr = errors.Join(argErr, errors.New("invalid subgroup"))
	}

	if argErr != nil {
		return argErr
	}

	idx := slices.IndexFunc(s.Items, func(item ScheduleItem) bool {
		return item.Date.Equal(date) && item.LessonNumber == lessonNumber && item.Subgroup == subgroup
	})

	if idx < 0 {
		return errors.New("item not found")
	}

	s.Items = append(s.Items[:idx], s.Items[idx+1:]...)

	return nil
}

func (s *CalendarSchedule) validateItem(item *ScheduleItem) error {
	if item.Weeknum == nil {
		return fmt.Errorf("weeknum can not be empty in calendar schedule")
	}

	if item.Date == nil {
		return fmt.Errorf("date can not be empty in calendar schedule")
	}

	for _, current := range s.Items {
		if current.Date.Equal(*item.Date) && current.LessonNumber == item.LessonNumber && current.Subgroup == item.Subgroup {
			return fmt.Errorf("%w: duplicate lesson for this subgroup on date %s", ErrItemConflict, item.Date.Format(time.DateOnly))
		}
	}

	return nil
}
