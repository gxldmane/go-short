package dto

import (
	"encoding/json"
	"time"
)

type ErrorDto struct {
	Text string
	Time time.Time
}

func (e *ErrorDto) ToJson() (string, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
