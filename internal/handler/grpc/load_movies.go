package grpc

import (
	"context"
	"errors"

	"github.com/wwhoisriri/go-courses/internal/domain"
	"github.com/wwhoisriri/go-courses/internal/logging"
	"github.com/wwhoisriri/go-courses/internal/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *GRPCServer) LoadMovies(ctx context.Context, rangeRequest *pb.LoadMoviesRequest) (*pb.LoadMoviesResponse, error) {
	logger := logging.RequestLogger(ctx)

	from := int(rangeRequest.GetFrom())
	to := int(rangeRequest.GetTo())

	loadMoviesRangeResult, successCount, err := s.movieUseCase.GetMoviesRange(ctx, from, to)
	if ctx.Err() != nil {
		logger.Warn("gRPC request ended", "method", "LoadMovies", "from", from, "to", to, "error", ctx.Err())
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrIncorrectID):
			logger.Warn("invalid gRPC movie range", "method", "LoadMovies", "from", from, "to", to, "error", err)
			return nil, status.Error(codes.InvalidArgument, "parameter 'from' must be a positive integer")
		case errors.Is(err, domain.ErrInvalidRange):
			logger.Warn("invalid gRPC movie range", "method", "LoadMovies", "from", from, "to", to, "error", err)
			return nil, status.Error(codes.InvalidArgument, "parameter 'from' must be less than or equal to 'to'")
		default:
			logger.Error("get movies range failed", "method", "LoadMovies", "from", from, "to", to, "error", err)
			return nil, status.Error(codes.Internal, "failed to load movies")
		}
	}
	logger.Debug("gRPC movie range read", "method", "LoadMovies", "from", from, "to", to, "found", successCount, "requested", to-from+1)

	if successCount == 0 {
		logger.Warn("no movies found in range", "method", "LoadMovies", "from", from, "to", to)
		return nil, status.Error(codes.Unavailable, "failed to load any movies")
	}

	loadMoviesRangeResponse := make([]*pb.MovieResult, 0, len(loadMoviesRangeResult))
	for _, movieResult := range loadMoviesRangeResult {
		if movieResult.Error != nil {
			loadMoviesRangeResponse = append(loadMoviesRangeResponse, &pb.MovieResult{
				Id:    int64(movieResult.ID),
				Error: movieResult.Error.Error(),
			})
			continue
		}
		pbMovie := pb.Movie{
			Id:       int64(movieResult.ID),
			Title:    movieResult.Movie.Title,
			Year:     int64(movieResult.Movie.Year),
			Director: movieResult.Movie.Director,
		}
		loadMoviesRangeResponse = append(loadMoviesRangeResponse, &pb.MovieResult{
			Id:    int64(movieResult.ID),
			Movie: &pbMovie,
		})
	}

	return &pb.LoadMoviesResponse{Results: loadMoviesRangeResponse}, nil
}
