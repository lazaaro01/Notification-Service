package http

import (
	"encoding/json"
	"net/http"
	"time"

	"notification-service/internal/notification"
	"notification-service/internal/storage"
)

type Handler struct {
	queue *notification.Queue
	store *storage.MemoryStorage
}

func NewHandler(queue *notification.Queue, store *storage.MemoryStorage) *Handler {
	return &Handler{
		queue: queue,
		store: store,
	}
}

func (h *Handler) CreateNotification(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Type    string `json:"type"`
		To      string `json:"to"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	n := notification.Notification{
		ID:        generateID(),
		Type:      input.Type,
		To:        input.To,
		Message:   input.Message,
		Status:    notification.StatusPending,
		CreatedAt: time.Now(),
	}

	h.store.Save(n)
	h.queue.Enqueue(n)

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(n)
}

func (h *Handler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(h.store.GetAll())
}