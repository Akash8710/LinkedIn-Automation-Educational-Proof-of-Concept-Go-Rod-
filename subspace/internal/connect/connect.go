package connect

import "github.com/go-rod/rod"

func SendConnection(page *rod.Page, profileURL string) error {
	page.MustNavigate(profileURL)
	page.MustElementR("button", "Connect").MustClick()
	return nil
}
