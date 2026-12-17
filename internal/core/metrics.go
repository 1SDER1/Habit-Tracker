package core

import (
	"fmt"
	"strings"
	"time"
)

// CurrentStreak возвращает длину текущей непрерывной серии выполнений привычки
// по состоянию на день today с учётом расписания RRule.
// Дни, когда привычка не требуется по расписанию, не разрывают серию.
// Если сегодня (today) обязательный день, но ещё не отмечен, серия считается
// от предыдущего обязательного дня и не обнуляется до конца дня.
// Для архивной привычки текущая серия всегда равна 0.
func CurrentStreak(habit Habit, entries []Entry, today time.Time) (int, error) {
	if today.IsZero() {
		return 0, fmt.Errorf("today cannot be zero value")
	}
	if habit.StartDate.IsZero() {
		return 0, fmt.Errorf("habit StartDate cannot be zero value")
	}

	rule, err := parseRRule(habit.RRule)
	if err != nil {
		return 0, err
	}

	if habit.IsArchived() {
		return 0, nil
	}

	todayDay := dateOnly(today)
	startDay := dateOnly(habit.StartDate)
	if todayDay.Before(startDay) {
		return 0, nil
	}

	completed := completedDates(habit.UUID, entries)
	if len(completed) == 0 {
		return 0, nil
	}

	walkStart := todayDay
	if !rule.until.IsZero() {
		untilDay := dateOnly(rule.until)
		if untilDay.Before(walkStart) {
			walkStart = untilDay
		}
	}

	streak := 0
	for day := walkStart; !day.Before(startDay); day = day.AddDate(0, 0, -1) {
		if !isDueOnDay(startDay, day, rule) {
			continue
		}

		if completed[day.Format(entryDateLayout)] {
			streak++
			continue
		}

		// Сегодняшний день ещё не закончился: отсутствие отметки сегодня
		// не должно сбрасывать уже набранную серию.
		if day.Equal(todayDay) {
			continue
		}
		break
	}

	return streak, nil
}

// BestStreak возвращает длину самой длинной непрерывной серии выполнений привычки
// за всё время от StartDate до today (включительно).
// Для архивной привычки учитывается исторический период до дня архивации (ArchivedAt),
// чтобы история достижений сохранялась.
func BestStreak(habit Habit, entries []Entry, today time.Time) (int, error) {
	if today.IsZero() {
		return 0, fmt.Errorf("today cannot be zero value")
	}
	if habit.StartDate.IsZero() {
		return 0, fmt.Errorf("habit StartDate cannot be zero value")
	}

	rule, err := parseRRule(habit.RRule)
	if err != nil {
		return 0, err
	}

	startDay := dateOnly(habit.StartDate)
	endDay := dateOnly(today)
	if habit.ArchivedAt != nil {
		archiveDay := dateOnly(*habit.ArchivedAt)
		if archiveDay.Before(endDay) {
			endDay = archiveDay
		}
	}
	if !rule.until.IsZero() {
		untilDay := dateOnly(rule.until)
		if untilDay.Before(endDay) {
			endDay = untilDay
		}
	}
	if endDay.Before(startDay) {
		return 0, nil
	}

	completed := completedDates(habit.UUID, entries)
	if len(completed) == 0 {
		return 0, nil
	}

	current := 0
	best := 0
	for day := startDay; !day.After(endDay); day = day.AddDate(0, 0, 1) {
		if !isDueOnDay(startDay, day, rule) {
			continue
		}

		if completed[day.Format(entryDateLayout)] {
			current++
			if current > best {
				best = current
			}
		} else {
			current = 0
		}
	}

	return best, nil
}

// CompletionRate возвращает процент выполнения привычки (от 0 до 100)
// за период [from, to] включительно с учётом расписания RRule.
// Учитываются только обязательные по расписанию дни (и не позже дня архивации;
// день самой архивации засчитывается, только если был выполнен до архивации).
// Если в периоде нет обязательных дней, возвращает 0, nil.
func CompletionRate(habit Habit, entries []Entry, from, to time.Time) (float64, error) {
	if from.IsZero() || to.IsZero() {
		return 0, fmt.Errorf("date range cannot contain zero value")
	}
	if habit.StartDate.IsZero() {
		return 0, fmt.Errorf("habit StartDate cannot be zero value")
	}

	fromDay := dateOnly(from)
	toDay := dateOnly(to)
	if toDay.Before(fromDay) {
		return 0, fmt.Errorf("to date cannot be before from date")
	}

	rule, err := parseRRule(habit.RRule)
	if err != nil {
		return 0, err
	}

	startDay := dateOnly(habit.StartDate)
	rangeStart := fromDay
	if rangeStart.Before(startDay) {
		rangeStart = startDay
	}

	rangeEnd := toDay
	if !rule.until.IsZero() {
		untilDay := dateOnly(rule.until)
		if untilDay.Before(rangeEnd) {
			rangeEnd = untilDay
		}
	}

	var archiveDay time.Time
	hasArchive := habit.ArchivedAt != nil
	if hasArchive {
		archiveDay = dateOnly(*habit.ArchivedAt)
		if archiveDay.Before(rangeEnd) {
			rangeEnd = archiveDay
		}
	}

	if rangeEnd.Before(rangeStart) {
		return 0, nil
	}

	completed := completedDates(habit.UUID, entries)
	totalDue := 0
	doneCount := 0

	for day := rangeStart; !day.After(rangeEnd); day = day.AddDate(0, 0, 1) {
		if !isDueOnDay(startDay, day, rule) {
			continue
		}

		isDone := completed[day.Format(entryDateLayout)]
		// Если привычку отправили в архив в этот день, не выполнив её,
		// не считаем день архивации пропуском.
		if hasArchive && day.Equal(archiveDay) && !isDone {
			continue
		}

		totalDue++
		if isDone {
			doneCount++
		}
	}

	if totalDue == 0 {
		return 0, nil
	}

	return float64(doneCount) / float64(totalDue) * 100, nil
}

func completedDates(habitUUID string, entries []Entry) map[string]bool {
	dates := make(map[string]bool)
	if strings.TrimSpace(habitUUID) == "" {
		return dates
	}

	for _, entry := range entries {
		if entry.HabitUUID == habitUUID && !entry.IsDeleted() {
			dates[entry.Date] = true
		}
	}
	return dates
}
