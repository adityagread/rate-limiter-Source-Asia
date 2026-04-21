package models

type Request struct {
	UserID  string `json:"user_id"`
	Payload string `json:"payload"`
}
