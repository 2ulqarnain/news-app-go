package main

import (
	"fmt"

	"go-news/internals/crawler"
)

func main() {
	fmt.Println("Starting crawl...")
	crawler.Crawl()
	fmt.Println("Crawl finished.")
}
