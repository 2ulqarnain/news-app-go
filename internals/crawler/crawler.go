package crawler

import (
	"fmt"

	"go-news/internals/config"
	"go-news/internals/news"
	"go-news/internals/store"

	"github.com/go-rod/rod"
)

func Crawl() {
	db, err := store.Open(config.LoadEnv().DBPath)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	repo := news.NewRepository(db)

	browser := rod.New().MustConnect()
	defer browser.MustClose()

	c := New(browser)

	newsList, err := c.ScrapeHeadlines()
	if err != nil {
		panic(err)
	}
	fmt.Printf("scraped %d headlines\n", len(newsList))

	if err := repo.SaveHeadlines(newsList); err != nil {
		panic(err)
	}

	pending, err := repo.GetPendingArticles()
	if err != nil {
		panic(err)
	}
	fmt.Printf("crawling %d pending articles\n", len(pending))

	CrawlArticles(c, repo, pending, defaultWorkerCount)
	fmt.Println("done crawling articles")
}
