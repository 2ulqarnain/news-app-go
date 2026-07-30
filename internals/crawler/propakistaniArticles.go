package crawler

import (
	"GoNewsScrapper/internals/database"
	"fmt"
)

func CrawlArticle(url string) (database.Article, error) {
	fmt.Println("Crawling article", url)
	return database.Article{}, nil
}
