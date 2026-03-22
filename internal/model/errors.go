package model

import "errors"

var (
	ErrUserNotFound   = errors.New("user not found")
	ErrRoomNotFound   = errors.New("room not found")
	ErrScheduleExists = errors.New("schedule already exists")
)
