package stealth

import "time"

func WithinBusinessHours() bool {
	h := time.Now().Hour()
	return h >= 9 && h <= 18
}
