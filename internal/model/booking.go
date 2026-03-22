package model

import "time"

type BookingStatus string

const (
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID             string
	SlotID         string
	UserID         string
	Status         BookingStatus
	ConferenceLink *string
	CreatedAt      time.Time
	CancelledAt    *time.Time
}

type SlotState struct {
	Exists           bool
	StartAt          time.Time
	HasActiveBooking bool
}

type BookingState struct {
	Exists  bool
	Booking Booking
}
