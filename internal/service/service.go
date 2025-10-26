package service

import (
	"context"
	"fmt"
	"log/slog"

	"cloud.google.com/go/firestore"
	"github.com/solotonium/messagebox/internal/constant"
	"github.com/solotonium/messagebox/internal/model"
	"github.com/solotonium/messagebox/internal/repo"
)

// Service provides business logic for Message operations with audit trail
type Service struct {
	db     *repo.Repository
	logger *slog.Logger
}

func New(client *firestore.Client) *Service {
	return &Service{
		db:     repo.New(client),
		logger: slog.Default().With("component", "messagebox_service"),
	}
}

// handleError logs and records metrics for errors
func (s *Service) handleError(ctx context.Context, operation string, err error) error {
	s.logger.ErrorContext(ctx, fmt.Sprintf("Failed to %s", operation), "error", err)
	return fmt.Errorf("failed to %s: %w", operation, err)
}

// CreateMessage creates a new Message with audit trail
func (s *Service) CreateMessage(ctx context.Context, m *model.Message, createdBy string) error {
	s.logger.InfoContext(ctx, "Creating new Message", "tag", m.Tag, "createdBy", createdBy)

	// Set creator and timestamps
	m.CreatedBy = createdBy
	m.State = constants.MessageStateActive

	// Create Message
	if err := s.db.Create(ctx, m); err != nil {
		s.logger.ErrorContext(ctx, "Failed to create Message", "tag", m.Tag, "error", err)
		return s.handleError(ctx, "CreateMessage", err)
	}

	s.logger.InfoContext(ctx, "Message created successfully", "id", m.ID)
	return nil
}

// GetMessage retrieves a Message by ID
func (s *Service) GetMessage(ctx context.Context, id string) (*model.Message, error) {
	s.logger.InfoContext(ctx, "Retrieving Message", "id", id)

	message, err := s.db.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return message, nil
}

// UpdateMessage updates a Message with audit trail and version management
func (s *Service) UpdateMessage(ctx context.Context, message *model.Message, updatedBy string) error {
	s.logger.InfoContext(ctx, "UpdateMessage", "id", message.ID, "updatedBy", updatedBy)

	dbMessage, err := s.db.GetByID(ctx, message.ID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get Message for update", "id", message.ID, "error", err)
		return fmt.Errorf("failed to get Message for update: %v", err)
	}
	// protect immutable fields
	message.CreatedBy = dbMessage.CreatedBy
	message.CreatedAt = dbMessage.CreatedAt
	message.State = dbMessage.State

	message.LastUpdatedBy = updatedBy

	err = s.db.Update(ctx, message)
	if err != nil {
		s.logger.ErrorContext(ctx, "UpdateMessage", "id", message.ID, "err", err)
		return s.handleError(ctx, "UpdateMessage", err)
	}
	s.logger.InfoContext(ctx, "Message updated successfully", "id", message.ID)
	return nil
}

// DeleteMessage soft-deletes a Message with audit trail
func (s *Service) DeleteMessage(ctx context.Context, id, deletedBy string) error {
	s.logger.InfoContext(ctx, "Deleting Message", "id", id, "deletedBy", deletedBy)

	message, err := s.db.GetByID(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get Message for deletion", "id", id, "error", err)
		return fmt.Errorf("failed to get Message for deletion: %v", err)
	}

	// Soft delete
	if err := s.db.Delete(ctx, id, deletedBy); err != nil {
		return s.handleError(ctx, "DeleteMessage", err)
	}

	s.logger.InfoContext(ctx, "Message soft-deleted successfully", "id", message.ID)
	return nil
}

// ListMessages returns a filtered list of Messages
func (s *Service) ListMessages(ctx context.Context, filters repo.Filters) ([]*model.Message, error) {
	s.logger.InfoContext(ctx, "Listing Messages", "category", filters.Tag, "limit", filters.Limit)
	return s.db.List(ctx, filters)
}

// GetMessagesByTag returns all Messages in a category
func (s *Service) GetMessagesByTag(ctx context.Context, tag string) ([]*model.Message, error) {
	s.logger.InfoContext(ctx, "Getting Messages by category", "tag", tag)
	return s.db.GetByTag(ctx, tag)
}
