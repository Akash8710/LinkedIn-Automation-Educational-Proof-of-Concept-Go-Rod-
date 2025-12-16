package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

func RandomScroll(page *rod.Page) {
	scroll := rand.Intn(600) + 200
	page.MustEval(`window.scrollBy(0, arguments[0])`, scroll)
	time.Sleep(time.Duration(rand.Intn(500)+300) * time.Millisecond)
}
