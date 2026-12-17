package dto

type Movie struct {
	ID              int     `json:"id"`
	Title           string  `json:"title"`
	Year            int     `json:"year"`
	Director        string  `json:"director"`
	Genre           string  `json:"genre"`
	DurationMinutes int     `json:"duration_minutes"`
	WikidataID      string  `json:"wikidata_id"`
	PosterURL       string  `json:"poster_image_url"`
	Rating          float32 `json:"ratings"`
}

type MovieResponse struct {
	ID int `json:"id"`
	*Movie
	Error string `json:"error,omitempty"`
}
