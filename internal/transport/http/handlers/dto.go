package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
	IsTemplate  bool              `json:"is_template"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
	IsTemplate  bool              `json:"is_template"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type recurrenceDTO struct {
	Type          string   `json:"type"`
	IntervalDays  int      `json:"interval_days,omitempty"`
	DayOfMonth    int      `json:"day_of_month,omitempty"`
	SpecificDates []string `json:"specific_dates,omitempty"`
	OddEven       string   `json:"odd_even,omitempty"`
}

type generatedTaskDTO struct {
	ID          int64             `json:"id"`
	TemplateID  int64             `json:"template_id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt string            `json:"scheduled_at"`
	CreatedAt   time.Time         `json:"created_at"`
}

type generateTasksQueryDTO struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	dto := taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		IsTemplate:  task.IsTemplate,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	if !task.Recurrence.IsZero() {
		dto.Recurrence = &recurrenceDTO{
			Type:          string(task.Recurrence.Type),
			IntervalDays:  task.Recurrence.IntervalDays,
			DayOfMonth:    task.Recurrence.DayOfMonth,
			SpecificDates: task.Recurrence.SpecificDates,
			OddEven:       string(task.Recurrence.OddEven),
		}
	}

	return dto
}

func newGeneratedTaskDTO(task *taskdomain.GeneratedTask) generatedTaskDTO {
	return generatedTaskDTO{
		ID:          task.ID,
		TemplateID:  task.TemplateID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		ScheduledAt: task.ScheduledAt.Format("2006-01-02"),
		CreatedAt:   task.CreatedAt,
	}
}

func toRecurrenceInput(dto *recurrenceDTO) taskdomain.Recurrence {
	if dto == nil {
		return taskdomain.Recurrence{}
	}

	return taskdomain.Recurrence{
		Type:          taskdomain.RecurrenceType(dto.Type),
		IntervalDays:  dto.IntervalDays,
		DayOfMonth:    dto.DayOfMonth,
		SpecificDates: dto.SpecificDates,
		OddEven:       taskdomain.OddEven(dto.OddEven),
	}
}
