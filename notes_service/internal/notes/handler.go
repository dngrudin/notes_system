package notes

import (
	"log/slog"
	"net/http"

	"github.com/dngrudin/notes_system/notes_service/internal/server"
	"github.com/dngrudin/notes_system/notes_service/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Handler interface {
	Register(router *chi.Mux)
}

type handler struct {
	service   Service
	validator *validator.Validate
}

func NewHandler(service Service) Handler {
	return &handler{service: service, validator: validator.New()}
}

func (h *handler) Register(router *chi.Mux) {
	router.Route("/api/notes", func(r chi.Router) {
		r.Get("/", h.getNotesList)
		r.Post("/", h.createNote)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.getNote)
			r.Put("/", h.updateNote)
			r.Delete("/", h.deleteNote)
		})
	})
}

func (h *handler) createNote(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "createNote"))

	userId, ok := server.GetUserID(r)
	if !ok {
		log.Error("Invalid user id")
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid user id"))
		return
	}

	req := &CreateNoteRequestDto{}
	if err := render.Bind(r, req); err != nil {
		log.Error("Invalid request body", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid request body"))
		return
	}

	if err := h.validator.Struct(req); err != nil {
		log.Error("Invalid note parameters", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid note parameters"))
		return
	}

	id, err := uuid.Parse(req.ID)
	if err != nil {
		log.Error("Note id is invalid", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Note id is invalid"))
		return
	}

	err = h.service.CreateNote(r.Context(), userId, &Note{ID: id, Title: req.Title, Text: req.Text})
	if err != nil {
		render.Render(w, r, WrapErrorResponse(err))
	}
}

func (h *handler) getNotesList(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "getNotesList"))

	userId, ok := server.GetUserID(r)
	if !ok {
		log.Error("Invalid user id")
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid user id"))
		return
	}

	notes, err := h.service.GetNotes(r.Context(), userId)
	if err != nil {
		render.Render(w, r, WrapErrorResponse(err))
		return
	}

	notesList := []render.Renderer{}
	for _, note := range notes {
		nr := &NoteResponseDto{ID: note.ID, Title: note.Title, Text: note.Text}
		notesList = append(notesList, nr)
	}

	render.RenderList(w, r, notesList)
}

func (h *handler) getNote(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "getNote"))

	userId, ok := server.GetUserID(r)
	if !ok {
		log.Error("Invalid user id")
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid user id"))
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		log.Error("Note id is invalid", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Note id is invalid"))
		return
	}

	note, err := h.service.GetNoteByID(r.Context(), userId, id)
	if err != nil {
		render.Render(w, r, WrapErrorResponse(err))
		return
	}

	response := &NoteResponseDto{ID: note.ID, Title: note.Title, Text: note.Text}

	render.Render(w, r, response)
}

func (h *handler) updateNote(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "updateNote"))

	userId, ok := server.GetUserID(r)
	if !ok {
		log.Error("Invalid user id")
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid user id"))
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		log.Error("Note id is invalid", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Note id is invalid"))
		return
	}

	req := &UpdateNoteRequestDto{}
	if err := render.Bind(r, req); err != nil {
		log.Error("Invalid request body", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid request body"))
		return
	}

	if err := h.validator.Struct(req); err != nil {
		log.Error("Invalid field", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid field"))
		return
	}

	err = h.service.UpdateNote(r.Context(), userId, &Note{ID: id, Title: req.Title, Text: req.Text})
	if err != nil {
		render.Render(w, r, WrapErrorResponse(err))
	}
}

func (h *handler) deleteNote(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "deleteNote"))

	userId, ok := server.GetUserID(r)
	if !ok {
		log.Error("Invalid user id")
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid user id"))
		return
	}

	idParam := chi.URLParam(r, "id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		log.Error("Note id is invalid", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Note id is invalid"))
		return
	}

	err = h.service.DeleteNoteByID(r.Context(), userId, id)
	if err != nil {
		render.Render(w, r, WrapErrorResponse(err))
	}
}
