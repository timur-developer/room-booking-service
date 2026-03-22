package model

import "time"

type Room struct {
	ID          string
	Name        string
	Description *string
	Capacity    *int
	CreatedAt   time.Time
}

type Schedule struct {
	ID         string
	RoomID     string
	DaysOfWeek []int
	StartTime  string
	EndTime    string
	CreatedAt  time.Time
}

type Slot struct {
	ID         string
	RoomID     string
	ScheduleID string
	Start      time.Time
	End        time.Time
}
