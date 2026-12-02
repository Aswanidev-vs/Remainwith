package models

import "time"

type User struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	Email              string    `json:"email"`
	PasswordHash       string    `json:"-"`
	EmailNotifications bool      `json:"email_notifications"`
	PrivacyVisibility  string    `json:"privacy_visibility"`
	CreatedAt          string    `json:"created_at"`
	UpdatedAt          string    `json:"updated_at"`
}

type Journal struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type Group struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	IsPublic    bool   `json:"is_public"`
	JoinCode    string `json:"join_code,omitempty"`
	OwnerID     int64  `json:"owner_id"`
	CreatedAt   string `json:"created_at"`
}

type Message struct {
	ID         int64  `json:"id"`
	GroupID    *int64 `json:"group_id,omitempty"`
	SenderID   int64  `json:"sender_id"`
	ReceiverID *int64 `json:"receiver_id,omitempty"`
	Body       string `json:"body"`
	Kind       string `json:"kind"`
	CreatedAt  string `json:"created_at"`
}

func NowISO() string { return time.Now().UTC().Format(time.RFC3339Nano) }
