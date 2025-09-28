package game

import (
	"time"
)

type Sport string

const (
	SportSoccer     Sport = "Soccer"
	SportPickleBall Sport = "PickleBall"
)

type Game struct {
	StartTime time.Time `json:"startTime"`
	EndTime   time.Time `json:"endTime"`
	Sport     Sport     `json:"sport"`
}
