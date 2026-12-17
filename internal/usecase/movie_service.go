package usecase

type MovieService struct {
	MovieProvider MovieProvider
	MovieStorage  MovieStorage
	MovieIndex    MovieIndex
	SearchCache   SearchCache
}

func NewMovieService(movieProvider MovieProvider, movieStorage MovieStorage,
	movieIndex MovieIndex, searchCache SearchCache) *MovieService {
	return &MovieService{
		MovieProvider: movieProvider,
		MovieStorage:  movieStorage,
		MovieIndex:    movieIndex,
		SearchCache:   searchCache,
	}
}
