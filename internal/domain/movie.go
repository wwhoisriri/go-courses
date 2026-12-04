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
