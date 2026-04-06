package task

import (
	"encoding/json"
	"fmt"
	"time"
)

type RecurrenceType string

const (
	RecurrenceTypeNone          RecurrenceType = ""
	RecurrenceTypeDaily         RecurrenceType = "daily"
	RecurrenceTypeMonthly       RecurrenceType = "monthly"
	RecurrenceTypeSpecificDates RecurrenceType = "specific_dates"
	RecurrenceTypeEvenOddDays   RecurrenceType = "even_odd_days"
)

type OddEven string

const (
	OddEvenEven OddEven = "even"
	OddEvenOdd  OddEven = "odd"
)

type Recurrence struct {
	Type          RecurrenceType `json:"type"`
	IntervalDays  int            `json:"interval_days,omitempty"`
	DayOfMonth    int            `json:"day_of_month,omitempty"`
	SpecificDates []string       `json:"specific_dates,omitempty"`
	OddEven       OddEven        `json:"odd_even,omitempty"`
}

func (r *Recurrence) UnmarshalJSON(data []byte) error {
	type Alias Recurrence
	aux := &struct {
		SpecificDates []string `json:"specific_dates"`
		*Alias
	}{
		Alias: (*Alias)(r),
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	return r.Validate()
}

func (r Recurrence) Validate() error {
	switch r.Type {
	case RecurrenceTypeNone:
		return nil
	case RecurrenceTypeDaily:
		if r.IntervalDays < 1 || r.IntervalDays > 365 {
			return fmt.Errorf("interval_days must be between 1 and 365")
		}
	case RecurrenceTypeMonthly:
		if r.DayOfMonth < 1 || r.DayOfMonth > 30 {
			return fmt.Errorf("day_of_month must be between 1 and 30")
		}
	case RecurrenceTypeSpecificDates:
		if len(r.SpecificDates) == 0 {
			return fmt.Errorf("specific_dates is required")
		}
		for _, dateStr := range r.SpecificDates {
			if _, err := time.Parse("2006-01-02", dateStr); err != nil {
				return fmt.Errorf("invalid date format in specific_dates: %s (expected YYYY-MM-DD)", dateStr)
			}
		}
	case RecurrenceTypeEvenOddDays:
		if r.OddEven != OddEvenEven && r.OddEven != OddEvenOdd {
			return fmt.Errorf("odd_even must be 'even' or 'odd'")
		}
	default:
		return fmt.Errorf("unknown recurrence type: %s", r.Type)
	}
	return nil
}

func (r Recurrence) IsZero() bool {
	return r.Type == RecurrenceTypeNone
}

func (r Recurrence) GetOccurrences(startDate, endDate time.Time) []time.Time {
	var occurrences []time.Time

	switch r.Type {
	case RecurrenceTypeDaily:
		occurrences = r.getDailyOccurrences(startDate, endDate)
	case RecurrenceTypeMonthly:
		occurrences = r.getMonthlyOccurrences(startDate, endDate)
	case RecurrenceTypeSpecificDates:
		occurrences = r.getSpecificDateOccurrences(startDate, endDate)
	case RecurrenceTypeEvenOddDays:
		occurrences = r.getEvenOddOccurrences(startDate, endDate)
	}

	return occurrences
}

func (r Recurrence) getDailyOccurrences(startDate, endDate time.Time) []time.Time {
	var occurrences []time.Time
	current := startDate.Truncate(24 * time.Hour)
	interval := time.Duration(r.IntervalDays) * 24 * time.Hour

	for !current.After(endDate) {
		if !current.Before(startDate) {
			occurrences = append(occurrences, current)
		}
		current = current.Add(interval)
	}
	return occurrences
}

func (r Recurrence) getMonthlyOccurrences(startDate, endDate time.Time) []time.Time {
	var occurrences []time.Time
	current := startDate
	day := r.DayOfMonth

	for !current.After(endDate) {
		targetDay := day
		if targetDay > daysInMonth(current.Year(), time.Month(current.Month())) {
			targetDay = daysInMonth(current.Year(), time.Month(current.Month()))
		}

		occurrence := time.Date(current.Year(), current.Month(), targetDay, 0, 0, 0, 0, time.UTC)
		if !occurrence.Before(startDate) && !occurrence.After(endDate) {
			occurrences = append(occurrences, occurrence)
		}

		current = current.AddDate(0, 1, 0)
	}
	return occurrences
}

func (r Recurrence) getSpecificDateOccurrences(startDate, endDate time.Time) []time.Time {
	var occurrences []time.Time

	for _, dateStr := range r.SpecificDates {
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}

		if !date.Before(startDate) && !date.After(endDate) {
			occurrences = append(occurrences, date)
		}
	}
	return occurrences
}

func (r Recurrence) getEvenOddOccurrences(startDate, endDate time.Time) []time.Time {
	var occurrences []time.Time
	current := startDate.Truncate(24 * time.Hour)

	for !current.After(endDate) {
		day := current.Day()
		isEven := day%2 == 0
		isMatch := (r.OddEven == OddEvenEven && isEven) || (r.OddEven == OddEvenOdd && !isEven)

		if isMatch && !current.Before(startDate) {
			occurrences = append(occurrences, current)
		}
		current = current.AddDate(0, 0, 1)
	}
	return occurrences
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
