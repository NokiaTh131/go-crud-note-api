package port

import "notes-api/internal/core/domain"

type NoteRepository interface {
	CreateNote(note *domain.Note) error
	GetNotesByUserID(userID uint) ([]domain.Note, error)
	GetNoteByID(id uint, userID uint) (*domain.Note, error)
	UpdateNote(note *domain.Note, userID uint) error
	DeleteNoteByID(id uint, userID uint) error
}
