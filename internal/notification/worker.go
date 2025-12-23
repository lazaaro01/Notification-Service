package notification

import (
	"fmt"
	"time"
)

type Worker struct {
	queue *Queue
}

func NewWorker(queue *Queue) *Worker {
	return &Worker{queue: queue}
}

func (w *Worker) Start() {
	go func() {
		for n := range w.queue.Dequeue() {
			w.process(n)
		}
	}()
}

func (w *Worker) process(n Notification) {
	fmt.Printf("Enviando notificação para %s (%s)\n", n.To, n.Type)
	time.Sleep(2 * time.Second)
	fmt.Printf("Notificação enviada para %s\n", n.To)
}