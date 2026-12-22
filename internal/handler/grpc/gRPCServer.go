package grpc

import (
	"github.com/wwhoisriri/go-courses/internal/pb"
	"github.com/wwhoisriri/go-courses/internal/usecase"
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
