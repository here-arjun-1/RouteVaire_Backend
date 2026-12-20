package worker

import (
	"math/rand/v2"
	"time"
)

func NextRetryTime(attempt int, baseInterval, maxInterval time.Duration) time.Time {
	if attempt < 1 {
		attempt = 1
	}
	delay := baseInterval
	for i := 1; i < attempt && delay < maxInterval; i++ {
		if delay > maxInterval/2 {
			delay = maxInterval
			break
		}
		delay *= 2
	}
	if delay > maxInterval {
		delay = maxInterval
	}

	jitterRange := float64(delay) * 0.2
	jitter := time.Duration((rand.Float64()*2 - 1) * jitterRange)
	delay += jitter
	if delay < time.Second {
		delay = time.Second
	}
	return time.Now().Add(delay)
}
