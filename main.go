package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Ad struct {
	Name     string
	Price    string
	Location string
	URL      string
}

func fetchPage(url string) (string, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func fetchNekretnine(page int) ([]Ad, error) {
	url := fmt.Sprintf("https://www.nekretnine.rs/stambeni-objekti/stanovi/izdavanje-prodaja/izdavanje/lista/po-stranici/10/%d/", page)
	html, err := fetchPage(url)
	if err != nil {
		return nil, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	var ads []Ad
	// Probaj različite selektore
	doc.Find("div.offer").Each(func(i int, s *goquery.Selection) {
		ad := parseNekretnineAd(s)
		if ad.Name != "" {
			ads = append(ads, ad)
		}
	})
	// Ako nema, probaj drugi selektor
	if len(ads) == 0 {
		doc.Find("article.property").Each(func(i int, s *goquery.Selection) {
			ad := parseNekretnineAd(s)
			if ad.Name != "" {
				ads = append(ads, ad)
			}
		})
	}
	return ads, nil
}

func parseNekretnineAd(s *goquery.Selection) Ad {
	// Naziv
	name := strings.TrimSpace(s.Find("h2").First().Text())

	// Link
	link, _ := s.Find("a").First().Attr("href")
	if link != "" && !strings.HasPrefix(link, "http") {
		link = "https://www.nekretnine.rs" + link
	}

	// Cena
	price := strings.TrimSpace(s.Find(".price").First().Text())

	// Lokacija
	location := strings.TrimSpace(s.Find(".location").First().Text())

	return Ad{
		Name:     name,
		Price:    price,
		Location: location,
		URL:      link,
	}
}

func main() {
	pages := 1
	if len(os.Args) > 1 {
		if p, err := strconv.Atoi(os.Args[1]); err == nil && p > 0 {
			pages = p
		}
	}

	var allAds []Ad

	for page := 1; page <= pages; page++ {
		fmt.Printf("Fetching page %d\n", page)
		ads, err := fetchNekretnine(page)
		if err != nil {
			log.Printf("Error fetching page %d: %v\n", page, err)
			continue
		}
		fmt.Printf("Found %d ads on page %d\n", len(ads), page)
		allAds = append(allAds, ads...)
		time.Sleep(2 * time.Second)
	}

	fmt.Printf("\n=== Total ads: %d ===\n", len(allAds))
	for i, ad := range allAds {
		fmt.Printf("%d. %s\n   Price: %s\n   Location: %s\n   Link: %s\n\n",
			i+1, ad.Name, ad.Price, ad.Location, ad.URL)
	}
}