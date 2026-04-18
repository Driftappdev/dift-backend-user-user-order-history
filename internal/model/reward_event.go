package model

import "time"

type RewardEvent struct {
	UserID      string
	OrderID     string
	ServiceType string
	Amount      float64
	RewardPoint int64
	CreatedAt   time.Time
}
