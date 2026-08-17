package news

import "go-news/internals/models"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAllNews() ([]models.NewsWithoutContent, error) {
	return s.repo.GetAll()
}

func (s *Service) GetNewsByID(id int64) (*models.News, error) {
	return s.repo.GetByID(id)
}
