CREATE TABLE news (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT UNIQUE NOT NULL ON CONFLICT IGNORE,
    news_url TEXT NOT NULL,
    image_url TEXT NOT NULL,
    title TEXT NOT NULL,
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