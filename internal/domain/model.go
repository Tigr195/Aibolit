package domain

import "time"

type Schedule struct {
	ID             int64
	UserID         string
	Medicine       string
	FrequencyHours int
	DurationDays   int
	CreatedAt      time.Time
}

type Taking struct {
	ScheduleID int64  `json:"schedule_id"`
	Medicine   string `json:"medicine"`
	Time       string `json:"time"`
}
