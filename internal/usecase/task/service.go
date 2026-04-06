package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  normalized.Recurrence,
		IsTemplate:  normalized.IsTemplate,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  normalized.Recurrence,
		IsTemplate:  normalized.IsTemplate,
		CreatedAt:   existing.CreatedAt,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) ListTemplates(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.ListTemplates(ctx)
}

func (s *Service) GenerateTasks(ctx context.Context, startDateStr, endDateStr string) ([]taskdomain.GeneratedTask, error) {
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid start_date format (expected YYYY-MM-DD)", ErrInvalidInput)
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid end_date format (expected YYYY-MM-DD)", ErrInvalidInput)
	}

	if endDate.Before(startDate) {
		return nil, fmt.Errorf("%w: end_date must be after start_date", ErrInvalidInput)
	}

	templates, err := s.repo.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}

	var generatedTasks []taskdomain.GeneratedTask
	now := s.now()

	for _, template := range templates {
		if template.Recurrence.IsZero() {
			continue
		}

		occurrences := template.Recurrence.GetOccurrences(startDate, endDate)

		for _, occurrence := range occurrences {
			genTask := &taskdomain.GeneratedTask{
				TemplateID:  template.ID,
				Title:       template.Title,
				Description: template.Description,
				Status:      taskdomain.StatusNew,
				ScheduledAt: occurrence,
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			generatedTasks = append(generatedTasks, *genTask)
		}
	}

	return generatedTasks, nil
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence.Type != taskdomain.RecurrenceTypeNone && !input.IsTemplate {
		return CreateInput{}, fmt.Errorf("%w: recurrence can only be set for template tasks", ErrInvalidInput)
	}

	if input.Recurrence.Type != taskdomain.RecurrenceTypeNone {
		if err := input.Recurrence.Validate(); err != nil {
			return CreateInput{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence.Type != taskdomain.RecurrenceTypeNone && !input.IsTemplate {
		return UpdateInput{}, fmt.Errorf("%w: recurrence can only be set for template tasks", ErrInvalidInput)
	}

	if input.Recurrence.Type != taskdomain.RecurrenceTypeNone {
		if err := input.Recurrence.Validate(); err != nil {
			return UpdateInput{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
	}

	return input, nil
}
