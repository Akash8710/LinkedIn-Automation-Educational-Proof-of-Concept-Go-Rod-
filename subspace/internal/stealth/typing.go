package stealth

import (
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

func TypeLikeHuman(page *rod.Page, el *rod.Element, text string) {
	el.MustFocus()

	for _, r := range text {
		page.Keyboard.Type(input.Key(r))
		time.Sleep(time.Duration(60+rng.Intn(120)) * time.Millisecond)
	}
}
