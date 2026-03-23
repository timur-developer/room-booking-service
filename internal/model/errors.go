package model

import "errors"

var (
	ErrUserNotFound          = errors.New("user not found")
	ErrRoomNotFound          = errors.New("room not found")
	ErrSlotNotFound          = errors.New("slot not found")
	ErrBookingNotFound       = errors.New("booking not found")
	ErrScheduleExists        = errors.New("schedule already exists")
	ErrSlotGenerationTimeout = errors.New("slot generation timeout")
)
