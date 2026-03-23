package model

import "errors"

var (
	ErrUserNotFound           = errors.New("user not found")
	ErrUserEmailAlreadyExists = errors.New("user email already exists")
	ErrRoomNotFound           = errors.New("room not found")
	ErrSlotNotFound           = errors.New("slot not found")
	ErrBookingNotFound        = errors.New("booking not found")
	ErrScheduleExists         = errors.New("schedule already exists")
	ErrSlotGenerationTimeout  = errors.New("slot generation timeout")
)
