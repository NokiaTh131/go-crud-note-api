package note_handler

import (
	"notes-api/internal/adapter/handler/note/dto"
	"notes-api/internal/core/domain"
	"notes-api/internal/core/service"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type NoteHandler struct {
	noteService *service.NoteService
}

func NewNoteHandler(noteService *service.NoteService) *NoteHandler {
	return &NoteHandler{noteService: noteService}
}

var validate = validator.New()

func (n *NoteHandler) CreateNote(c *fiber.Ctx) error {
	var note dto.CreateNoteInput
	if err := c.BodyParser(&note); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "invalid request body",
		})
	}
	userID := c.Locals("user_id").(float64)
	if err := validate.Struct(&note); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	newNote := domain.Note{
		Title:   note.Title,
		Content: note.Content,
		UserID:  uint(userID),
	}

	if err := n.noteService.CreateNote(&newNote); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed to create note",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "note created successfully",
	})
}

func (n *NoteHandler) DeleteNote(c *fiber.Ctx) error {
	id := c.Params("id")
	id_string, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "invalid request body",
		})
	}
	userID := c.Locals("user_id").(float64)
	if err := n.noteService.DeleteNote(uint(id_string), uint(userID)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed to delete note",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "note deleted successfully",
	})
}

func (n *NoteHandler) GetNotesByUserID(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)
	notes, err := n.noteService.GetNotesByUserID(uint(userID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed to delete note",
		})
	}
	notesResponses := make([]dto.GetNotesResponse, 0, len(notes))
	for _, note := range notes {
		notesResponses = append(notesResponses, dto.GetNotesResponse{
			ID:        note.ID,
			Title:     note.Title,
			Content:   note.Content,
			CreatedAt: note.CreatedAt,
			UpdatedAt: note.UpdatedAt,
		})
	}

	return c.Status(fiber.StatusOK).JSON(notesResponses)
}

func (n *NoteHandler) GetNote(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)
	id := c.Params("id")
	id_string, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "invalid request body",
		})
	}
	note, err := n.noteService.GetNoteByID(uint(id_string), uint(userID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed to get note",
		})
	}
	noteResponse := dto.GetNotesResponse{
		ID:        note.ID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(noteResponse)
}

func (n *NoteHandler) UpdateNote(c *fiber.Ctx) error {
	id := c.Params("id")
	id_string, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "invalid request body",
		})
	}
	userID := c.Locals("user_id").(float64)
	existNote, err := n.noteService.GetNoteByID(uint(id_string), uint(userID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed to get note",
		})
	}
	var req dto.UpdateNoteInput
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "invalid request body",
		})
	}
	if err := validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	existNote.Title = req.Title
	existNote.Content = req.Content
	if err := n.noteService.UpdateNote(existNote, uint(userID)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed to update note",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "note updated successfully",
	})
}
