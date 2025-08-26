package repository

import (
	"notes-api/internal/core/domain"
	"notes-api/internal/core/port"

	"gorm.io/gorm"
)

type NoteGormRepository struct {
	db *gorm.DB
}

func NewNoteGormRepository(db *gorm.DB) port.NoteRepository {
	return &NoteGormRepository{db: db}
}

func (r *NoteGormRepository) CreateNote(note *domain.Note) error {
	return r.db.Create(note).Error
}

func (r *NoteGormRepository) GetNotesByUserID(userID uint) ([]domain.Note, error) {
	var notes []domain.Note
	if err := r.db.Where("user_id = ?", userID).Find(&notes).Error; err != nil {
		return nil, err
	}
	return notes, nil
}

func (r *NoteGormRepository) GetNoteByID(id uint, userID uint) (*domain.Note, error) {
	var note domain.Note
	if err := r.db.Where("user_id = ?", userID).First(&note, id).Error; err != nil {
		return nil, err
	}
	return &note, nil
}

func (r *NoteGormRepository) DeleteNoteByID(id uint, userID uint) error {
	res := r.db.Where("user_id = ?", userID).Unscoped().Delete(&domain.Note{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *NoteGormRepository) UpdateNote(note *domain.Note, userID uint) error {
	return r.db.Model(&note).Where("user_id = ?", userID).Updates(note).Error
}
