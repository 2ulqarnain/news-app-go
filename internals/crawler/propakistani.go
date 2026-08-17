package crawler

import (
	"fmt"
	"go-news/internals/models"
	"time"

	"github.com/go-rod/rod"
)

type Crawler struct {
	browser *rod.Browser
}

func New(browser *rod.Browser) *Crawler {
	return &Crawler{
		browser: browser,
	}
}

func (c *Crawler) ScrapeHeadlines() ([]models.News, error) {
	page := c.browser.MustPage("")
	defer page.MustClose()
	page.MustNavigate("https://propakistani.pk")
	page.WaitLoad()
	loadMoreButton := page.MustElement("#pp-load-posts")
	for range 3 {
		loadMoreButton.MustClick()
		time.Sleep(800 * time.Millisecond)
	}
	cards := page.MustElements(".tnews-inner.relv")
	fmt.Println(len(cards))
	var newsList []models.News
	for _, card := range cards {
		var newsItem models.News
		if img, err := card.Element(".img-fluid"); err == nil {
			if src, err := img.Attribute("src"); err == nil && src != nil {
				newsItem.ImageUrl = *src
			}
		}
		if link, err := card.Element("a.tmbox"); err == nil {
			if href := link.MustProperty("href").Str(); href != "" {
				newsItem.NewsUrl = href
				newsItem.Slug = SlugFromURL(href)
			}
		}
		newsItem.Title = card.MustElement("h5").MustText()
		newsItem.Info = card.MustElement(".text-info").MustText()

		newsList = append(newsList, newsItem)
	}

	return newsList, nil
}
