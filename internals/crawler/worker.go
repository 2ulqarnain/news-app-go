package crawler

import (
	"fmt"
	"sync"

	"go-news/internals/models"
	"go-news/internals/news"
)

const defaultWorkerCount = 5

func CrawlArticles(c *Crawler, repo *news.Repository, newsList []models.News, workerCount int) {
	if workerCount <= 0 {
		workerCount = defaultWorkerCount
	}

	jobs := make(chan models.News)
	var wg sync.WaitGroup

	for range workerCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for newsItem := range jobs {
				crawlAndSave(c, repo, newsItem)
			}
		}()
	}

	for _, newsItem := range newsList {
		jobs <- newsItem
	}
	close(jobs)

	wg.Wait()
}

func crawlAndSave(c *Crawler, repo *news.Repository, newsItem models.News) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("crawl article panicked for %s: %v\n", newsItem.NewsUrl, r)
		}
	}()

	content, err := c.CrawlArticle(newsItem)
	if err != nil {
		fmt.Printf("crawl article failed for %s: %v\n", newsItem.NewsUrl, err)
		return
	}
	if err := repo.UpdateArticle(newsItem.ID, content); err != nil {
		fmt.Printf("save article failed for %s: %v\n", newsItem.NewsUrl, err)
	}
}
