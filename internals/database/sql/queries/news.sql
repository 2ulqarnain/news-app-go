-- name: CreateTableNews :exec
CREATE TABLE IF NOT EXISTS news (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    news_url TEXT NOT NULL,
    image_url TEXT NOT NULL,
    created_on TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER created_on_trigger
BEFORE UPDATE OF created_on ON news FOR EACH ROW
WHEN NEW.created_on IS NOT OLD.created_on
BEGIN
   SELECT RAISE(ABORT,'Error: The created_on column is read-only and cannot be modified.');
END;

-- name: CreateTableArticles :exec
CREATE TABLE IF NOT EXISTS articles
(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    news_id INTEGER NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    news_url TEXT NOT NULL,
    content TEXT NOT NULL,
    created_on TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (news_id) REFERENCES news (id)
);

CREATE TRIGGER articles_created_on_trigger
BEFORE UPDATE OF created_on ON articles FOR EACH ROW
WHEN NEW.created_on IS NOT OLD.created_on
BEGIN
    SELECT RAISE(ABORT, 'ERROR: created_on column is read-only and cannot be modified');
END;


-- name: CreateNews :exec
INSERT INTO news (
                  slug,
                  title,
                  news_url,
                  image_url
)
VALUES (?, ?, ?, ?);

-- name: GetAllNews :many
SELECT * FROM news;

-- name: GetNewsByTitle :many
SELECT * FROM news where INSTR(title, ?) > 0;

-- name: CreateArticle :exec
INSERT INTO articles (
                      news_id,
                      slug,
                      news_url,
                      content
) VALUES (?, ?, ?, ?);

-- name: GetArticleById :one
SELECT * FROM articles WHERE id = ?;

-- name: GetAllArticles :many
SELECT * FROM articles;

-- name: GetArticleByNewsId :one
SELECT * FROM articles WHERE news_id = ?;