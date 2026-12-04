package usecase

type MovieService struct {
	MovieProvider MovieProvider
	MovieStorage  MovieStorage
}

func NewMovieService(movieProvider MovieProvider, movieStorage MovieStorage) *MovieService {
	return &MovieService{
		MovieProvider: movieProvider,
		MovieStorage:  movieStorage,
	}
}
