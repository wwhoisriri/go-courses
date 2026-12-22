package usecase

type MovieService struct {
	MovieProvider MovieProvider
	MovieStorage  MovieStorage
	MovieIndex    MovieIndex
	SearchCache   SearchCache
	metrics       *BusinessMetrics
}

func NewMovieService(movieProvider MovieProvider, movieStorage MovieStorage,
	movieIndex MovieIndex, searchCache SearchCache, metrics *BusinessMetrics) *MovieService {
	return &MovieService{
		MovieProvider: movieProvider,
		MovieStorage:  movieStorage,
		MovieIndex:    movieIndex,
		SearchCache:   searchCache,
		metrics:       metrics,
	}
}
