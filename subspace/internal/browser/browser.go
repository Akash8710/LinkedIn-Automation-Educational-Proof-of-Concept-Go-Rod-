package browser

import (
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

// NewBrowser initializes and returns a Rod browser instance
func NewBrowser() *rod.Browser {
	url := launcher.New().
		Headless(false). // Show browser
		MustLaunch()

	browser := rod.New().ControlURL(url).MustConnect()
	return browser
}
