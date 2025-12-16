package main

import (
	"log"

	"subspace/internal/auth"
	"subspace/internal/browser"
	"subspace/internal/search"
)

func main() {
	log.Println("Launching browser...")

	b := browser.NewBrowser()
	page := b.MustPage("https://linkedin.com")
	page.MustWaitLoad()

	auth.SimulateLogin(page)
	search.ReadOnlyPeopleSearch(page, "software engineer india")

	log.Println("Demo completed (educational mode)")
	select {}
}
