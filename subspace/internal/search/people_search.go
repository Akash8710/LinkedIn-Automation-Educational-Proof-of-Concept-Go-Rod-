package search

import (
	"log"

	"github.com/go-rod/rod"
)

func ReadOnlyPeopleSearch(page *rod.Page, query string) {
	searchURL := "https://www.linkedin.com/search/results/people/?keywords=" + query

	page.MustNavigate(searchURL)
	page.MustWaitLoad()

	profiles := page.MustElements("a.app-aware-link")

	for i, p := range profiles {
		if i > 5 {
			break
		}
		log.Println("Found profile:", p.MustProperty("href"))
	}

	log.Println("Read-only search completed")
}
