package domain

type Movie struct {
	ID       int
	Title    string
	Year     int
	Director string
}

type MovieIndexEntry struct {
	ID       int
	Title    string
	Director string
}
type MovieResult struct {
	ID    int
	Movie Movie
	Error error
}
