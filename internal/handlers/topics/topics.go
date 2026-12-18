package topics

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database"
	"github.com/CVWO/sample-go-app/internal/middleware"
	"github.com/go-chi/chi/v5"
)

type TopicHandler struct {
	DB *database.Database
}

func (h TopicHandler) List(w http.ResponseWriter, r *http.Request) {
	topics, err := dataaccess.ListTopics(h.DB.Conn)
	if err != nil {
		api.ServerError(w, err)
		return
	}
	api.WriteJSON(w, http.StatusOK, topics)
}

func (h TopicHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r.Context())
	if !ok {
		api.WriteError(w, http.StatusUnauthorized, "Not signed in")
		return
	}
	input, ok := readTopic(w, r)
	if !ok {
		return
	}
	topic, err := dataaccess.CreateTopic(r.Context(), h.DB.Conn, user.ID, input.Title, input.Description)
	if err != nil {
		api.ServerError(w, err)
		return
	}
	api.WriteJSON(w, http.StatusCreated, topic)
}

func (h TopicHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, topicID, ok := topicIdentity(w, r)
	if !ok {
		return
	}
	input, ok := readTopic(w, r)
	if !ok {
		return
	}
	topic, err := dataaccess.UpdateTopic(r.Context(), h.DB.Conn, topicID, userID, input.Title, input.Description)
	if errors.Is(err, sql.ErrNoRows) {
		api.WriteError(w, http.StatusNotFound, "Topic not found")
		return
	}
	if err != nil {
		api.ServerError(w, err)
		return
	}
	api.WriteJSON(w, http.StatusOK, topic)
}

func (h TopicHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, topicID, ok := topicIdentity(w, r)
	if !ok {
		return
	}
	err := dataaccess.DeleteTopic(r.Context(), h.DB.Conn, topicID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		api.WriteError(w, http.StatusNotFound, "Topic not found")
		return
	}
	if err != nil {
		api.ServerError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func topicIdentity(w http.ResponseWriter, r *http.Request) (int64, int64, bool) {
	user, ok := middleware.CurrentUser(r.Context())
	if !ok {
		api.WriteError(w, http.StatusUnauthorized, "Not signed in")
		return 0, 0, false
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "topicID"), 10, 64)
	if err != nil || id <= 0 {
		api.WriteError(w, http.StatusBadRequest, "Invalid topic ID")
		return 0, 0, false
	}
	return user.ID, id, true
}

type topicInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func readTopic(w http.ResponseWriter, r *http.Request) (topicInput, bool) {
	var input *topicInput
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		api.WriteError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return topicInput{}, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&input)
	if err == nil && input != nil {
		err = decoder.Decode(new(any))
		if err == io.EOF {
			input.Title = strings.TrimSpace(input.Title)
			input.Description = strings.TrimSpace(input.Description)
			if input.Title != "" && utf8.RuneCountInString(input.Title) <= 200 &&
				input.Description != "" && utf8.RuneCountInString(input.Description) <= 10000 {
				return *input, true
			}
			api.WriteError(w, http.StatusBadRequest, "title must contain 1–200 characters and description 1–10000 characters")
			return topicInput{}, false
		}
	}
	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		api.WriteError(w, http.StatusRequestEntityTooLarge, "request body is too large")
	} else {
		api.WriteError(w, http.StatusBadRequest, "body must contain exactly one topic object with title and description")
	}
	return topicInput{}, false
}

func (h TopicHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    topicID, err := strconv.ParseInt(chi.URLParam(r, "topicID"), 10, 64)
    if err != nil || topicID <= 0 {
        api.WriteError(w, http.StatusBadRequest, "Invalid topic ID")
        return
    }

    topic, err := dataaccess.FindTopicByID(r.Context(), h.DB.Conn, topicID)

    // topic non existent
    if errors.Is(err, sql.ErrNoRows) {
        api.WriteError(w, http.StatusNotFound, "Topic not found")
        return
    }

    if err != nil {
        api.ServerError(w, err)
        return
    }

    api.WriteJSON(w, http.StatusOK, topic)
}
