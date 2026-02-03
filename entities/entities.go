package entities

import "time"

type Booking struct {
	ID           int       `json:"id" gorm:"primaryKey"`
	UserID       int       `json:"user_id" gorm:"not null"`
	HotelID      int       `json:"hotel_id" gorm:"not null"`
	RoomID       int       `json:"room_id" gorm:"not null"`
	GuestsCount  int       `json:"guests_count" gorm:"not null"`
	CancelReason string    `json:"cancel_reason"`
	Status       string    `json:"status" gorm:"not null;type:status;default:'pending'"`
	DateFrom     time.Time `json:"date_from" gorm:"not null;type:timestamp"`
	DateTo       time.Time `json:"date_to"  gorm:"not null;type:timestamp"`
	CreatedAt    time.Time
}
