package messaging

import "github.com/go-rod/rod"

func SendMessage(page *rod.Page, msg string) error {
	page.MustElement("textarea").MustInput(msg)
	page.MustElementR("button", "Send").MustClick()
	return nil
}
