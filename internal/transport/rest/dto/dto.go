package dto

import (
	"encoding/json"
	"time"
)

type ErrorDto struct {
	Text string
	Time time.Time
}

func (e *ErrorDto) ToJson() string {
	b, err := json.Marshal(e)
	if err != nil {
		panic(err)
	}
	return string(b)
}
