package dto

type LoginUserInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password"`
}
