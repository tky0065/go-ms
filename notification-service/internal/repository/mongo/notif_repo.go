package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tky0065/go-ms-notification-service/internal/domain"
)

type notifDocument struct {
	ID        string `bson:"_id"`
	TaskID    string `bson:"task_id"`
	ProjectID string `bson:"project_id"`
	EventType string `bson:"event_type"`
	Payload   string `bson:"payload"`
	Status    string `bson:"status"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}

type notifRepository struct {
	col *mongo.Collection
}

// New returns a MongoDB-backed NotificationRepository.
func New(db *mongo.Database) *notifRepository {
	col := db.Collection("notifications")
	_, _ = col.Indexes().CreateMany(context.Background(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "task_id", Value: 1}}},
		{Keys: bson.D{{Key: "status", Value: 1}}},
	})
	return &notifRepository{col: col}
}

func (r *notifRepository) Save(ctx context.Context, n *domain.Notification) error {
	doc := notifDocument{
		ID:        n.ID,
		TaskID:    n.TaskID,
		ProjectID: n.ProjectID,
		EventType: n.EventType,
		Payload:   n.Payload,
		Status:    string(n.Status),
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
	}
	_, err := r.col.InsertOne(ctx, doc)
	return err
}

func (r *notifRepository) UpdateStatus(ctx context.Context, id string, status domain.NotificationStatus) error {
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{
		"status":     string(status),
		"updated_at": time.Now(),
	}}
	res, err := r.col.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("notification not found")
	}
	return nil
}

func (r *notifRepository) ListByTask(ctx context.Context, taskID string) ([]*domain.Notification, error) {
	cursor, err := r.col.Find(ctx, bson.M{"task_id": taskID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var notifications []*domain.Notification
	for cursor.Next(ctx) {
		var doc notifDocument
		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}
		notifications = append(notifications, &domain.Notification{
			ID:        doc.ID,
			TaskID:    doc.TaskID,
			ProjectID: doc.ProjectID,
			EventType: doc.EventType,
			Payload:   doc.Payload,
			Status:    domain.NotificationStatus(doc.Status),
			CreatedAt: doc.CreatedAt,
			UpdatedAt: doc.UpdatedAt,
		})
	}
	return notifications, cursor.Err()
}
