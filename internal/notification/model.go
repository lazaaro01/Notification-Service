package notification

import "time"

type Status string


const (
	StatusPending  = "Pending"
	StatusSent     = "Sent"
	StatusFailed   = "Failed"
)

type Notification struct {
	ID        string
	Type      string
	To        string
	Message   string
	Status    Status
	CreatedAt time.Time
}