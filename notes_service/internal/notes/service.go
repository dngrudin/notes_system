package notes

import (
	"context"

	"github.com/google/uuid"
)

type service struct {
	repository Repository
}

type Service interface {
	CreateNote(ctx context.Context, userID uuid.UUID, note *Note) error
	GetNoteByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*Note, error)
	GetNotes(ctx context.Context, userID uuid.UUID) ([]Note, error)
	DeleteNoteByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
	UpdateNote(ctx context.Context, userID uuid.UUID, note *Note) error
}

func NewService(repository Repository) Service {
	return &service{repository: repository}
}

func (s *service) CreateNote(ctx context.Context, userID uuid.UUID, note *Note) error {
	if exist, err := s.repository.CreateNote(ctx, userID, note); err != nil {
		return InternalError(err, "Error creating note")
	} else if exist {
		return ErrNoteAlreadyExists
	}
	return nil
}

func (s *service) GetNoteByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*Note, error) {
	note, err := s.repository.GetNoteByID(ctx, userID, id)
	if err != nil {
		return nil, InternalError(err, "Error getting note")
	} else if note == nil {
		return nil, ErrNoteNotFound
	}

	return note, nil
}

func (s *service) GetNotes(ctx context.Context, userID uuid.UUID) ([]Note, error) {
	notes, err := s.repository.GetNotes(ctx, userID)
	if err != nil {
		return nil, InternalError(err, "Error getting notes")
	}

	return notes, nil
}

func (s *service) DeleteNoteByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	if deleted, err := s.repository.DeleteNoteByID(ctx, userID, id); err != nil {
		return InternalError(err, "Error deleting note")
	} else if !deleted {
		return ErrNoteNotFound
	}

	return nil
}

func (s *service) UpdateNote(ctx context.Context, userID uuid.UUID, note *Note) error {
	if updated, err := s.repository.UpdateNote(ctx, userID, note); err != nil {
		return InternalError(err, "Error deleting note")
	} else if !updated {
		return ErrNoteNotFound
	}

	return nil
}
