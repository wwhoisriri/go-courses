package grpc

import (
	"github.com/arinamklvch/go-courses/internal/pb"
	"github.com/arinamklvch/go-courses/internal/usecase"
)

type GRPCServer struct {
	pb.UnimplementedMoviesServiceServer
	movieUseCase usecase.MoviesUseCase
}

func New(movieUseCase usecase.MoviesUseCase) *GRPCServer {
	return &GRPCServer{
		movieUseCase: movieUseCase,
	}
}
