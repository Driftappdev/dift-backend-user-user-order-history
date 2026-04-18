package model

import "time"

type OrderHistory struct {
	OrderID     string
	UserID      string
	ServiceType string
	ServiceName string
	Amount      float64
	Currency    string
	Status      string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
