package auth

import "github.com/go-rod/rod"

func DetectLoginState(page *rod.Page) LoginState {
	captchaSelectors := []string{
		"iframe[src*='captcha']",
		"div[id*='captcha']",
	}

	for _, sel := range captchaSelectors {
		if ok, _, _ := page.Has(sel); ok {
			return StateCaptcha
		}
	}

	twoFASelectors := []string{
		"input[name='pin']",
		"input[id*='otp']",
	}

	for _, sel := range twoFASelectors {
		if ok, _, _ := page.Has(sel); ok {
			return StateTwoFA
		}
	}

	if ok, _, _ := page.Has("div.challenge-dialog"); ok {
		return StateBlocked
	}

	return StateReady
}
