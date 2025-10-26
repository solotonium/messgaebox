package repo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/solotonium/messagebox/internal/constant"
	"github.com/solotonium/messagebox/internal/model"
	"google.golang.org/api/iterator"
)

type Filters struct {
	Tag       string
	CreatedBy string
	State     string
	Limit     int
	Offset    int
}

// Repository implementation using Firestore
type Repository struct {
	client            *firestore.Client
	messageCollection string
	logger            *slog.Logger
}

func New(client *firestore.Client) *Repository {
	return &Repository{
		client:            client,
		messageCollection: "Message",
		logger:            slog.Default().With("component", "messagebox_repository"),
	}
}

// Message CRUD Operations

// Create creates a new Message document
func (r *Repository) Create(ctx context.Context, m *model.Message) error {
	// Generate ID if not provided
	if m.ID == "" {
		docRef := r.client.Collection(r.messageCollection).NewDoc()
		m.ID = docRef.ID
	}

	m.CreatedAt = time.Now()

	_, err := r.client.Collection(r.messageCollection).Doc(m.ID).Set(ctx, m)
	if err != nil {
		return fmt.Errorf("failed to create Message: %v", err)
	}

	return nil
}

// GetByID retrieves a Message by its ID
func (r *Repository) GetByID(ctx context.Context, id string) (*model.Message, error) {
	if id == "" {
		return nil, errors.New("message ID cannot be empty")
	}

	doc, err := r.client.Collection(r.messageCollection).Doc(id).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get Message: %v", err)
	}

	var m model.Message
	if err := doc.DataTo(&m); err != nil {
		return nil, fmt.Errorf("failed to parse Message: %v", err)
	}

	m.ID = doc.Ref.ID
	return &m, nil
}

// Update updates an existing Message document
func (r *Repository) Update(ctx context.Context, m *model.Message) error {
	if m.ID == "" {
		return errors.New("message ID cannot be empty for update")
	}

	m.LastUpdatedAt = time.Now()

	_, err := r.client.Collection(r.messageCollection).Doc(m.ID).Set(ctx, m)
	if err != nil {
		return fmt.Errorf("failed to update Message: %v", err)
	}

	return nil
}

// Delete soft-deletes a Message by setting its state to archived
func (r *Repository) Delete(ctx context.Context, id string, deletedBy string) error {
	if id == "" {
		return errors.New("message ID cannot be empty")
	}

	updates := []firestore.Update{
		{Path: "state", Value: constants.MessageStateArchived},
		{Path: "last_updated_at", Value: time.Now()},
	}

	if deletedBy != "" {
		updates = append(updates, firestore.Update{Path: "last_updated_by", Value: deletedBy})
	}

	_, err := r.client.Collection(r.messageCollection).Doc(id).Update(ctx, updates)
	if err != nil {
		return fmt.Errorf("failed to soft delete Message: %v", err)
	}

	return nil
}

// List retrieves Message based on filters
func (r *Repository) List(ctx context.Context, filters Filters) ([]*model.Message, error) {
	query := r.client.Collection(r.messageCollection).Query

	// Apply filters
	if filters.Tag != "" {
		query = query.Where("Tag", "==", filters.Tag)
	}
	if filters.State != "" {
		query = query.Where("State", "==", filters.State)
	}
	if filters.CreatedBy != "" {
		query = query.Where("CreatedBy", "==", filters.CreatedBy)
	}

	// Apply pagination
	if filters.Limit > 0 {
		query = query.Limit(filters.Limit)
	}
	if filters.Offset > 0 {
		query = query.Offset(filters.Offset)
	}

	// Order by last updated (most recent first)
	query = query.OrderBy("LastUpdatedAt", firestore.Desc)

	iter := query.Documents(ctx)
	defer iter.Stop()

	var messages []*model.Message
	for {
		doc, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			r.logger.ErrorContext(ctx, "Failed to iterate Message", "error", err)
			return nil, fmt.Errorf("failed to iterate Message: %v", err)
		}

		var message model.Message
		if err := doc.DataTo(&message); err != nil {
			r.logger.ErrorContext(ctx, "Failed to parse Message document", "docID", doc.Ref.ID, "error", err)
			return nil, fmt.Errorf("failed to parse Message: %v", err)
		}

		message.ID = doc.Ref.ID
		messages = append(messages, &message)
	}

	r.logger.DebugContext(ctx, "Message listed successfully", "count", len(messages))
	return messages, nil
}

// GetByTag retrieves all Messages by a specific tag
func (r *Repository) GetByTag(ctx context.Context, tag string) ([]*model.Message, error) {
	filters := Filters{
		Tag:   tag,
		Limit: 100, // Default limit
	}
	return r.List(ctx, filters)
}
