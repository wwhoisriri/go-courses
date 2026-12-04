package usecase

import (
	"context"

	"github.com/arinamklvch/go-courses/internal/domain"
)

func (m *MovieService) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	lastMovie, err := m.MovieStorage.GetLastMovie(ctx)
	if err != nil {
		return domain.Movie{}, err
	}

	return lastMovie, nil
}
