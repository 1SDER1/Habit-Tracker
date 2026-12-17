package core

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Habit struct {
	UUID       string
	Title      string
	RRule      string
	StartDate  time.Time
	ArchivedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewHabit(title string, rrule string) (*Habit, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("title cannot be empty")
	}
	if _, err := parseRRule(rrule); err != nil {
		return nil, err
	}
	now := time.Now().UTC()

	habit := Habit{
		UUID:       uuid.NewString(),
		Title:      title,
		RRule:      rrule,
		ArchivedAt: nil,
		StartDate:  now,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	return &habit, nil
}

// IsArchived сообщает, находится ли привычка в архиве.
func (h Habit) IsArchived() bool {
	return h.ArchivedAt != nil
}

// Archive переводит привычку в архив, фиксируя время архивации и обновляя UpdatedAt.
// Повторный вызов на уже архивной привычке ничего не меняет.
func (h *Habit) Archive() {
	if h.IsArchived() {
		return
	}
	now := time.Now().UTC()
	h.ArchivedAt = &now
	h.UpdatedAt = now
}

// Unarchive возвращает привычку из архива и обновляет UpdatedAt.
// Повторный вызов на активной привычке ничего не меняет.
func (h *Habit) Unarchive() {
	if !h.IsArchived() {
		return
	}
	h.ArchivedAt = nil
	h.UpdatedAt = time.Now().UTC()
}

type recurrenceRule struct {
	Freq     string    // DAILY, WEEKLY, MONTHLY или YEARLY
	Interval int       // по умолчанию 1, при WEEKLY и интервале 2 означает каждые 2 недели
	byDays   []string  // дни недели: "MO", "TU", "WE", "TH", "FR", "SA", "SU"
	until    time.Time // дата, до которой повторяется привычка
	count    int       // количество повторений
}

var iCalendarWeekdays = map[string]time.Weekday{
	"MO": time.Monday,
	"TU": time.Tuesday,
	"WE": time.Wednesday,
	"TH": time.Thursday,
	"FR": time.Friday,
	"SA": time.Saturday,
	"SU": time.Sunday,
}

var iCalendarDayNames = [7]string{"SU", "MO", "TU", "WE", "TH", "FR", "SA"}

func parseRRule(rrule string) (*recurrenceRule, error) {
	// Пример: FREQ=WEEKLY;INTERVAL=1;UNTIL=20301231T235959Z;COUNT=10;BYDAY=MO,WE;
	rule := &recurrenceRule{Interval: 1} // по умолчанию интервал равен 1
	parts := strings.Split(rrule, ";")
	for _, part := range parts {
		if part == "" {
			continue
		}

		keyValue := strings.SplitN(part, "=", 2)
		if len(keyValue) != 2 {
			return nil, fmt.Errorf("invalid rrule part: %s", part)
		}

		key, value := keyValue[0], keyValue[1]

		switch key {
		case "FREQ":
			switch value {
			case "DAILY", "WEEKLY", "MONTHLY", "YEARLY":
				rule.Freq = value
			default:
				return nil, fmt.Errorf("unsupported frequency: %s", value)
			}

		case "INTERVAL":
			interval, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("invalid INTERVAL value: %s", value)
			}
			if interval <= 0 {
				return nil, fmt.Errorf("INTERVAL value cannot be zero or less than zero: %s", value)
			}
			rule.Interval = interval

		case "BYDAY":
			if value == "" {
				return nil, fmt.Errorf("BYDAY value cannot be empty")
			}
			days := strings.Split(value, ",")
			seen := make(map[string]bool, len(days))
			uniqueDays := make([]string, 0, len(days))
			for _, d := range days {
				if _, ok := iCalendarWeekdays[d]; !ok {
					return nil, fmt.Errorf("invalid BYDAY value: %s", value)
				}
				if !seen[d] {
					seen[d] = true
					uniqueDays = append(uniqueDays, d)
				}
			}
			rule.byDays = uniqueDays

		case "UNTIL":
			until, err := parseRRuleUntil(value)
			if err != nil {
				return nil, fmt.Errorf("invalid UNTIL value: %s", value)
			}
			rule.until = until

		case "COUNT":
			count, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("invalid COUNT value: %s", value)
			}
			if count <= 0 {
				return nil, fmt.Errorf("COUNT value must be greater than zero: %s", value)
			}
			rule.count = count

		default:
			return nil, fmt.Errorf("unknown rrule key: %s", key)
		}
	}

	if rule.Freq == "" {
		return nil, fmt.Errorf("missing required FREQ in rrule")
	}
	if rule.Freq != "WEEKLY" && len(rule.byDays) > 0 {
		return nil, fmt.Errorf("BYDAY is only supported with FREQ=WEEKLY")
	}

	return rule, nil
}

func parseRRuleUntil(value string) (time.Time, error) {
	if t, err := time.Parse("20060102T150405Z", value); err == nil {
		return t, nil
	}
	return time.Parse("20060102", value)
}

func (h Habit) IsDue(targetDate time.Time) (bool, error) {
	// Базовые проверки
	if h.IsArchived() {
		return false, nil
	}

	targetDay := dateOnly(targetDate)
	startDay := dateOnly(h.StartDate)
	if targetDay.Before(startDay) {
		return false, nil
	}

	// Проверка по правилам RRULE
	rule, err := parseRRule(h.RRule)
	if err != nil {
		return false, err
	}

	return isDueOnDay(startDay, targetDay, rule), nil
}

// isDueOnDay проверяет, попадает ли targetDay (00:00 UTC) в расписание rule,
// начиная с startDay (00:00 UTC), без повторного разбора строки RRule и без учёта архивации.
func isDueOnDay(startDay, targetDay time.Time, rule *recurrenceRule) bool {
	if targetDay.Before(startDay) {
		return false
	}

	if !rule.until.IsZero() && targetDay.After(dateOnly(rule.until)) {
		return false
	}

	switch rule.Freq {
	case "DAILY":
		days := daysBetween(startDay, targetDay)
		if days%rule.Interval != 0 {
			return false
		}
		if rule.count > 0 && days/rule.Interval+1 > rule.count {
			return false
		}
		return true

	case "WEEKLY":
		// По стандарту RFC 5545 (неделя начинается в понедельник, WKST=MO),
		// при INTERVAL > 1 проверяем кратность разницы именно по календарным неделям.
		weeks := daysBetween(startOfWeek(startDay), startOfWeek(targetDay)) / 7
		if weeks%rule.Interval != 0 {
			return false
		}
		if !rule.matchesWeekday(targetDay.Weekday(), startDay.Weekday()) {
			return false
		}
		if rule.count > 0 && countWeeklyOccurrences(startDay, targetDay, weeks, rule) > rule.count {
			return false
		}
		return true

	case "MONTHLY":
		months := (targetDay.Year()-startDay.Year())*12 + int(targetDay.Month()-startDay.Month())
		if months%rule.Interval != 0 {
			return false
		}
		if targetDay.Day() != startDay.Day() {
			return false
		}
		if rule.count > 0 && countMonthlyOccurrences(startDay, months, rule.Interval, rule.count) > rule.count {
			return false
		}
		return true

	case "YEARLY":
		years := targetDay.Year() - startDay.Year()
		if years%rule.Interval != 0 {
			return false
		}
		if targetDay.Month() != startDay.Month() || targetDay.Day() != startDay.Day() {
			return false
		}
		if rule.count > 0 && countYearlyOccurrences(startDay, years, rule.Interval, rule.count) > rule.count {
			return false
		}
		return true

	default:
		return false
	}
}

func countMonthlyOccurrences(startDay time.Time, months, interval, limit int) int {
	if startDay.Day() <= 28 || months/interval+1 <= limit {
		return months/interval + 1
	}
	count := 0
	for m := 0; m <= months; m += interval {
		totalMonths := int(startDay.Month()-1) + m
		year := startDay.Year() + totalMonths/12
		month := time.Month(totalMonths%12 + 1)
		if startDay.Day() <= daysInMonth(year, month) {
			count++
			if count > limit {
				return count
			}
		}
	}
	return count
}

func countYearlyOccurrences(startDay time.Time, years, interval, limit int) int {
	isLeapStart := startDay.Month() == time.February && startDay.Day() == 29
	if !isLeapStart || years/interval+1 <= limit {
		return years/interval + 1
	}
	count := 0
	for y := 0; y <= years; y += interval {
		if daysInMonth(startDay.Year()+y, time.February) == 29 {
			count++
			if count > limit {
				return count
			}
		}
	}
	return count
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func (r *recurrenceRule) matchesWeekday(target, start time.Weekday) bool {
	// Если BYDAY не указан, повторение идёт в тот же день недели, что и StartDate.
	if len(r.byDays) == 0 {
		return target == start
	}
	return r.contains(weekdayToICalendar(target))
}

func countWeeklyOccurrences(startDay, targetDay time.Time, weeks int, rule *recurrenceRule) int {
	var active [7]bool
	if len(rule.byDays) == 0 {
		active[weekdayMondayOffset(startDay.Weekday())] = true
	} else {
		for _, d := range rule.byDays {
			if wd, ok := iCalendarWeekdays[d]; ok {
				active[weekdayMondayOffset(wd)] = true
			}
		}
	}

	countRange := func(from, to int) int {
		total := 0
		for i := from; i <= to; i++ {
			if active[i] {
				total++
			}
		}
		return total
	}

	startOffset := weekdayMondayOffset(startDay.Weekday())
	targetOffset := weekdayMondayOffset(targetDay.Weekday())

	if weeks == 0 {
		return countRange(startOffset, targetOffset)
	}

	perWeek := countRange(0, 6)
	fullActiveWeeksBetween := weeks/rule.Interval - 1
	return countRange(startOffset, 6) + fullActiveWeeksBetween*perWeek + countRange(0, targetOffset)
}

func (r *recurrenceRule) contains(day string) bool {
	for _, d := range r.byDays {
		if d == day {
			return true
		}
	}
	return false
}

func weekdayToICalendar(weekday time.Weekday) string {
	if weekday < time.Sunday || weekday > time.Saturday {
		return ""
	}
	return iCalendarDayNames[weekday]
}

func weekdayMondayOffset(weekday time.Weekday) int {
	// В Go time.Weekday: Sunday = 0, Monday = 1, ..., Saturday = 6.
	// Сдвиг относительно понедельника: Пн -> 0, Вт -> 1, ..., Вс -> 6.
	return (int(weekday) + 6) % 7
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// daysBetween возвращает количество полных календарных дней между двумя датами.
func daysBetween(from, to time.Time) int {
	return int(dateOnly(to).Sub(dateOnly(from)) / (24 * time.Hour))
}

// startOfWeek возвращает дату понедельника (00:00 UTC) для недели, к которой относится t.
func startOfWeek(t time.Time) time.Time {
	return dateOnly(t).AddDate(0, 0, -weekdayMondayOffset(t.Weekday()))
}

func HabitDate(t time.Time, dayStartHour int) time.Time {
	// Входит ли в привычку день, если привычка начинается в 6 утра, а сейчас 5 утра
	// , то привычка считается за вчерашний день
	if t.Hour() < dayStartHour {
		t = t.AddDate(0, 0, -1)
	}
	return dateOnly(t)
}
