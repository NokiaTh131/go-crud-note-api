package dto

type UpdateNoteInput struct {
	Title   string `json:"title,omitempty" validate:"omitempty,min=2,max=100"`
	Content string `json:"content,omitempty" validate:"omitempty,min=5"`
}
