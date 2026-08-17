package news

import (
	"database/sql"

	"go-news/internals/models"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) SaveHeadlines(newsList []models.News) error {
	stmt, err := r.db.Prepare(`
		INSERT INTO news (title, slug, news_url, image_url, info)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(news_url) DO UPDATE SET
			title = excluded.title,
			slug = excluded.slug,
			image_url = excluded.image_url,
			info = excluded.info
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, n := range newsList {
		if _, err := stmt.Exec(n.Title, n.Slug, n.NewsUrl, n.ImageUrl, n.Info); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) GetPendingArticles() ([]models.News, error) {
	rows, err := r.db.Query(`
		SELECT id, title, slug, news_url, image_url, info
		FROM news
		WHERE content = ''
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var newsList []models.News
	for rows.Next() {
		var n models.News
		if err := rows.Scan(&n.ID, &n.Title, &n.Slug, &n.NewsUrl, &n.ImageUrl, &n.Info); err != nil {
			return nil, err
		}
		newsList = append(newsList, n)
	}
	return newsList, rows.Err()
}

func (r *Repository) UpdateArticle(id int64, content string) error {
	_, err := r.db.Exec(`
		UPDATE news
		SET content = ?, crawled_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, content, id)
	return err
}

func (r *Repository) GetByID(id int64) (*models.News, error) {
	row := r.db.QueryRow(`
		SELECT id, title, slug, news_url, image_url, info, content, crawled_at
		FROM news
		WHERE id = ?
	`, id)

	var n models.News
	if err := row.Scan(&n.ID, &n.Title, &n.Slug, &n.NewsUrl, &n.ImageUrl, &n.Info, &n.Content, &n.CrawledAt); err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *Repository) GetAll() ([]models.NewsWithoutContent, error) {
	rows, err := r.db.Query(`
		SELECT id, title, slug, news_url, image_url, info, crawled_at
		FROM news
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var newsList []models.NewsWithoutContent
	for rows.Next() {
		var n models.NewsWithoutContent
		if err := rows.Scan(&n.ID, &n.Title, &n.Slug, &n.NewsUrl, &n.ImageUrl, &n.Info, &n.CrawledAt); err != nil {
			return nil, err
		}
		newsList = append(newsList, n)
	}
	return newsList, rows.Err()
}
