package crawler

import (
	"strings"

	"go-news/internals/models"
)

func (c *Crawler) CrawlArticle(newsItem models.News) (string, error) {
	page := c.browser.MustPage(newsItem.NewsUrl)
	defer page.MustClose()
	page.MustWaitLoad()

	paragraphs := page.MustElements("div.the-post-content > p")
	texts := make([]string, len(paragraphs))
	for i, p := range paragraphs {
		texts[i] = p.MustText()
	}

	return strings.Join(texts, "\n"), nil
}
