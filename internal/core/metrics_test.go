package core

import (
	"math"
	"testing"
	"time"
)

// makeEntries — вспомогательная функция для тестов: создаёт активные Entry
// по списку дат в формате "2006-01-02".
func makeEntries(t *testing.T, habitUUID string, dates ...string) []Entry {
	t.Helper()

	var entries []Entry
	for _, dateStr := range dates {
		day, err := time.Parse(entryDateLayout, dateStr)
		if err != nil {
			t.Fatalf("некорректная дата в тесте %q: %v", dateStr, err)
		}
		entries, err = AddEntry(entries, habitUUID, day)
		if err != nil {
			t.Fatalf("не удалось добавить тестовую отметку %q: %v", dateStr, err)
		}
	}
	return entries
}

func mustDate(t *testing.T, dateStr string) time.Time {
	t.Helper()

	day, err := time.Parse(entryDateLayout, dateStr)
	if err != nil {
		t.Fatalf("некорректная дата в тесте %q: %v", dateStr, err)
	}
	return day
}

func TestCurrentStreak(t *testing.T) {
	const habitID = "habit-1"
	const otherHabitID = "habit-other"

	archiveDec6 := time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		habit     Habit
		entries   func(t *testing.T) []Entry
		today     time.Time
		want      int
		wantError bool
	}{
		{
			name: "DAILY: 5 дней подряд включая сегодня -> 5",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05")
			},
			today: mustDate(t, "2026-12-05"),
			want:  5,
		},
		{
			name: "DAILY: сегодня обязательный день, но ещё не отмечен — серия со вчера сохраняется (4)",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04")
			},
			today: mustDate(t, "2026-12-05"),
			want:  4,
		},
		{
			name: "DAILY: вчера был пропуск и сегодня не отмечено -> 0",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03")
			},
			today: mustDate(t, "2026-12-05"),
			want:  0,
		},
		{
			name: "DAILY: вчера был пропуск, но сегодня отмечено -> новая серия 1",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-05")
			},
			today: mustDate(t, "2026-12-05"),
			want:  1,
		},
		{
			name: "DAILY: пустой список отметок -> 0",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry { return nil },
			today:   mustDate(t, "2026-12-05"),
			want:    0,
		},
		{
			name: "today раньше StartDate -> 0",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-10"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-05")
			},
			today: mustDate(t, "2026-12-05"),
			want:  0,
		},
		{
			name: "DAILY INTERVAL=2: необязательные дни между отметками не рвут серию",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY;INTERVAL=2",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-03", "2026-12-05")
			},
			// 6 дек — выходной, 7 дек — обязательный, но ещё не прошёл.
			today: mustDate(t, "2026-12-07"),
			want:  3,
		},
		{
			name: "DAILY INTERVAL=2: пропуск обязательного 7 дек сбрасывает серию 8 дек",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY;INTERVAL=2",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-03", "2026-12-05")
			},
			today: mustDate(t, "2026-12-08"),
			want:  0,
		},
		{
			// 2026-11-30 — Пн, 2026-12-02 — Ср, 2026-12-04 — Пт, 2026-12-06 — Вс.
			name: "WEEKLY BYDAY=MO,WE,FR: выходные не рвут серию, лишняя отметка во Вт не раздувает серию",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=WEEKLY;BYDAY=MO,WE,FR",
				StartDate: mustDate(t, "2026-11-30"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-11-30", "2026-12-01", "2026-12-02", "2026-12-04")
			},
			today: mustDate(t, "2026-12-06"),
			want:  3,
		},
		{
			name: "WEEKLY BYDAY=MO,WE,FR: в следующий Пн до отметки серия держится (3)",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=WEEKLY;BYDAY=MO,WE,FR",
				StartDate: mustDate(t, "2026-11-30"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-11-30", "2026-12-02", "2026-12-04")
			},
			today: mustDate(t, "2026-12-07"), // Пн
			want:  3,
		},
		{
			name: "WEEKLY BYDAY=MO,WE,FR: во Вт после пропущенного Пн серия сбрасывается (0)",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=WEEKLY;BYDAY=MO,WE,FR",
				StartDate: mustDate(t, "2026-11-30"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-11-30", "2026-12-02", "2026-12-04")
			},
			today: mustDate(t, "2026-12-08"), // Вт
			want:  0,
		},
		{
			name: "DAILY с UNTIL: после окончания срока все обязательные дни выполнены -> 5",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY;UNTIL=20261205",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05")
			},
			today: mustDate(t, "2026-12-10"),
			want:  5,
		},
		{
			name: "DAILY с UNTIL: последний день перед UNTIL пропущен -> 0",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY;UNTIL=20261205",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04")
			},
			today: mustDate(t, "2026-12-06"),
			want:  0,
		},
		{
			name: "DAILY с COUNT=3: выполнены все 3 дня, проверяем позже -> 3",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY;COUNT=3",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03")
			},
			today: mustDate(t, "2026-12-10"),
			want:  3,
		},
		{
			name: "MONTHLY: 3 месяца подряд -> 3",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=MONTHLY",
				StartDate: mustDate(t, "2026-10-15"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-10-15", "2026-11-15", "2026-12-15")
			},
			today: mustDate(t, "2026-12-20"),
			want:  3,
		},
		{
			name: "удалённая отметка (soft delete) разрывает серию",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				entries := makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03")
				entries, err := DeleteEntry(entries, habitID, mustDate(t, "2026-12-02"))
				if err != nil {
					t.Fatalf("не ожидали ошибку DeleteEntry: %v", err)
				}
				return entries
			},
			today: mustDate(t, "2026-12-03"),
			want:  1,
		},
		{
			name: "отметки другой привычки игнорируются",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				entries := makeEntries(t, habitID, "2026-12-03")
				other := makeEntries(t, otherHabitID, "2026-12-01", "2026-12-02")
				return append(entries, other...)
			},
			today: mustDate(t, "2026-12-03"),
			want:  1,
		},
		{
			name: "архивная привычка имеет текущую серию 0",
			habit: Habit{
				UUID:       habitID,
				RRule:      "FREQ=DAILY",
				StartDate:  mustDate(t, "2026-12-01"),
				ArchivedAt: &archiveDec6,
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05")
			},
			today: mustDate(t, "2026-12-06"),
			want:  0,
		},
		{
			name: "привычка с пустым UUID возвращает 0",
			habit: Habit{
				UUID:      "",
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return []Entry{{HabitUUID: "", Date: "2026-12-01"}}
			},
			today: mustDate(t, "2026-12-01"),
			want:  0,
		},
		{
			name: "ошибка: нулевая дата today",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries:   func(t *testing.T) []Entry { return nil },
			today:     time.Time{},
			wantError: true,
		},
		{
			name: "ошибка: нулевая StartDate",
			habit: Habit{
				UUID:  habitID,
				RRule: "FREQ=DAILY",
			},
			entries:   func(t *testing.T) []Entry { return nil },
			today:     mustDate(t, "2026-12-05"),
			wantError: true,
		},
		{
			name: "ошибка: невалидный RRule",
			habit: Habit{
				UUID:      habitID,
				RRule:     "BAD_RULE",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries:   func(t *testing.T) []Entry { return nil },
			today:     mustDate(t, "2026-12-05"),
			wantError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CurrentStreak(tc.habit, tc.entries(t), tc.today)
			if (err != nil) != tc.wantError {
				t.Fatalf("CurrentStreak() ошибка = %v, ожидали ошибку: %v", err, tc.wantError)
			}
			if got != tc.want {
				t.Errorf("CurrentStreak() = %d, ожидали %d", got, tc.want)
			}
		})
	}
}

func TestBestStreak(t *testing.T) {
	const habitID = "habit-1"
	const otherHabitID = "habit-other"

	archiveDec6 := time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		habit     Habit
		entries   func(t *testing.T) []Entry
		today     time.Time
		want      int
		wantError bool
	}{
		{
			name: "DAILY: прошлая серия (4) длиннее текущей (2) -> 4",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID,
					"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04",
					// 5 дек пропущено
					"2026-12-06", "2026-12-07",
				)
			},
			today: mustDate(t, "2026-12-07"),
			want:  4,
		},
		{
			name: "DAILY: текущая серия является лучшей (5)",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID,
					"2026-12-01", "2026-12-02",
					// 3 дек пропущено
					"2026-12-04", "2026-12-05", "2026-12-06", "2026-12-07", "2026-12-08",
				)
			},
			today: mustDate(t, "2026-12-08"),
			want:  5,
		},
		{
			name: "отметки до StartDate и после today не учитываются",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-03"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID,
					"2026-12-01", "2026-12-02", // раньше StartDate
					"2026-12-03", "2026-12-04", // валидные
					"2026-12-05", "2026-12-06", // позже today
				)
			},
			today: mustDate(t, "2026-12-04"),
			want:  2,
		},
		{
			name: "пустые отметки -> 0",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry { return nil },
			today:   mustDate(t, "2026-12-10"),
			want:    0,
		},
		{
			name: "today раньше StartDate -> 0",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-10"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-05")
			},
			today: mustDate(t, "2026-12-05"),
			want:  0,
		},
		{
			name: "WEEKLY BYDAY=MO,WE,FR: серия через две недели (4) и затем разрыв",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=WEEKLY;BYDAY=MO,WE,FR",
				StartDate: mustDate(t, "2026-11-30"), // Пн
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID,
					"2026-11-30", "2026-12-02", "2026-12-04", "2026-12-07", // 4 подряд
					// 2026-12-09 (Ср) пропущена
					"2026-12-11", "2026-12-14", // 2 подряд
				)
			},
			today: mustDate(t, "2026-12-15"),
			want:  4,
		},
		{
			name: "DAILY с UNTIL: учитываются только дни до UNTIL",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY;UNTIL=20261203",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05")
			},
			today: mustDate(t, "2026-12-10"),
			want:  3,
		},
		{
			name: "архивная привычка сохраняет лучшую историческую серию до архивации",
			habit: Habit{
				UUID:       habitID,
				RRule:      "FREQ=DAILY",
				StartDate:  mustDate(t, "2026-12-01"),
				ArchivedAt: &archiveDec6,
			},
			entries: func(t *testing.T) []Entry {
				// 5 дней до архивации + случайная запись после архивации (7 дек) не должна считаться
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05", "2026-12-07")
			},
			today: mustDate(t, "2026-12-17"),
			want:  5,
		},
		{
			name: "архивная привычка засчитывает выполнение в сам день архивации",
			habit: Habit{
				UUID:       habitID,
				RRule:      "FREQ=DAILY",
				StartDate:  mustDate(t, "2026-12-01"),
				ArchivedAt: &archiveDec6,
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05", "2026-12-06")
			},
			today: mustDate(t, "2026-12-17"),
			want:  6,
		},
		{
			name: "soft delete в середине серии делит её на две части (2 и 2 -> 2)",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				entries := makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05")
				entries, err := DeleteEntry(entries, habitID, mustDate(t, "2026-12-03"))
				if err != nil {
					t.Fatalf("не ожидали ошибку DeleteEntry: %v", err)
				}
				return entries
			},
			today: mustDate(t, "2026-12-05"),
			want:  2,
		},
		{
			name: "отметки другой привычки игнорируются",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, otherHabitID, "2026-12-01", "2026-12-02", "2026-12-03")
			},
			today: mustDate(t, "2026-12-03"),
			want:  0,
		},
		{
			name: "ошибка: нулевая дата today",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries:   func(t *testing.T) []Entry { return nil },
			today:     time.Time{},
			wantError: true,
		},
		{
			name: "ошибка: нулевая StartDate",
			habit: Habit{
				UUID:  habitID,
				RRule: "FREQ=DAILY",
			},
			entries:   func(t *testing.T) []Entry { return nil },
			today:     mustDate(t, "2026-12-05"),
			wantError: true,
		},
		{
			name: "ошибка: невалидный RRule",
			habit: Habit{
				UUID:      habitID,
				RRule:     "BAD_RULE",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries:   func(t *testing.T) []Entry { return nil },
			today:     mustDate(t, "2026-12-05"),
			wantError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BestStreak(tc.habit, tc.entries(t), tc.today)
			if (err != nil) != tc.wantError {
				t.Fatalf("BestStreak() ошибка = %v, ожидали ошибку: %v", err, tc.wantError)
			}
			if got != tc.want {
				t.Errorf("BestStreak() = %d, ожидали %d", got, tc.want)
			}
		})
	}
}

func TestCompletionRate(t *testing.T) {
	const habitID = "habit-1"
	const otherHabitID = "habit-other"

	archiveDec6 := time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)
	archiveDec1 := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		habit     Habit
		entries   func(t *testing.T) []Entry
		from      time.Time
		to        time.Time
		want      float64
		wantError bool
	}{
		{
			name: "DAILY: 7 из 7 за неделю -> 100%",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID,
					"2026-12-01", "2026-12-02", "2026-12-03",
					"2026-12-04", "2026-12-05", "2026-12-06", "2026-12-07",
				)
			},
			from: mustDate(t, "2026-12-01"),
			to:   mustDate(t, "2026-12-07"),
			want: 100.0,
		},
		{
			name: "DAILY: 3 из 6 -> 50%",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-03", "2026-12-06")
			},
			from: mustDate(t, "2026-12-01"),
			to:   mustDate(t, "2026-12-06"),
			want: 50.0,
		},
		{
			name: "DAILY: период начинается раньше StartDate — дни до старта не считаются пропусками",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-05"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-05", "2026-12-06", "2026-12-07")
			},
			from: mustDate(t, "2026-12-01"),
			to:   mustDate(t, "2026-12-07"),
			want: 100.0,
		},
		{
			name: "DAILY: период целиком раньше StartDate -> 0% без ошибки",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-10"),
			},
			entries: func(t *testing.T) []Entry { return nil },
			from:    mustDate(t, "2026-12-01"),
			to:      mustDate(t, "2026-12-07"),
			want:    0.0,
		},
		{
			name: "WEEKLY BYDAY=MO,WE,FR: 2 из 3 обязательных дней, плюс лишняя отметка во Вт -> 66.67%",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=WEEKLY;BYDAY=MO,WE,FR",
				StartDate: mustDate(t, "2026-11-30"), // Пн
			},
			entries: func(t *testing.T) []Entry {
				// Пн и Ср выполнены, Пт пропущена, Вт вне расписания
				return makeEntries(t, habitID, "2026-11-30", "2026-12-01", "2026-12-02")
			},
			from: mustDate(t, "2026-11-30"),
			to:   mustDate(t, "2026-12-06"),
			want: 2.0 / 3.0 * 100,
		},
		{
			name: "WEEKLY BYDAY=MO: в диапазоне Вт..Вс нет обязательных дней -> 0% (без NaN)",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=WEEKLY;BYDAY=MO",
				StartDate: mustDate(t, "2026-11-30"),
			},
			entries: func(t *testing.T) []Entry { return nil },
			from:    mustDate(t, "2026-12-01"),
			to:      mustDate(t, "2026-12-06"),
			want:    0.0,
		},
		{
			name: "DAILY с UNTIL: дни после UNTIL не считаются пропусками",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY;UNTIL=20261205",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05")
			},
			from: mustDate(t, "2026-12-01"),
			to:   mustDate(t, "2026-12-10"),
			want: 100.0,
		},
		{
			name: "удалённая отметка (soft delete) не засчитывается (2 из 4 -> 50%)",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				entries := makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03")
				entries, err := DeleteEntry(entries, habitID, mustDate(t, "2026-12-02"))
				if err != nil {
					t.Fatalf("не ожидали ошибку DeleteEntry: %v", err)
				}
				return entries
			},
			from: mustDate(t, "2026-12-01"),
			to:   mustDate(t, "2026-12-04"),
			want: 50.0,
		},
		{
			name: "архивная привычка: 5 из 5 до архивации, день архивации без отметки не считается пропуском -> 100%",
			habit: Habit{
				UUID:       habitID,
				RRule:      "FREQ=DAILY",
				StartDate:  mustDate(t, "2026-12-01"),
				ArchivedAt: &archiveDec6,
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05")
			},
			from: mustDate(t, "2026-12-01"),
			to:   mustDate(t, "2026-12-10"),
			want: 100.0,
		},
		{
			name: "архивная привычка: 4 из 5 до архивации -> 80%",
			habit: Habit{
				UUID:       habitID,
				RRule:      "FREQ=DAILY",
				StartDate:  mustDate(t, "2026-12-01"),
				ArchivedAt: &archiveDec6,
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04")
			},
			from: mustDate(t, "2026-12-01"),
			to:   mustDate(t, "2026-12-10"),
			want: 80.0,
		},
		{
			name: "архивная привычка: 6 из 6 включая день архивации -> 100%",
			habit: Habit{
				UUID:       habitID,
				RRule:      "FREQ=DAILY",
				StartDate:  mustDate(t, "2026-12-01"),
				ArchivedAt: &archiveDec6,
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05", "2026-12-06")
			},
			from: mustDate(t, "2026-12-01"),
			to:   mustDate(t, "2026-12-10"),
			want: 100.0,
		},
		{
			name: "архивная в день старта без отметки -> 0% (без NaN)",
			habit: Habit{
				UUID:       habitID,
				RRule:      "FREQ=DAILY",
				StartDate:  mustDate(t, "2026-12-01"),
				ArchivedAt: &archiveDec1,
			},
			entries: func(t *testing.T) []Entry { return nil },
			from:    mustDate(t, "2026-12-01"),
			to:      mustDate(t, "2026-12-01"),
			want:    0.0,
		},
		{
			name: "диапазон из одного дня (from == to): выполнен -> 100%",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, habitID, "2026-12-05")
			},
			from: mustDate(t, "2026-12-05"),
			to:   mustDate(t, "2026-12-05"),
			want: 100.0,
		},
		{
			name: "отметки другой привычки игнорируются",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries: func(t *testing.T) []Entry {
				return makeEntries(t, otherHabitID, "2026-12-01", "2026-12-02")
			},
			from: mustDate(t, "2026-12-01"),
			to:   mustDate(t, "2026-12-02"),
			want: 0.0,
		},
		{
			name: "ошибка: нулевая дата from",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries:   func(t *testing.T) []Entry { return nil },
			from:      time.Time{},
			to:        mustDate(t, "2026-12-05"),
			wantError: true,
		},
		{
			name: "ошибка: нулевая дата to",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries:   func(t *testing.T) []Entry { return nil },
			from:      mustDate(t, "2026-12-01"),
			to:        time.Time{},
			wantError: true,
		},
		{
			name: "ошибка: to раньше from",
			habit: Habit{
				UUID:      habitID,
				RRule:     "FREQ=DAILY",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries:   func(t *testing.T) []Entry { return nil },
			from:      mustDate(t, "2026-12-05"),
			to:        mustDate(t, "2026-12-01"),
			wantError: true,
		},
		{
			name: "ошибка: нулевая StartDate",
			habit: Habit{
				UUID:  habitID,
				RRule: "FREQ=DAILY",
			},
			entries:   func(t *testing.T) []Entry { return nil },
			from:      mustDate(t, "2026-12-01"),
			to:        mustDate(t, "2026-12-05"),
			wantError: true,
		},
		{
			name: "ошибка: невалидный RRule",
			habit: Habit{
				UUID:      habitID,
				RRule:     "BAD_RULE",
				StartDate: mustDate(t, "2026-12-01"),
			},
			entries:   func(t *testing.T) []Entry { return nil },
			from:      mustDate(t, "2026-12-01"),
			to:        mustDate(t, "2026-12-05"),
			wantError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CompletionRate(tc.habit, tc.entries(t), tc.from, tc.to)
			if (err != nil) != tc.wantError {
				t.Fatalf("CompletionRate() ошибка = %v, ожидали ошибку: %v", err, tc.wantError)
			}
			if math.IsNaN(got) {
				t.Fatalf("CompletionRate() вернула NaN")
			}
			if math.Abs(got-tc.want) > 1e-6 {
				t.Errorf("CompletionRate() = %.6f, ожидали %.6f", got, tc.want)
			}
		})
	}
}
