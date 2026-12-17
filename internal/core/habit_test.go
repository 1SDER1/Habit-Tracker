package core

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestIsDue_DailyInterval1(t *testing.T) {
	habit, err := NewHabit("Читать книгу", "FREQ=DAILY;INTERVAL=1")
	if err != nil {
		t.Fatalf("не ожидали ошибку при создании привычки: %v", err)
	}
	now := habit.StartDate
	due, err := habit.IsDue(now)
	if err != nil {
		t.Fatalf("не ожидали ошибку в IsDue: %v", err)
	}

	if !due {
		t.Errorf("ожидали true для сегодняшнего дня, получили false")
	}
}

func TestIsDue_DailyInterval2(t *testing.T) {
	habit, err := NewHabit("Бег", "FREQ=DAILY;INTERVAL=2")
	if err != nil {
		t.Fatalf("не ожидали ошибку при создании привычки: %v", err)
	}

	today := habit.StartDate
	tomorrow := today.AddDate(0, 0, 1)
	dayAfterTomorrow := today.AddDate(0, 0, 2)

	// Сегодня -> true
	dueToday, err := habit.IsDue(today)
	if err != nil {
		t.Fatalf("ошибка при проверке сегодняшнего дня: %v", err)
	}
	if !dueToday {
		t.Errorf("на сегодня ожидали true, получили false")
	}

	// Завтра -> false
	dueTomorrow, err := habit.IsDue(tomorrow)
	if err != nil {
		t.Fatalf("ошибка при проверке завтрашнего дня: %v", err)
	}
	if dueTomorrow {
		t.Errorf("на завтра ожидали false, получили true")
	}

	// Послезавтра -> true
	dueDayAfter, err := habit.IsDue(dayAfterTomorrow)
	if err != nil {
		t.Fatalf("ошибка при проверке послезавтра: %v", err)
	}
	if !dueDayAfter {
		t.Errorf("на послезавтра ожидали true, получили false")
	}
}

func TestHabitDate(t *testing.T) {
	newDayBegins := 4

	expectedTime := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	timeNormalized := HabitDate(time.Date(2026, 11, 26, 3, 0, 0, 0, time.UTC), newDayBegins)
	if !timeNormalized.Equal(expectedTime) {
		t.Errorf("ожидали %v, получили %v", expectedTime, timeNormalized)
	}

	expectedTime = time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	timeNormalized = HabitDate(time.Date(2026, 11, 26, 4, 0, 0, 0, time.UTC), newDayBegins)
	if !timeNormalized.Equal(expectedTime) {
		t.Errorf("ожидали %v, получили %v", expectedTime, timeNormalized)
	}

	expectedTime = time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	timeNormalized = HabitDate(time.Date(2026, 11, 26, 5, 0, 0, 0, time.UTC), newDayBegins)
	if !timeNormalized.Equal(expectedTime) {
		t.Errorf("ожидали %v, получили %v", expectedTime, timeNormalized)
	}

}

func TestIsDue_Weekly(t *testing.T) {
	habit := Habit{
		Title:     "Weekly Habit, MO,WE,FR",
		RRule:     "FREQ=WEEKLY;BYDAY=MO,WE,FR",
		StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	expectedDays := map[time.Weekday]bool{
		time.Monday:    true,
		time.Tuesday:   false,
		time.Wednesday: true,
		time.Thursday:  false,
		time.Friday:    true,
		time.Saturday:  false,
		time.Sunday:    false,
	}

	for i := 0; i < 7; i++ {
		targetDate := habit.StartDate.AddDate(0, 0, i)
		day := targetDate.Weekday()
		expected := expectedDays[day]

		due, err := habit.IsDue(targetDate)

		if err != nil {
			t.Fatalf("ошибка при проверке дня %v: %v", day, err)
		}
		if due != expected {
			t.Errorf("на день %v ожидали %v, получили %v", day, expected, due)
		}

	}
}

// TestNewHabit проверяет конструктор NewHabit:
// корректное заполнение полей при валидном правиле и возврат ошибки при невалидном.
func TestNewHabit(t *testing.T) {
	// t.Run позволяет разбить один тест на логические подтесты.
	// В отчёте go test -v каждый подтест будет виден отдельной строкой,
	// и при падении одного сразу понятно, какой именно сценарий сломался.
	t.Run("валидная привычка создаётся без ошибок", func(t *testing.T) {
		title := "Зарядка"
		rrule := "FREQ=DAILY;INTERVAL=1"

		habit, err := NewHabit(title, rrule)
		// Если создание вернуло ошибку, проверять поля habit бессмысленно (там nil),
		// поэтому сразу останавливаем этот подтест через t.Fatalf.
		if err != nil {
			t.Fatalf("не ожидали ошибку при создании привычки, получили: %v", err)
		}
		if habit == nil {
			t.Fatalf("ожидали непустой указатель на Habit, получили nil")
		}

		// Дальше идут независимые проверки полей — используем t.Errorf,
		// чтобы увидеть сразу все несовпадения, если сломалось несколько полей.
		if habit.Title != title {
			t.Errorf("Title: ожидали %q, получили %q", title, habit.Title)
		}
		if habit.RRule != rrule {
			t.Errorf("RRule: ожидали %q, получили %q", rrule, habit.RRule)
		}
		if habit.ArchivedAt != nil || habit.IsArchived() {
			t.Errorf("новая привычка не должна быть архивной (ArchivedAt == nil)")
		}
		if habit.UUID == "" {
			t.Errorf("UUID должен быть сгенерирован и не быть пустым")
		}
		if _, err := uuid.Parse(habit.UUID); err != nil {
			t.Errorf("UUID %q должен быть валидным UUID: %v", habit.UUID, err)
		}
		secondHabit, err := NewHabit(title, rrule)
		if err != nil {
			t.Fatalf("не ожидали ошибку при создании второй привычки: %v", err)
		}
		if habit.UUID == secondHabit.UUID {
			t.Errorf("две привычки не должны получать одинаковый UUID: %q", habit.UUID)
		}
		if habit.StartDate.IsZero() {
			t.Errorf("StartDate должна быть заполнена (не нулевое время)")
		}
		if habit.StartDate.Location() != time.UTC || habit.CreatedAt.Location() != time.UTC || habit.UpdatedAt.Location() != time.UTC {
			t.Errorf("метки времени привычки должны храниться в UTC")
		}
	})

	t.Run("пробелы по краям Title обрезаются", func(t *testing.T) {
		habit, err := NewHabit("  Зарядка  ", "FREQ=DAILY")
		if err != nil {
			t.Fatalf("не ожидали ошибку: %v", err)
		}
		if habit.Title != "Зарядка" {
			t.Errorf("Title: ожидали %q, получили %q", "Зарядка", habit.Title)
		}
	})

	t.Run("пустой или пробельный Title возвращает ошибку", func(t *testing.T) {
		for _, title := range []string{"", "   ", "\t\n"} {
			habit, err := NewHabit(title, "FREQ=DAILY")
			if err == nil {
				t.Errorf("для Title=%q ожидали ошибку, но получили nil", title)
			}
			if habit != nil {
				t.Errorf("для Title=%q при ошибке ожидали nil вместо %+v", title, habit)
			}
		}
	})

	t.Run("невалидный RRule возвращает ошибку", func(t *testing.T) {
		// Передаём заведомо сломанное правило (неизвестный ключ и без знака '=').
		habit, err := NewHabit("Сломанная", "BROKEN_RRULE")

		// Здесь мы, наоборот, ОЖИДАЕМ ошибку: если err == nil, это баг.
		if err == nil {
			t.Fatalf("ожидали ошибку для невалидного RRule, но получили nil")
		}
		if habit != nil {
			t.Errorf("при ошибке конструктор должен возвращать nil вместо %+v", habit)
		}
	})

	t.Run("нулевой или отрицательный INTERVAL не позволяет создать привычку", func(t *testing.T) {
		// Проверяем, что новая проверка interval <= 0 в parseRRule защищает и NewHabit:
		// при INTERVAL=0 (или < 0) привычка не должна создаваться, иначе в IsDue возникнет
		// деление на ноль (% rule.Interval).
		for _, rrule := range []string{"FREQ=DAILY;INTERVAL=0", "FREQ=DAILY;INTERVAL=-1"} {
			habit, err := NewHabit("Некорректный интервал", rrule)
			if err == nil {
				t.Errorf("для %q ожидали ошибку, но получили nil", rrule)
			}
			if habit != nil {
				t.Errorf("для %q при ошибке ожидали nil вместо %+v", rrule, habit)
			}
		}
	})
}

func TestHabitArchive(t *testing.T) {
	past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("Archive переводит привычку в архив, задаёт ArchivedAt и обновляет UpdatedAt", func(t *testing.T) {
		habit, err := NewHabit("Чтение", "FREQ=DAILY")
		if err != nil {
			t.Fatalf("не ожидали ошибку создания привычки: %v", err)
		}
		habit.UpdatedAt = past

		before := time.Now().UTC()
		habit.Archive()
		after := time.Now().UTC()

		if habit.ArchivedAt == nil || !habit.IsArchived() {
			t.Fatalf("ожидали ненулевой ArchivedAt и IsArchived() == true после Archive()")
		}
		if habit.ArchivedAt.Location() != time.UTC || habit.UpdatedAt.Location() != time.UTC {
			t.Errorf("ArchivedAt и UpdatedAt должны храниться в UTC, получили %v и %v", habit.ArchivedAt.Location(), habit.UpdatedAt.Location())
		}
		if habit.ArchivedAt.Before(before) || habit.ArchivedAt.After(after) {
			t.Errorf("ArchivedAt (%v) должен быть в пределах [%v, %v]", *habit.ArchivedAt, before, after)
		}
		if !habit.UpdatedAt.Equal(*habit.ArchivedAt) {
			t.Errorf("при архивации UpdatedAt (%v) должен совпадать с ArchivedAt (%v)", habit.UpdatedAt, *habit.ArchivedAt)
		}

		due, err := habit.IsDue(habit.StartDate)
		if err != nil {
			t.Fatalf("не ожидали ошибку IsDue: %v", err)
		}
		if due {
			t.Errorf("архивная привычка не должна быть активна в IsDue")
		}
	})

	t.Run("повторный Archive идемпотентен и не меняет ArchivedAt и UpdatedAt", func(t *testing.T) {
		habit, err := NewHabit("Чтение", "FREQ=DAILY")
		if err != nil {
			t.Fatalf("не ожидали ошибку создания привычки: %v", err)
		}
		habit.Archive()
		archivedAt := past
		habit.ArchivedAt = &archivedAt
		habit.UpdatedAt = past

		habit.Archive()

		if habit.ArchivedAt == nil || !habit.IsArchived() {
			t.Fatalf("ожидали IsArchived() == true")
		}
		if !habit.ArchivedAt.Equal(past) {
			t.Errorf("повторный Archive() не должен менять ArchivedAt: ожидали %v, получили %v", past, *habit.ArchivedAt)
		}
		if !habit.UpdatedAt.Equal(past) {
			t.Errorf("повторный Archive() не должен менять UpdatedAt: ожидали %v, получили %v", past, habit.UpdatedAt)
		}
	})

	t.Run("Unarchive возвращает привычку из архива, сбрасывает ArchivedAt в nil и обновляет UpdatedAt", func(t *testing.T) {
		habit, err := NewHabit("Чтение", "FREQ=DAILY")
		if err != nil {
			t.Fatalf("не ожидали ошибку создания привычки: %v", err)
		}
		habit.Archive()
		habit.UpdatedAt = past

		before := time.Now().UTC()
		habit.Unarchive()
		after := time.Now().UTC()

		if habit.ArchivedAt != nil || habit.IsArchived() {
			t.Fatalf("ожидали ArchivedAt == nil и IsArchived() == false после Unarchive()")
		}
		if habit.UpdatedAt.Location() != time.UTC {
			t.Errorf("UpdatedAt должен храниться в UTC, получили %v", habit.UpdatedAt.Location())
		}
		if habit.UpdatedAt.Before(before) || habit.UpdatedAt.After(after) {
			t.Errorf("UpdatedAt (%v) должен обновиться в пределах [%v, %v]", habit.UpdatedAt, before, after)
		}

		due, err := habit.IsDue(habit.StartDate)
		if err != nil {
			t.Fatalf("не ожидали ошибку IsDue: %v", err)
		}
		if !due {
			t.Errorf("разархивированная привычка снова должна быть активна в IsDue")
		}
	})

	t.Run("Unarchive на активной привычке идемпотентен и не меняет UpdatedAt", func(t *testing.T) {
		habit, err := NewHabit("Чтение", "FREQ=DAILY")
		if err != nil {
			t.Fatalf("не ожидали ошибку создания привычки: %v", err)
		}
		habit.UpdatedAt = past

		habit.Unarchive()

		if habit.ArchivedAt != nil || habit.IsArchived() {
			t.Errorf("ожидали ArchivedAt == nil и IsArchived() == false")
		}
		if !habit.UpdatedAt.Equal(past) {
			t.Errorf("Unarchive() на активной привычке не должен менять UpdatedAt: ожидали %v, получили %v", past, habit.UpdatedAt)
		}
	})
}

// TestIsDue_EdgeCases — табличный тест (table-driven test) для граничных случаев IsDue.
// Вместо копирования похожего кода в 5 отдельных функций мы описываем сценарии
// в виде слайса структур и прогоняем их в одном цикле через t.Run.
func TestIsDue_EdgeCases(t *testing.T) {
	// Фиксируем опорную дату старта: 25 ноября 2026 года, 18:00 UTC (среда).
	startDate := time.Date(2026, 11, 25, 18, 0, 0, 0, time.UTC)

	// Каждый элемент слайса — отдельный тестовый сценарий (входные данные + ожидания).
	tests := []struct {
		name       string    // название подтеста (будет отображаться в выводе go test -v)
		rrule      string    // правило повторения
		isArchived bool      // флаг архивации
		targetDate time.Time // дата, которую проверяем
		wantDue    bool      // ожидаемый булевый результат IsDue
		wantErr    bool      // ожидаем ли ошибку (true) или nil (false)
	}{
		{
			name:       "архивная привычка никогда не активна",
			rrule:      "FREQ=DAILY;INTERVAL=1",
			isArchived: true,
			// Дата полностью подходит под DAILY, но из-за IsArchived должно быть false.
			targetDate: startDate.AddDate(0, 0, 1),
			wantDue:    false,
			wantErr:    false,
		},
		{
			name:       "целевая дата раньше StartDate",
			rrule:      "FREQ=DAILY;INTERVAL=1",
			isArchived: false,
			// Привычка ещё не началась (проверяем вчерашний день относительно старта).
			targetDate: startDate.AddDate(0, 0, -1),
			wantDue:    false,
			wantErr:    false,
		},
		{
			name:       "день старта, но время раньше часа создания",
			rrule:      "FREQ=DAILY;INTERVAL=1",
			isArchived: false,
			// StartDate в 18:00, а проверяем в 09:00 того же дня.
			// Благодаря dateOnly() время суток должно игнорироваться -> true.
			targetDate: time.Date(2026, 11, 25, 9, 0, 0, 0, time.UTC),
			wantDue:    true,
			wantErr:    false,
		},
		{
			// По стандарту RFC 5545, если BYDAY не задан, день недели берётся из StartDate (среда).
			// Через 7 дней снова среда -> должно быть true.
			name:       "WEEKLY без BYDAY активен в день недели StartDate",
			rrule:      "FREQ=WEEKLY",
			isArchived: false,
			targetDate: startDate.AddDate(0, 0, 7),
			wantDue:    true,
			wantErr:    false,
		},
		{
			// StartDate — среда, проверяем четверг без BYDAY -> должно быть false.
			name:       "WEEKLY без BYDAY не активен в другой день недели",
			rrule:      "FREQ=WEEKLY",
			isArchived: false,
			targetDate: startDate.AddDate(0, 0, 1),
			wantDue:    false,
			wantErr:    false,
		},
		{
			name:       "неподдерживаемая частота (HOURLY) возвращает ошибку",
			rrule:      "FREQ=HOURLY;INTERVAL=1",
			isArchived: false,
			targetDate: startDate,
			wantDue:    false,
			wantErr:    true,
		},
		{
			name:       "некорректный RRule в структуре возвращает ошибку",
			rrule:      "BAD_RULE",
			isArchived: false,
			targetDate: startDate,
			wantDue:    false,
			wantErr:    true,
		},
	}

	// Проходим по всем сценариям из таблицы.
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			habit := Habit{
				Title:     "Тестовая привычка",
				RRule:     tc.rrule,
				StartDate: startDate,
			}
			if tc.isArchived {
				archivedAt := startDate
				habit.ArchivedAt = &archivedAt
			}

			gotDue, err := habit.IsDue(tc.targetDate)

			// (err != nil) превращает наличие ошибки в bool и позволяет
			// одной строкой проверить оба случая: ждали ошибку или не ждали.
			if (err != nil) != tc.wantErr {
				t.Fatalf("IsDue() ошибка = %v, ожидали ошибку: %v", err, tc.wantErr)
			}
			if gotDue != tc.wantDue {
				t.Errorf("IsDue() = %v, ожидали %v", gotDue, tc.wantDue)
			}
		})
	}
}

// TestParseRRule проверяет внутренний парсер RRULE-строк.
// Так как тестовый файл находится в том же пакете (package core),
// у нас есть прямой доступ к неэкспортируемой функции parseRRule и полям recurrenceRule.
func TestParseRRule(t *testing.T) {
	t.Run("полный валидный RRULE разбирается корректно", func(t *testing.T) {
		// Включаем все поддерживаемые ключи и лишнюю ';' в конце (должна игнорироваться).
		input := "FREQ=WEEKLY;INTERVAL=2;UNTIL=20301231T235959Z;COUNT=10;BYDAY=MO,WE;"

		rule, err := parseRRule(input)
		if err != nil {
			t.Fatalf("не ожидали ошибку парсинга, получили: %v", err)
		}

		if rule.Freq != "WEEKLY" {
			t.Errorf("Freq: ожидали WEEKLY, получили %q", rule.Freq)
		}
		if rule.Interval != 2 {
			t.Errorf("Interval: ожидали 2, получили %d", rule.Interval)
		}
		if rule.count != 10 {
			t.Errorf("count: ожидали 10, получили %d", rule.count)
		}

		expectedUntil := time.Date(2030, 12, 31, 23, 59, 59, 0, time.UTC)
		if !rule.until.Equal(expectedUntil) {
			t.Errorf("until: ожидали %v, получили %v", expectedUntil, rule.until)
		}

		// Сравниваем слайсы строк через стандартный пакет slices.
		expectedDays := []string{"MO", "WE"}
		if !slices.Equal(rule.byDays, expectedDays) {
			t.Errorf("byDays: ожидали %v, получили %v", expectedDays, rule.byDays)
		}
	})

	t.Run("интервал по умолчанию равен 1", func(t *testing.T) {
		rule, err := parseRRule("FREQ=DAILY")
		if err != nil {
			t.Fatalf("не ожидали ошибку парсинга, получили: %v", err)
		}
		if rule.Interval != 1 {
			t.Errorf("Interval по умолчанию должен быть 1, получили %d", rule.Interval)
		}
	})

	t.Run("UNTIL в формате только даты и дедупликация BYDAY", func(t *testing.T) {
		rule, err := parseRRule("FREQ=WEEKLY;UNTIL=20301231;BYDAY=MO,MO,FR")
		if err != nil {
			t.Fatalf("не ожидали ошибку парсинга, получили: %v", err)
		}
		expectedUntil := time.Date(2030, 12, 31, 0, 0, 0, 0, time.UTC)
		if !rule.until.Equal(expectedUntil) {
			t.Errorf("until: ожидали %v, получили %v", expectedUntil, rule.until)
		}
		expectedDays := []string{"MO", "FR"}
		if !slices.Equal(rule.byDays, expectedDays) {
			t.Errorf("byDays: ожидали %v, получили %v", expectedDays, rule.byDays)
		}
	})

	// Табличная проверка всех вариантов ошибочного ввода для parseRRule.
	invalidCases := []struct {
		name  string
		rrule string
	}{
		{
			name:  "пустая строка",
			rrule: "",
		},
		{
			name:  "отсутствует FREQ",
			rrule: "INTERVAL=2",
		},
		{
			name:  "неподдерживаемый FREQ (HOURLY)",
			rrule: "FREQ=HOURLY",
		},
		{
			name:  "неподдерживаемый FREQ (MINUTELY)",
			rrule: "FREQ=MINUTELY",
		},
		{
			name:  "часть без знака равно",
			rrule: "FREQ",
		},
		{
			name:  "нечисловой INTERVAL",
			rrule: "FREQ=DAILY;INTERVAL=abc",
		},
		{
			// Граничное значение: 0 не является допустимым интервалом (interval <= 0).
			// Без этой проверки формула с остатком от деления % rule.Interval в IsDue вызвала бы panic.
			name:  "нулевой INTERVAL",
			rrule: "FREQ=DAILY;INTERVAL=0",
		},
		{
			// Отрицательный интервал тоже не имеет смысла для расписания и должен отклоняться.
			name:  "отрицательный INTERVAL",
			rrule: "FREQ=DAILY;INTERVAL=-1",
		},
		{
			name:  "неверный формат даты UNTIL",
			rrule: "FREQ=DAILY;UNTIL=2030-12-31",
		},
		{
			name:  "нечисловой COUNT",
			rrule: "FREQ=DAILY;COUNT=много",
		},
		{
			name:  "нулевой COUNT",
			rrule: "FREQ=DAILY;COUNT=0",
		},
		{
			name:  "отрицательный COUNT",
			rrule: "FREQ=DAILY;COUNT=-2",
		},
		{
			name:  "неизвестный ключ",
			rrule: "FREQ=DAILY;UNKNOWN=1",
		},
		{
			// Пустой BYDAY= недопустим (иначе strings.Split вернул бы слайс с пустой строкой).
			name:  "пустой BYDAY",
			rrule: "FREQ=WEEKLY;BYDAY=",
		},
		{
			// Пустой элемент внутри списка дней (лишняя запятая).
			name:  "пустой элемент в BYDAY",
			rrule: "FREQ=WEEKLY;BYDAY=MO,,FR",
		},
		{
			name:  "неизвестный код дня в BYDAY",
			rrule: "FREQ=WEEKLY;BYDAY=MO,XX",
		},
		{
			name:  "полное название дня в BYDAY вместо кода",
			rrule: "FREQ=WEEKLY;BYDAY=Monday",
		},
		{
			name:  "BYDAY с FREQ=DAILY не поддерживается",
			rrule: "FREQ=DAILY;BYDAY=MO",
		},
		{
			name:  "BYDAY с FREQ=MONTHLY не поддерживается",
			rrule: "FREQ=MONTHLY;BYDAY=MO",
		},
		{
			name:  "BYDAY с FREQ=YEARLY не поддерживается",
			rrule: "FREQ=YEARLY;BYDAY=MO",
		},
	}

	for _, tc := range invalidCases {
		t.Run("ошибка при: "+tc.name, func(t *testing.T) {
			rule, err := parseRRule(tc.rrule)
			if err == nil {
				t.Errorf("для %q ожидали ошибку, но получили nil (rule=%+v)", tc.rrule, rule)
			}
			// При возврате ошибки указатель на правило должен быть nil.
			if rule != nil {
				t.Errorf("для %q при ошибке ожидали rule == nil, получили %+v", tc.rrule, rule)
			}
		})
	}
}

// TestHabitDate_Boundaries дополняет TestHabitDate проверкой перехода через
// полночь, границу месяца/года и нулевого часа старта дня.
func TestHabitDate_Boundaries(t *testing.T) {
	tests := []struct {
		name         string
		input        time.Time
		dayStartHour int
		want         time.Time
	}{
		{
			name: "переход через границу года (1 января 02:00 при старте в 06:00 -> 31 декабря)",
			// AddDate(0, 0, -1) должен корректно переключить не только день, но и месяц с годом.
			input:        time.Date(2026, 1, 1, 2, 0, 0, 0, time.UTC),
			dayStartHour: 6,
			want:         time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "ровно полночь при старте дня в 06:00 относится к вчерашнему дню",
			// 0 < 6 — это всё ещё вчерашний день привычек.
			input:        time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
			dayStartHour: 6,
			want:         time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "старт дня в 00:00 никогда не сдвигает дату назад",
			// В полночь Hour() == 0, условие 0 < 0 ложно -> остаётся 26 ноября.
			input:        time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
			dayStartHour: 0,
			want:         time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := HabitDate(tc.input, tc.dayStartHour)
			// Всегда сравниваем time.Time через .Equal(), а не через ==.
			if !got.Equal(tc.want) {
				t.Errorf("HabitDate(%v, %d) = %v, ожидали %v", tc.input, tc.dayStartHour, got, tc.want)
			}
		})
	}
}

// TestIsDue_WeeklyInterval проверяет еженедельные привычки с INTERVAL > 1
// как без BYDAY (день берётся из StartDate), так и с BYDAY на переходе недель.
func TestIsDue_WeeklyInterval(t *testing.T) {
	// StartDate: 25 ноября 2026 (среда).
	// Календарная неделя старта (Пн-Вс): 23–29 ноября 2026 (неделя 0).
	// Следующая неделя: 30 ноября – 6 декабря 2026 (неделя 1, пропускается при INTERVAL=2).
	// Через одну неделю: 7–13 декабря 2026 (неделя 2, снова активна).
	startDate := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		rrule      string
		targetDate time.Time
		wantDue    bool
	}{
		{
			name:       "без BYDAY раз в 2 недели: неделя 0 среда (старт) -> true",
			rrule:      "FREQ=WEEKLY;INTERVAL=2",
			targetDate: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "без BYDAY раз в 2 недели: неделя 0 четверг -> false",
			rrule:      "FREQ=WEEKLY;INTERVAL=2",
			targetDate: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "без BYDAY раз в 2 недели: неделя 1 среда (пропуск) -> false",
			rrule:      "FREQ=WEEKLY;INTERVAL=2",
			targetDate: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "без BYDAY раз в 2 недели: неделя 2 среда -> true",
			rrule:      "FREQ=WEEKLY;INTERVAL=2",
			targetDate: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			// Старт в среду, проверяем пятницу той же недели -> true.
			name:       "с BYDAY=MO,FR раз в 2 недели: неделя 0 пятница -> true",
			rrule:      "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,FR",
			targetDate: time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			// Важный граничный случай: понедельник 30 ноября всего через 5 дней после старта,
			// но календарно это уже неделя 1 (которая при INTERVAL=2 пропускается) -> false.
			name:       "с BYDAY=MO,FR раз в 2 недели: неделя 1 понедельник -> false",
			rrule:      "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,FR",
			targetDate: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "с BYDAY=MO,FR раз в 2 недели: неделя 1 пятница -> false",
			rrule:      "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,FR",
			targetDate: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "с BYDAY=MO,FR раз в 2 недели: неделя 2 понедельник -> true",
			rrule:      "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,FR",
			targetDate: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "с BYDAY=MO,FR раз в 2 недели: неделя 2 пятница -> true",
			rrule:      "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,FR",
			targetDate: time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			habit := Habit{
				Title:     "Раз в две недели",
				RRule:     tc.rrule,
				StartDate: startDate,
			}

			gotDue, err := habit.IsDue(tc.targetDate)
			if err != nil {
				t.Fatalf("не ожидали ошибку IsDue: %v", err)
			}
			if gotDue != tc.wantDue {
				t.Errorf("IsDue(%s) = %v, ожидали %v", tc.targetDate.Format("2006-01-02"), gotDue, tc.wantDue)
			}
		})
	}
}

func TestIsDue_UntilAndCount(t *testing.T) {
	// StartDate: 25 ноября 2026 (среда).
	wedStart := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	// StartDate: 29 ноября 2026 (воскресенье).
	sunStart := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		startDate  time.Time
		rrule      string
		targetDate time.Time
		wantDue    bool
	}{
		{
			name:       "DAILY с UNTIL: день окончания включительно -> true",
			startDate:  wedStart,
			rrule:      "FREQ=DAILY;UNTIL=20261127T235959Z",
			targetDate: time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "DAILY с UNTIL: день после окончания -> false",
			startDate:  wedStart,
			rrule:      "FREQ=DAILY;UNTIL=20261127T235959Z",
			targetDate: time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "DAILY INTERVAL=2 COUNT=3: 3-е повторение (день 4) -> true",
			startDate:  wedStart,
			rrule:      "FREQ=DAILY;INTERVAL=2;COUNT=3",
			targetDate: time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "DAILY INTERVAL=2 COUNT=3: 4-е повторение (день 6) -> false",
			startDate:  wedStart,
			rrule:      "FREQ=DAILY;INTERVAL=2;COUNT=3",
			targetDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "WEEKLY с UNTIL в формате даты: в день UNTIL -> true",
			startDate:  wedStart,
			rrule:      "FREQ=WEEKLY;BYDAY=MO,FR;UNTIL=20261204",
			targetDate: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "WEEKLY с UNTIL в формате даты: после UNTIL -> false",
			startDate:  wedStart,
			rrule:      "FREQ=WEEKLY;BYDAY=MO,FR;UNTIL=20261204",
			targetDate: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			// Старт в среду 25 ноя: #1 Пт 27 ноя, #2 Пн 30 ноя, #3 Пт 4 дек.
			name:       "WEEKLY BYDAY=MO,FR COUNT=3: 3-е повторение (Пт 4 дек) -> true",
			startDate:  wedStart,
			rrule:      "FREQ=WEEKLY;BYDAY=MO,FR;COUNT=3",
			targetDate: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "WEEKLY BYDAY=MO,FR COUNT=3: 4-е повторение (Пн 7 дек) -> false",
			startDate:  wedStart,
			rrule:      "FREQ=WEEKLY;BYDAY=MO,FR;COUNT=3",
			targetDate: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			// Старт в среду 25 ноя с INTERVAL=2: #1 Пт 27 ноя (нед 0), #2 Пн 7 дек (нед 2), #3 Пт 11 дек (нед 2).
			name:       "WEEKLY INTERVAL=2 BYDAY=MO,FR COUNT=3: 3-е повторение (Пт 11 дек) -> true",
			startDate:  wedStart,
			rrule:      "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,FR;COUNT=3",
			targetDate: time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "WEEKLY INTERVAL=2 BYDAY=MO,FR COUNT=3: 4-е повторение (Пн 21 дек) -> false",
			startDate:  wedStart,
			rrule:      "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,FR;COUNT=3",
			targetDate: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			// Старт в воскресенье 29 ноя: в неделю 0 повторений нет, #1 Пн 30 ноя, #2 Пт 4 дек.
			name:       "WEEKLY старт в воскресенье BYDAY=MO,FR COUNT=2: #2 (Пт 4 дек) -> true",
			startDate:  sunStart,
			rrule:      "FREQ=WEEKLY;BYDAY=MO,FR;COUNT=2",
			targetDate: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "WEEKLY старт в воскресенье BYDAY=MO,FR COUNT=2: #3 (Пн 7 дек) -> false",
			startDate:  sunStart,
			rrule:      "FREQ=WEEKLY;BYDAY=MO,FR;COUNT=2",
			targetDate: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "WEEKLY без BYDAY COUNT=2: 2-е повторение (через 1 неделю) -> true",
			startDate:  wedStart,
			rrule:      "FREQ=WEEKLY;COUNT=2",
			targetDate: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "WEEKLY без BYDAY COUNT=2: 3-е повторение (через 2 недели) -> false",
			startDate:  wedStart,
			rrule:      "FREQ=WEEKLY;COUNT=2",
			targetDate: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			habit := Habit{
				Title:     "Тест UNTIL/COUNT",
				RRule:     tc.rrule,
				StartDate: tc.startDate,
			}

			gotDue, err := habit.IsDue(tc.targetDate)
			if err != nil {
				t.Fatalf("не ожидали ошибку IsDue: %v", err)
			}
			if gotDue != tc.wantDue {
				t.Errorf("IsDue(%s) = %v, ожидали %v", tc.targetDate.Format("2006-01-02"), gotDue, tc.wantDue)
			}
		})
	}
}

func TestIsDue_MonthlyAndYearly(t *testing.T) {
	tests := []struct {
		name       string
		startDate  time.Time
		rrule      string
		targetDate time.Time
		wantDue    bool
	}{
		// --- MONTHLY ---
		{
			name:       "MONTHLY: старт 15 ноя -> 15 дек (true)",
			startDate:  time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY",
			targetDate: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "MONTHLY: старт 15 ноя -> 16 дек (false)",
			startDate:  time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY",
			targetDate: time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			// Полгода (ТО / плановый осмотр): старт 10 авг 2026 -> 10 фев 2027 -> 10 авг 2027.
			name:       "MONTHLY INTERVAL=6 (ТО): через 6 месяцев с переходом года -> true",
			startDate:  time.Date(2026, 8, 10, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY;INTERVAL=6",
			targetDate: time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "MONTHLY INTERVAL=6 (ТО): через 3 месяца -> false",
			startDate:  time.Date(2026, 8, 10, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY;INTERVAL=6",
			targetDate: time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "MONTHLY INTERVAL=6 (ТО): через 12 месяцев -> true",
			startDate:  time.Date(2026, 8, 10, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY;INTERVAL=6",
			targetDate: time.Date(2027, 8, 10, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "MONTHLY INTERVAL=6 COUNT=2: 2-е ТО (через 6 мес) -> true",
			startDate:  time.Date(2026, 8, 10, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY;INTERVAL=6;COUNT=2",
			targetDate: time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "MONTHLY INTERVAL=6 COUNT=2: 3-е ТО (через 12 мес) -> false",
			startDate:  time.Date(2026, 8, 10, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY;INTERVAL=6;COUNT=2",
			targetDate: time.Date(2027, 8, 10, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			// Строго по RFC 5545: в феврале и апреле нет 31-го числа, они пропускаются.
			name:       "MONTHLY старт 31 янв: 28 фев пропускается -> false",
			startDate:  time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY;COUNT=3",
			targetDate: time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "MONTHLY старт 31 янв COUNT=3: 31 мая является 3-м вхождением -> true",
			startDate:  time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY;COUNT=3",
			targetDate: time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "MONTHLY старт 31 янв COUNT=3: 31 июл (4-е вхождение) -> false",
			startDate:  time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY;COUNT=3",
			targetDate: time.Date(2026, 7, 31, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "MONTHLY с UNTIL: после границы -> false",
			startDate:  time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=MONTHLY;UNTIL=20260315",
			targetDate: time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},

		// --- YEARLY ---
		{
			name:       "YEARLY: ровно через год -> true",
			startDate:  time.Date(2026, 5, 20, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=YEARLY",
			targetDate: time.Date(2027, 5, 20, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "YEARLY: другой день того же месяца -> false",
			startDate:  time.Date(2026, 5, 20, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=YEARLY",
			targetDate: time.Date(2027, 5, 21, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "YEARLY INTERVAL=2: год 1 пропускается -> false",
			startDate:  time.Date(2026, 5, 20, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=YEARLY;INTERVAL=2",
			targetDate: time.Date(2027, 5, 20, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "YEARLY INTERVAL=2: год 2 -> true",
			startDate:  time.Date(2026, 5, 20, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=YEARLY;INTERVAL=2",
			targetDate: time.Date(2028, 5, 20, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "YEARLY високосный 29 фев COUNT=2: 2025 пропускается -> false",
			startDate:  time.Date(2024, 2, 29, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=YEARLY;COUNT=2",
			targetDate: time.Date(2025, 2, 28, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
		{
			name:       "YEARLY високосный 29 фев COUNT=2: 2028 (2-е вхождение) -> true",
			startDate:  time.Date(2024, 2, 29, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=YEARLY;COUNT=2",
			targetDate: time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC),
			wantDue:    true,
		},
		{
			name:       "YEARLY високосный 29 фев COUNT=2: 2032 (3-е вхождение) -> false",
			startDate:  time.Date(2024, 2, 29, 9, 0, 0, 0, time.UTC),
			rrule:      "FREQ=YEARLY;COUNT=2",
			targetDate: time.Date(2032, 2, 29, 0, 0, 0, 0, time.UTC),
			wantDue:    false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			habit := Habit{
				Title:     "Тест MONTHLY/YEARLY",
				RRule:     tc.rrule,
				StartDate: tc.startDate,
			}

			gotDue, err := habit.IsDue(tc.targetDate)
			if err != nil {
				t.Fatalf("не ожидали ошибку IsDue: %v", err)
			}
			if gotDue != tc.wantDue {
				t.Errorf("IsDue(%s) = %v, ожидали %v", tc.targetDate.Format("2006-01-02"), gotDue, tc.wantDue)
			}
		})
	}
}
