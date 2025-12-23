package main

import (
	"fmt"
	"net/http"

	httpHandler "notification-service/internal/http"
	"notification-service/internal/notification"
	"notification-service/internal/storage"
)

func main() {
	queue := notification.NewQueue(10)
	worker := notification.NewWorker(queue)
	worker.Start()

	store := storage.NewMemoryStorage()
	handler := httpHandler.NewHandler(queue, store)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	http.HandleFunc("/notifications", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handler.CreateNotification(w, r)
		case http.MethodGet:
			handler.ListNotifications(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Serviço de notificações rodando na porta 8080")
	http.ListenAndServe(":8080", nil)
}