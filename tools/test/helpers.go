package test

import (
	"strconv"
	"strings"
	"time"
)

func toLatency(s string) (int, time.Duration, bool) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return 0, 0, false
	}

	splitted := strings.SplitN(trimmed, ":", 2)
	if len(splitted) != 2 {
		return 0, 0, false
	}

	code, err := strconv.Atoi(splitted[0])
	if err != nil {
		return 0, 0, false
	}

	latency, err := strconv.ParseFloat(splitted[1], 64)
	if err != nil {
		return 0, 0, false
	}

	return code, time.Duration(latency * float64(time.Second)), true
}
