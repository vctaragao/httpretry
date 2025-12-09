package httpretry

import "time"

type Backoff struct {
	Delay     int
	MaxDelay  int
	Multipler float32
}

func (b Backoff) backoff(attempt int, currentBackoffTime int) int {
	if attempt > 0 {
		currentBackoffTime = int(float32(currentBackoffTime) * b.Multipler)
		if float32(currentBackoffTime) > float32(b.MaxDelay) {
			currentBackoffTime = b.MaxDelay
		}
	}

	time.Sleep(time.Duration(currentBackoffTime) * time.Millisecond)

	return currentBackoffTime
}
