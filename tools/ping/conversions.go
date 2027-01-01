package ping

import (
	"math"
	"strconv"
	"strings"
	"time"
)

func parse(raw string) (int, time.Duration, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, 0, false
	}

	splitted := strings.SplitN(trimmed, ":", 2)
	if len(splitted) != 2 {
		return 0, 0, false
	}

	code, err := strconv.Atoi(strings.TrimSpace(splitted[0]))
	if err != nil || code < 0 {
		return 0, 0, false
	}

	delay, err := strconv.ParseFloat(strings.TrimSpace(splitted[1]), 64)
	if err != nil || (delay < 0 || math.IsNaN(delay) || math.IsInf(delay, 0)) {
		return 0, 0, false
	}

	return code, time.Duration(delay * float64(time.Second)), true
}
