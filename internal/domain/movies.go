package domain

type Movie struct {
	ID              int
	Title           string
	Year            int
	Director        string
	Genre           string
	DurationMinutes int
	WikidataID      string
	PosterURL       string
	Rating          float32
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

type MovieYearCount struct {
	Year  int
	Count int64
}
