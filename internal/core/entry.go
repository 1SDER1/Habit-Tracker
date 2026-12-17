package core

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const entryDateLayout = "2006-01-02"

// Entry представляет факт выполнения привычки за конкретный календарный день.
// При снятии отметки запись не удаляется физически, а заполняется DeletedAt
// для корректной синхронизации между устройствами.
type Entry struct {
	UUID        string
	HabitUUID   string
	Date        string
	CompletedAt time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

// IsDeleted сообщает, помечена ли отметка как удалённая.
func (e Entry) IsDeleted() bool {
	return e.DeletedAt != nil
}

// NewEntry создаёт новую отметку выполнения привычки за календарный день date.
// Дата сохраняется в формате YYYY-MM-DD в том часовом поясе, в котором передана;
// для учёта настройки начала дня передавайте результат HabitDate.
func NewEntry(habitUUID string, date time.Time) (*Entry, error) {
	if err := validateEntryInput(habitUUID, date); err != nil {
		return nil, err
	}

	entry := newEntry(habitUUID, date.Format(entryDateLayout))
	return &entry, nil
}

// AddEntry добавляет отметку выполнения привычки за календарный день date.
// Если активная отметка за этот день уже есть — слайс возвращается без изменений.
// Если отметка ранее была снята (DeletedAt != nil) — она восстанавливается с тем же UUID.
func AddEntry(entries []Entry, habitUUID string, date time.Time) ([]Entry, error) {
	if err := validateEntryInput(habitUUID, date); err != nil {
		return entries, err
	}

	dateStr := date.Format(entryDateLayout)
	idx := findEntryIndex(entries, habitUUID, dateStr)
	if idx != -1 {
		if !entries[idx].IsDeleted() {
			return entries, nil
		}

		now := time.Now().UTC()
		entries[idx].DeletedAt = nil
		entries[idx].CompletedAt = now
		entries[idx].UpdatedAt = now
		return entries, nil
	}

	return append(entries, newEntry(habitUUID, dateStr)), nil
}

// DeleteEntry снимает отметку выполнения привычки за календарный день date,
// фиксируя время удаления в DeletedAt и обновляя UpdatedAt (soft delete).
// Если записи нет или она уже удалена — слайс возвращается без изменений.
func DeleteEntry(entries []Entry, habitUUID string, date time.Time) ([]Entry, error) {
	if err := validateEntryInput(habitUUID, date); err != nil {
		return entries, err
	}

	dateStr := date.Format(entryDateLayout)
	idx := findEntryIndex(entries, habitUUID, dateStr)
	if idx == -1 || entries[idx].IsDeleted() {
		return entries, nil
	}

	now := time.Now().UTC()
	entries[idx].DeletedAt = &now
	entries[idx].UpdatedAt = now
	return entries, nil
}

// IsCompleted сообщает, есть ли активная (не удалённая) отметка для привычки за день date.
func IsCompleted(entries []Entry, habitUUID string, date time.Time) bool {
	if err := validateEntryInput(habitUUID, date); err != nil {
		return false
	}

	idx := findEntryIndex(entries, habitUUID, date.Format(entryDateLayout))
	return idx != -1 && !entries[idx].IsDeleted()
}

func validateEntryInput(habitUUID string, date time.Time) error {
	if strings.TrimSpace(habitUUID) == "" {
		return fmt.Errorf("habitUUID cannot be empty")
	}
	if date.IsZero() {
		return fmt.Errorf("date cannot be zero value")
	}
	return nil
}

func findEntryIndex(entries []Entry, habitUUID, dateStr string) int {
	for i, entry := range entries {
		if entry.HabitUUID == habitUUID && entry.Date == dateStr {
			return i
		}
	}
	return -1
}

func newEntry(habitUUID, dateStr string) Entry {
	now := time.Now().UTC()
	return Entry{
		UUID:        uuid.NewString(),
		HabitUUID:   habitUUID,
		Date:        dateStr,
		CompletedAt: now,
		UpdatedAt:   now,
		DeletedAt:   nil,
	}
}
