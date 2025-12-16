package auth

import (
	"log"
	"os"

	"subspace/internal/stealth"

	"github.com/go-rod/rod"
)

func SimulateLogin(page *rod.Page) {
	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	page.MustNavigate("https://www.linkedin.com/login")
	page.MustWaitLoad()

	emailEl := page.MustElement(`#username`)
	passEl := page.MustElement(`#password`)

	stealth.TypeLikeHuman(page, emailEl, email)
	stealth.TypeLikeHuman(page, passEl, password)

	state := DetectLoginState(page)
	if state != StateReady {
		log.Println("Login blocked (CAPTCHA / 2FA detected). Stopping safely.")
		return
	}

	log.Println("Typing simulation completed (educational mode — no submit).")
}
