package models

import "time"

type News struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Slug      string     `json:"slug"`
	NewsUrl   string     `json:"newsUrl"`
	ImageUrl  string     `json:"imageUrl"`
	Info      string     `json:"info"`
	Content   string     `json:"content"`
	CrawledAt *time.Time `json:"crawledAt,omitempty"`
}

type NewsWithoutContent struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Slug      string     `json:"slug"`
	NewsUrl   string     `json:"newsUrl"`
	ImageUrl  string     `json:"imageUrl"`
	Info      string     `json:"info"`
	CrawledAt *time.Time `json:"crawledAt,omitempty"`
}
