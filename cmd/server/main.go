package main

import (
	"fmt"
	"net/http"

	"go-news/internals/config"
	"go-news/internals/news"
	"go-news/internals/router"
	"go-news/internals/store"
)

func main() {
	fmt.Println("Starting server...")
	cfg := config.LoadEnv()

	db, err := store.Open(cfg.DBPath)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			fmt.Println("error closing db:", err)
		}
	}()

	repo := news.NewRepository(db)
	service := news.NewService(repo)
	handler := news.NewHandler(service)

	r := router.Mount(handler)

	port := ":" + cfg.PORT
	fmt.Println("Listening on " + port + "...")
	if err := http.ListenAndServe(port, r); err != nil {
		panic(err)
	}
}
