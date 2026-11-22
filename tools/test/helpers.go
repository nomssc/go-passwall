package test

import (
	"strconv"
	"strings"
	"time"
)

func toLatency(raw string) (int, time.Duration) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return -1, -1
	}

	splitted := strings.SplitN(trimmed, ":", 2)
	if len(splitted) != 2 {
		return -1, -1
	}

	code, err := strconv.Atoi(splitted[0])
	if err != nil {
		return -1, -1
	}

	latency, err := strconv.ParseFloat(splitted[1], 64)
	if err != nil {
		return -1, -1
	}

	return code, time.Duration(latency * float64(time.Second))
}
