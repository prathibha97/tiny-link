package shortener

import (
	"fmt"
	"net/url"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(original_url string) (URLMapping, error) {
	parsed, err := url.ParseRequestURI(original_url)
	if err != nil ||
		parsed.Host == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		return URLMapping{}, ErrInvalidURL
	}

	code, err := generateCode()
	if err != nil {
		return URLMapping{}, fmt.Errorf("generate short code %w", err)
	}

	mapping := URLMapping{
		Code:        code,
		OriginalURL: parsed.String(),
	}

	s.repo.Save(mapping)
	return mapping, nil
}

func (s *Service) Get(code string) (URLMapping, error) {

	mapping, ok := s.repo.Get(code)
	if !ok {
		return URLMapping{}, ErrNotFound
	}
	return mapping, nil
}
