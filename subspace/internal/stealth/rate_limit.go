package stealth

import "time"

type RateLimiter struct {
	LastAction time.Time
	Interval   time.Duration
}

func (r *RateLimiter) Allow() bool {
	if time.Since(r.LastAction) > r.Interval {
		r.LastAction = time.Now()
		return true
	}
	return false
}
