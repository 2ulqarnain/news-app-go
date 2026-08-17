package crawler

import "strings"

func SlugFromURL(newsUrl string) string {
	trimmed := strings.Trim(newsUrl, "/")
	idx := strings.LastIndex(trimmed, "/")
	if idx == -1 {
		return trimmed
	}
	return trimmed[idx+1:]
}
