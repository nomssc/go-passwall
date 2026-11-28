package test

import (
	"math"
	"strconv"
	"strings"
	"time"
)

func toState(raw string) (State, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return State{}, false
	}

	splitted := strings.SplitN(trimmed, ":", 2)
	if len(splitted) != 2 {
		return State{}, false
	}

	code, err := strconv.Atoi(strings.TrimSpace(splitted[0]))
	if err != nil || code < 0 {
		return State{}, false
	}

	delay, err := strconv.ParseFloat(strings.TrimSpace(splitted[1]), 64)
	if err != nil || (delay < 0 || math.IsNaN(delay) || math.IsInf(delay, 0)) {
		return State{}, false
	}

	return State{
		delay: time.Duration(delay * float64(time.Second)),
		code:  code,
	}, true
}
