package core

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestNewEntry проверяет конструктор NewEntry:
// корректное заполнение полей и валидацию входных аргументов.
func TestNewEntry(t *testing.T) {
	validHabitUUID := uuid.NewString()
	validDate := time.Date(2026, 12, 1, 14, 30, 0, 0, time.UTC)

	t.Run("валидная отметка создаётся без ошибок", func(t *testing.T) {
		before := time.Now().UTC()
		entry, err := NewEntry(validHabitUUID, validDate)
		after := time.Now().UTC()

		if err != nil {
			t.Fatalf("не ожидали ошибку при создании Entry, получили: %v", err)
		}
		if entry == nil {
			t.Fatalf("ожидали непустой указатель на Entry, получили nil")
		}

		if entry.HabitUUID != validHabitUUID {
			t.Errorf("HabitUUID: ожидали %q, получили %q", validHabitUUID, entry.HabitUUID)
		}
		if entry.Date != "2026-12-01" {
			t.Errorf("Date: ожидали %q, получили %q", "2026-12-01", entry.Date)
		}
		if entry.UUID == "" {
			t.Errorf("UUID должен быть сгенерирован и не быть пустым")
		} else if _, err := uuid.Parse(entry.UUID); err != nil {
			t.Errorf("UUID %q должен быть валидным UUID: %v", entry.UUID, err)
		}

		if entry.DeletedAt != nil || entry.IsDeleted() {
			t.Errorf("новая отметка не должна быть помечена как удалённая (DeletedAt == nil)")
		}
		if entry.CompletedAt.IsZero() {
			t.Errorf("CompletedAt должен быть заполнен")
		}
		if entry.UpdatedAt.IsZero() {
			t.Errorf("UpdatedAt должен быть заполнен")
		}
		if entry.CompletedAt.Location() != time.UTC || entry.UpdatedAt.Location() != time.UTC {
			t.Errorf("метки времени должны храниться в UTC, получили CompletedAt=%v, UpdatedAt=%v", entry.CompletedAt.Location(), entry.UpdatedAt.Location())
		}
		if entry.CompletedAt.Before(before) || entry.CompletedAt.After(after) {
			t.Errorf("CompletedAt (%v) должен быть в пределах [%v, %v]", entry.CompletedAt, before, after)
		}
		if !entry.UpdatedAt.Equal(entry.CompletedAt) {
			t.Errorf("при создании UpdatedAt (%v) должен совпадать с CompletedAt (%v)", entry.UpdatedAt, entry.CompletedAt)
		}

		// Проверяем, что две отметки получают разные UUID.
		secondEntry, err := NewEntry(validHabitUUID, validDate)
		if err != nil {
			t.Fatalf("не ожидали ошибку при создании второй Entry: %v", err)
		}
		if entry.UUID == secondEntry.UUID {
			t.Errorf("две Entry не должны получать одинаковый UUID: %q", entry.UUID)
		}
	})

	// Табличный тест для невалидных входных данных.
	invalidCases := []struct {
		name      string
		habitUUID string
		date      time.Time
	}{
		{
			name:      "пустой habitUUID возвращает ошибку",
			habitUUID: "",
			date:      validDate,
		},
		{
			name:      "habitUUID из одних пробелов возвращает ошибку",
			habitUUID: "   ",
			date:      validDate,
		},
		{
			name:      "нулевая дата возвращает ошибку",
			habitUUID: validHabitUUID,
			date:      time.Time{},
		},
		{
			name:      "пустой habitUUID и нулевая дата вместе возвращают ошибку",
			habitUUID: "",
			date:      time.Time{},
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := NewEntry(tc.habitUUID, tc.date)
			if err == nil {
				t.Fatalf("ожидали ошибку, но получили nil (entry=%+v)", entry)
			}
			if entry != nil {
				t.Errorf("при ошибке конструктор должен возвращать nil вместо %+v", entry)
			}
		})
	}
}

// TestAddEntry проверяет добавление отметок в список:
// валидацию, отсутствие дублей за один день (независимо от времени суток)
// и независимость разных дней и разных привычек.
func TestAddEntry(t *testing.T) {
	habitA := uuid.NewString()
	habitB := uuid.NewString()

	t.Run("добавляет валидную отметку в пустой слайс", func(t *testing.T) {
		var entries []Entry
		date := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

		entries, err := AddEntry(entries, habitA, date)
		if err != nil {
			t.Fatalf("не ожидали ошибку при добавлении Entry: %v", err)
		}
		if len(entries) != 1 {
			t.Fatalf("ожидали 1 запись, получили %d", len(entries))
		}
		if entries[0].HabitUUID != habitA {
			t.Errorf("HabitUUID: ожидали %q, получили %q", habitA, entries[0].HabitUUID)
		}
		if entries[0].Date != "2026-12-01" {
			t.Errorf("Date: ожидали %q, получили %q", "2026-12-01", entries[0].Date)
		}
	})

	t.Run("возвращает ошибку и не меняет список при невалидных данных", func(t *testing.T) {
		validDate := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
		entries, err := AddEntry(nil, habitA, validDate)
		if err != nil {
			t.Fatalf("не ожидали ошибку при создании исходной записи: %v", err)
		}

		invalidCases := []struct {
			name      string
			habitUUID string
			date      time.Time
		}{
			{name: "пустой habitUUID", habitUUID: "", date: validDate},
			{name: "пробельный habitUUID", habitUUID: "  \t ", date: validDate},
			{name: "нулевая дата", habitUUID: habitA, date: time.Time{}},
		}

		for _, tc := range invalidCases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := AddEntry(entries, tc.habitUUID, tc.date)
				if err == nil {
					t.Fatalf("ожидали ошибку, но получили nil")
				}
				if len(got) != 1 {
					t.Errorf("список не должен меняться при ошибке: ожидали 1, получили %d", len(got))
				}
			})
		}
	})

	t.Run("повторная отметка того же дня с разным временем суток (10:00 и 22:00) не создаёт дубль", func(t *testing.T) {
		morning := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
		evening := time.Date(2026, 12, 1, 22, 0, 0, 0, time.UTC)

		entries, err := AddEntry(nil, habitA, morning)
		if err != nil {
			t.Fatalf("не ожидали ошибку при первой отметке: %v", err)
		}
		if len(entries) != 1 {
			t.Fatalf("после первой отметки ожидали 1 запись, получили %d", len(entries))
		}
		first := entries[0]

		entries, err = AddEntry(entries, habitA, evening)
		if err != nil {
			t.Fatalf("повторная отметка не должна возвращать ошибку, получили: %v", err)
		}
		if len(entries) != 1 {
			t.Fatalf("повторная отметка в 22:00 того же дня создала дубль: ожидали 1 запись, получили %d", len(entries))
		}
		if entries[0].Date != "2026-12-01" {
			t.Errorf("Date: ожидали %q, получили %q", "2026-12-01", entries[0].Date)
		}
		if entries[0].UUID != first.UUID {
			t.Errorf("при повторной отметке должна сохраняться исходная запись (UUID %q), а не создаваться новая (%q)", first.UUID, entries[0].UUID)
		}
		if !entries[0].CompletedAt.Equal(first.CompletedAt) || !entries[0].UpdatedAt.Equal(first.UpdatedAt) {
			t.Errorf("исходная запись не должна перезаписываться при повторной отметке")
		}
	})

	t.Run("повторная отметка после переноса дня через HabitDate не создаёт дубль", func(t *testing.T) {
		// Начало дня — 06:00. Отметка 2 декабря в 02:00 относится к 1 декабря.
		dayStartHour := 6
		daytime := HabitDate(time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC), dayStartHour)
		afterMidnight := HabitDate(time.Date(2026, 12, 2, 2, 0, 0, 0, time.UTC), dayStartHour)

		entries, err := AddEntry(nil, habitA, daytime)
		if err != nil {
			t.Fatalf("не ожидали ошибку при дневной отметке: %v", err)
		}
		entries, err = AddEntry(entries, habitA, afterMidnight)
		if err != nil {
			t.Fatalf("не ожидали ошибку при ночной отметке: %v", err)
		}

		if len(entries) != 1 {
			t.Fatalf("отметка в 02:00 относится к тому же дню %q и не должна создавать дубль: ожидали 1 запись, получили %d", "2026-12-01", len(entries))
		}
	})

	t.Run("та же привычка в другой день добавляется как отдельная запись", func(t *testing.T) {
		day1 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
		day2 := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

		entries, err := AddEntry(nil, habitA, day1)
		if err != nil {
			t.Fatalf("не ожидали ошибку для первого дня: %v", err)
		}
		entries, err = AddEntry(entries, habitA, day2)
		if err != nil {
			t.Fatalf("не ожидали ошибку для второго дня: %v", err)
		}

		if len(entries) != 2 {
			t.Fatalf("ожидали 2 записи за разные дни, получили %d", len(entries))
		}
		if entries[0].Date != "2026-12-01" || entries[1].Date != "2026-12-02" {
			t.Errorf("получили неожиданные даты: %q и %q", entries[0].Date, entries[1].Date)
		}
	})

	t.Run("разные привычки в один и тот же день добавляются независимо", func(t *testing.T) {
		date := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

		entries, err := AddEntry(nil, habitA, date)
		if err != nil {
			t.Fatalf("не ожидали ошибку для habitA: %v", err)
		}
		entries, err = AddEntry(entries, habitB, date)
		if err != nil {
			t.Fatalf("не ожидали ошибку для habitB: %v", err)
		}

		if len(entries) != 2 {
			t.Fatalf("ожидали 2 записи для разных привычек в один день, получили %d", len(entries))
		}
	})

	t.Run("повторная отметка ранее удалённого дня восстанавливает запись с тем же UUID", func(t *testing.T) {
		morning := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
		evening := time.Date(2026, 12, 1, 22, 0, 0, 0, time.UTC)
		past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

		entries, err := AddEntry(nil, habitA, morning)
		if err != nil {
			t.Fatalf("не ожидали ошибку при создании записи: %v", err)
		}
		originalUUID := entries[0].UUID

		entries, err = DeleteEntry(entries, habitA, morning)
		if err != nil {
			t.Fatalf("не ожидали ошибку при снятии отметки: %v", err)
		}
		entries[0].CompletedAt = past
		entries[0].UpdatedAt = past

		before := time.Now().UTC()
		entries, err = AddEntry(entries, habitA, evening)
		after := time.Now().UTC()
		if err != nil {
			t.Fatalf("не ожидали ошибку при восстановлении записи: %v", err)
		}

		if len(entries) != 1 {
			t.Fatalf("при восстановлении не должен создаваться дубль: ожидали 1 запись, получили %d", len(entries))
		}
		if entries[0].UUID != originalUUID {
			t.Errorf("при восстановлении должен сохраняться исходный UUID %q, получили %q", originalUUID, entries[0].UUID)
		}
		if entries[0].DeletedAt != nil || entries[0].IsDeleted() {
			t.Errorf("после восстановления DeletedAt должен быть nil и IsDeleted() == false")
		}
		if entries[0].CompletedAt.Before(before) || entries[0].CompletedAt.After(after) {
			t.Errorf("CompletedAt (%v) должен обновиться в пределах [%v, %v]", entries[0].CompletedAt, before, after)
		}
		if entries[0].UpdatedAt.Before(before) || entries[0].UpdatedAt.After(after) {
			t.Errorf("UpdatedAt (%v) должен обновиться в пределах [%v, %v]", entries[0].UpdatedAt, before, after)
		}
	})
}

func TestDeleteEntry(t *testing.T) {
	habitA := uuid.NewString()
	habitB := uuid.NewString()
	past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("помечает существующую отметку как удалённую независимо от времени суток", func(t *testing.T) {
		morning := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
		evening := time.Date(2026, 12, 1, 22, 0, 0, 0, time.UTC)

		entries, err := AddEntry(nil, habitA, morning)
		if err != nil {
			t.Fatalf("не ожидали ошибку при создании записи: %v", err)
		}
		originalUUID := entries[0].UUID
		originalCompletedAt := past
		entries[0].CompletedAt = originalCompletedAt
		entries[0].UpdatedAt = past

		before := time.Now().UTC()
		entries, err = DeleteEntry(entries, habitA, evening)
		after := time.Now().UTC()
		if err != nil {
			t.Fatalf("не ожидали ошибку при удалении: %v", err)
		}

		if len(entries) != 1 {
			t.Fatalf("при soft delete запись должна остаться в слайсе: ожидали 1, получили %d", len(entries))
		}
		if entries[0].DeletedAt == nil || !entries[0].IsDeleted() {
			t.Fatalf("ожидали ненулевой DeletedAt и IsDeleted() == true")
		}
		if entries[0].UUID != originalUUID {
			t.Errorf("UUID не должен меняться при удалении: ожидали %q, получили %q", originalUUID, entries[0].UUID)
		}
		if !entries[0].CompletedAt.Equal(originalCompletedAt) {
			t.Errorf("CompletedAt не должен меняться при удалении")
		}
		if entries[0].DeletedAt.Location() != time.UTC || entries[0].UpdatedAt.Location() != time.UTC {
			t.Errorf("DeletedAt и UpdatedAt должны храниться в UTC, получили %v и %v", entries[0].DeletedAt.Location(), entries[0].UpdatedAt.Location())
		}
		if entries[0].DeletedAt.Before(before) || entries[0].DeletedAt.After(after) {
			t.Errorf("DeletedAt (%v) должен быть в пределах [%v, %v]", *entries[0].DeletedAt, before, after)
		}
		if !entries[0].UpdatedAt.Equal(*entries[0].DeletedAt) {
			t.Errorf("при удалении UpdatedAt (%v) должен совпадать с DeletedAt (%v)", entries[0].UpdatedAt, *entries[0].DeletedAt)
		}
	})

	t.Run("повторное удаление идемпотентно и не меняет DeletedAt и UpdatedAt", func(t *testing.T) {
		date := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
		entries, err := AddEntry(nil, habitA, date)
		if err != nil {
			t.Fatalf("не ожидали ошибку: %v", err)
		}
		entries, err = DeleteEntry(entries, habitA, date)
		if err != nil {
			t.Fatalf("не ожидали ошибку: %v", err)
		}
		deletedAt := past
		entries[0].DeletedAt = &deletedAt
		entries[0].UpdatedAt = past

		entries, err = DeleteEntry(entries, habitA, date)
		if err != nil {
			t.Fatalf("повторное удаление не должно возвращать ошибку: %v", err)
		}
		if entries[0].DeletedAt == nil || !entries[0].IsDeleted() {
			t.Fatalf("ожидали IsDeleted() == true")
		}
		if !entries[0].DeletedAt.Equal(past) {
			t.Errorf("повторное удаление не должно менять DeletedAt: ожидали %v, получили %v", past, *entries[0].DeletedAt)
		}
		if !entries[0].UpdatedAt.Equal(past) {
			t.Errorf("повторное удаление не должно менять UpdatedAt: ожидали %v, получили %v", past, entries[0].UpdatedAt)
		}
	})

	t.Run("удаление отсутствующей записи не затрагивает другие записи и не возвращает ошибку", func(t *testing.T) {
		day1 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
		day2 := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

		entries, err := AddEntry(nil, habitA, day1)
		if err != nil {
			t.Fatalf("не ожидали ошибку: %v", err)
		}

		// Другой день той же привычки
		entries, err = DeleteEntry(entries, habitA, day2)
		if err != nil {
			t.Fatalf("не ожидали ошибку для отсутствующего дня: %v", err)
		}
		// Другая привычка в тот же день
		entries, err = DeleteEntry(entries, habitB, day1)
		if err != nil {
			t.Fatalf("не ожидали ошибку для другой привычки: %v", err)
		}

		if len(entries) != 1 || entries[0].IsDeleted() {
			t.Errorf("существующая запись habitA за day1 не должна была измениться: %+v", entries)
		}
	})

	t.Run("возвращает ошибку при невалидных аргументах", func(t *testing.T) {
		validDate := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
		entries, err := AddEntry(nil, habitA, validDate)
		if err != nil {
			t.Fatalf("не ожидали ошибку: %v", err)
		}

		invalidCases := []struct {
			name      string
			habitUUID string
			date      time.Time
		}{
			{name: "пустой habitUUID", habitUUID: "", date: validDate},
			{name: "пробельный habitUUID", habitUUID: "   ", date: validDate},
			{name: "нулевая дата", habitUUID: habitA, date: time.Time{}},
		}

		for _, tc := range invalidCases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := DeleteEntry(entries, tc.habitUUID, tc.date)
				if err == nil {
					t.Fatalf("ожидали ошибку, но получили nil")
				}
				if len(got) != 1 || got[0].IsDeleted() {
					t.Errorf("список не должен меняться при ошибке: %+v", got)
				}
			})
		}
	})
}

func TestIsCompleted(t *testing.T) {
	habitA := uuid.NewString()
	habitB := uuid.NewString()
	morning := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	evening := time.Date(2026, 12, 1, 22, 0, 0, 0, time.UTC)
	nextDay := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	if IsCompleted(nil, habitA, morning) {
		t.Errorf("для пустого слайса ожидали false")
	}

	entries, err := AddEntry(nil, habitA, morning)
	if err != nil {
		t.Fatalf("не ожидали ошибку: %v", err)
	}

	if !IsCompleted(entries, habitA, evening) {
		t.Errorf("ожидали true для того же дня при другом времени суток")
	}
	if IsCompleted(entries, habitB, morning) {
		t.Errorf("ожидали false для другой привычки")
	}
	if IsCompleted(entries, habitA, nextDay) {
		t.Errorf("ожидали false для другого дня")
	}
	if IsCompleted(entries, "", morning) || IsCompleted(entries, habitA, time.Time{}) {
		t.Errorf("ожидали false для невалидных аргументов")
	}

	entries, err = DeleteEntry(entries, habitA, morning)
	if err != nil {
		t.Fatalf("не ожидали ошибку при удалении: %v", err)
	}
	if IsCompleted(entries, habitA, morning) {
		t.Errorf("после DeleteEntry ожидали IsCompleted == false")
	}

	entries, err = AddEntry(entries, habitA, evening)
	if err != nil {
		t.Fatalf("не ожидали ошибку при восстановлении: %v", err)
	}
	if !IsCompleted(entries, habitA, morning) {
		t.Errorf("после восстановления через AddEntry ожидали IsCompleted == true")
	}
}
