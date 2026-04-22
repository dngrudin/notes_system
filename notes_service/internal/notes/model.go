package notes

import "github.com/google/uuid"

type Note struct {
	ID    uuid.UUID
	Title string
	Text  string
}
