package model

import "time"

type PointHistory struct {
	HistoryID       string    `json:"historyId"`
	UserID          string    `json:"userId"`
	Type            string    `json:"type"` // "add", "use", or "cancel"
	Amount          int       `json:"amount"`
	Reason          string    `json:"reason"`
	CancelHistoryID *string   `json:"cancelHistoryId"` // set on "use" records when cancelled; nil otherwise
	CreatedAt       time.Time `json:"createdAt"`
	ExpiresAt       *time.Time `json:"expiresAt"` // set on "add" records when an expiry is given; nil means no expiry
}
