package http

import (
	"github.com/arinamklvch/go-courses/internal/usecase"
)

type Handler struct {
	moviesUseCase usecase.MoviesUseCase
}

func NewHandler(movieUseCase usecase.MoviesUseCase) *Handler {
	return &Handler{
		moviesUseCase: movieUseCase,
	}
}
