package service

import (
	"notes-api/internal/core/domain"
	"notes-api/internal/core/port"
)

type NoteService struct {
	repo port.NoteRepository
}

func NewNoteService(repo port.NoteRepository) *NoteService {
	return &NoteService{repo: repo}
}

func (s *NoteService) CreateNote(note *domain.Note) error {
	return s.repo.CreateNote(note)
}

//	func (s *NoteService) GetNoteByID(id uint) (*domain.Note, error) {
//		return s.repo.GetNoteByID(id)
//	}
//
//	func (s *NoteService) GetNotesByUserID(id uint) ([]domain.Note, error) {
//		return s.repo.GetNotesByUserID(id)
//	}
//
//	func (s *NoteService) UpdateNote(note *domain.Note) error {
//		return s.repo.UpdateNote(note)
//	}
func (s *NoteService) DeleteNote(id uint, userID uint) error {
	return s.repo.DeleteNoteByID(id, userID)
}
