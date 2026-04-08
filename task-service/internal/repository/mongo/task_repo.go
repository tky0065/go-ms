package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tky0065/go-ms-task-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-task-service/internal/errors"
)

// taskDocument is the MongoDB representation of a Task.
// We separate it from the domain to avoid coupling domain ↔ DB tags.
type taskDocument struct {
	ID          string        `bson:"_id"`
	ProjectID   string        `bson:"project_id"`
	AssigneeID  string        `bson:"assignee_id"`
	Title       string        `bson:"title"`
	Description string        `bson:"description"`
	Status      string        `bson:"status"`
	Priority    string        `bson:"priority"`
	Deadline    *time.Time    `bson:"deadline,omitempty"`
	CreatedAt   time.Time     `bson:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at"`
}

type taskRepository struct {
	col *mongo.Collection
}

// New returns a MongoDB-backed TaskRepository.
func New(db *mongo.Database) *taskRepository {
	col := db.Collection("tasks")

	// Ensure indexes for common queries
	_, _ = col.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
		{Keys: bson.D{{Key: "assignee_id", Value: 1}}},
	})

	return &taskRepository{col: col}
}

func (r *taskRepository) Create(ctx context.Context, task *domain.Task) error {
	_, err := r.col.InsertOne(ctx, toDocument(task))
	return err
}

func (r *taskRepository) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	var doc taskDocument
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return toDomain(&doc), nil
}

func (r *taskRepository) ListByProject(ctx context.Context, projectID string) ([]*domain.Task, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.col.Find(ctx, bson.M{"project_id": projectID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tasks []*domain.Task
	for cursor.Next(ctx) {
		var doc taskDocument
		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}
		tasks = append(tasks, toDomain(&doc))
	}
	return tasks, cursor.Err()
}

func (r *taskRepository) Update(ctx context.Context, task *domain.Task) error {
	filter := bson.M{"_id": task.ID}
	update := bson.M{"$set": bson.M{
		"title":       task.Title,
		"description": task.Description,
		"status":      string(task.Status),
		"priority":    string(task.Priority),
		"assignee_id": task.AssigneeID,
		"deadline":    task.Deadline,
		"updated_at":  time.Now(),
	}}
	res, err := r.col.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

func (r *taskRepository) Delete(ctx context.Context, id string) error {
	res, err := r.col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

// ─── Mappers ──────────────────────────────────────────────────

func toDocument(t *domain.Task) taskDocument {
	return taskDocument{
		ID:          t.ID,
		ProjectID:   t.ProjectID,
		AssigneeID:  t.AssigneeID,
		Title:       t.Title,
		Description: t.Description,
		Status:      string(t.Status),
		Priority:    string(t.Priority),
		Deadline:    t.Deadline,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func toDomain(doc *taskDocument) *domain.Task {
	return &domain.Task{
		ID:          doc.ID,
		ProjectID:   doc.ProjectID,
		AssigneeID:  doc.AssigneeID,
		Title:       doc.Title,
		Description: doc.Description,
		Status:      domain.TaskStatus(doc.Status),
		Priority:    domain.TaskPriority(doc.Priority),
		Deadline:    doc.Deadline,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}
}
