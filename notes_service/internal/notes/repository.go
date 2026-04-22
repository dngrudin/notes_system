package notes

import (
	"log/slog"
	"time"

	"github.com/dngrudin/notes_system/notes_service/pkg/database/mongodb"
	"github.com/dngrudin/notes_system/notes_service/pkg/logger"

	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/google/uuid"
)

type mongoNoteFields struct {
	ID     uuid.UUID `bson:"_id"`
	UserID uuid.UUID `bson:"userId"`
	Title  string    `bson:"title"`
	Text   string    `bson:"text"`
}

type Repository interface {
	GetNotes(ctx context.Context, userID uuid.UUID) ([]Note, error)
	GetNoteByID(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Note, error)
	CreateNote(ctx context.Context, userId uuid.UUID, note *Note) (bool, error)
	UpdateNote(ctx context.Context, userId uuid.UUID, note *Note) (bool, error)
	DeleteNoteByID(ctx context.Context, userId uuid.UUID, id uuid.UUID) (bool, error)
}

type repository struct {
	db *mongodb.MongoDB
}

func NewRepository(db *mongodb.MongoDB) Repository {
	return &repository{db: db}
}

func (r *repository) GetNotes(ctx context.Context, userId uuid.UUID) ([]Note, error) {
	log := slog.Default().With(slog.String("repository", "GetNotes"), logger.UUID("user", userId))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	var notes []Note

	collection := r.db.GetCollection("notes")

	var cur *mongo.Cursor
	cur, err := collection.Find(ctx, bson.M{"userId": userId})
	if err != nil {
		log.Error("Find notes error", logger.Err(err))
		return nil, err
	}
	defer cur.Close(ctx)

	for cur.Next(ctx) {
		var elem mongoNoteFields
		err = cur.Decode(&elem)
		if err != nil {
			log.Error("Decode note error", logger.Err(err))
			return nil, err
		}

		notes = append(notes, Note{ID: elem.ID, Title: elem.Title, Text: elem.Text})
	}

	if err = cur.Err(); err != nil {
		log.Error("Decode note error", logger.Err(err))
	}

	if err != nil {
		return nil, err
	}

	return notes, nil
}

func (r *repository) GetNoteByID(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Note, error) {
	log := slog.Default().With(slog.String("repository", "GetNoteByID"), logger.UUID("user", userId))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	collection := r.db.GetCollection("notes")

	var elem mongoNoteFields
	err := collection.FindOne(ctx, bson.M{"_id": id, "userId": userId}).
		Decode(&elem)

	if err != nil {
		log.Error("Find note error", logger.Err(err))
		return nil, err
	}

	note := &Note{ID: elem.ID, Title: elem.Title, Text: elem.Text}

	if err != nil {
		return nil, err
	}

	return note, nil
}

func (r *repository) CreateNote(ctx context.Context, userId uuid.UUID, note *Note) (bool, error) {
	log := slog.Default().With(slog.String("repository", "CreateNote"), logger.UUID("user", userId))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	exist := false

	collection := r.db.GetCollection("notes")
	_, err := collection.InsertOne(ctx, mongoNoteFields{ID: note.ID, UserID: userId, Title: note.Title, Text: note.Text})
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			exist = true
			err = nil
		} else {
			log.Error("Insert note error", logger.Err(err))
		}
	}

	return exist, err
}

func (r *repository) UpdateNote(ctx context.Context, userId uuid.UUID, note *Note) (bool, error) {
	log := slog.Default().With(slog.String("repository", "UpdateNote"), logger.UUID("user", userId))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	updated := false

	collection := r.db.GetCollection("notes")

	var updateResult *mongo.UpdateResult
	updateResult, err := collection.UpdateOne(ctx, bson.M{"_id": note.ID, "userId": userId}, bson.M{"$set": bson.M{"title": note.Title, "text": note.Text}})
	if err != nil {
		log.Error("Update note error", logger.Err(err))
		return updated, err
	}

	if updateResult.MatchedCount > 0 {
		updated = true
	}

	return updated, nil
}

func (r *repository) DeleteNoteByID(ctx context.Context, userId uuid.UUID, id uuid.UUID) (bool, error) {
	log := slog.Default().With(slog.String("repository", "DeleteNoteByID"), logger.UUID("user", userId))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	deleted := false

	collection := r.db.GetCollection("notes")

	var deleteResult *mongo.DeleteResult
	deleteResult, err := collection.DeleteMany(ctx, bson.M{"_id": id, "userId": userId})
	if err != nil {
		log.Error("Delete note error", logger.Err(err))
		return deleted, err
	}

	if deleteResult.DeletedCount > 0 {
		deleted = true
	}

	return deleted, nil
}
