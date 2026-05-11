package models

type ParsedMovieFile struct {
	Title string
	Year  string
}

type IndexedMovie struct {
	AbsolutePath string
	Title        string
	Year         string
}

type EnrichedMovie struct {
	IndexedMovie IndexedMovie
	TMDBMovie    TMDBMovie
	Genres       []string
}

type MovieDTO struct {
	PosterPath       string   `json:"poster_path,omitempty"`
	Overview         string   `json:"overview,omitempty"`
	ReleaseDate      string   `json:"release_date,omitempty"`
	Genres           []string `json:"genres,omitempty"`
	ID               int32    `json:"id,omitempty"`
	OriginalTitle    string   `json:"original_title,omitempty"`
	OriginalLanguage string   `json:"original_language,omitempty"`
	Title            string   `json:"title,omitempty"`
	BackdropPath     string   `json:"backdrop_path,omitempty"`
	Popularity       float32  `json:"popularity,omitempty"`
	VoteCount        int32    `json:"vote_count,omitempty"`
	Vote             bool     `json:"vote,omitempty"`
	VoteAverage      float32  `json:"vote_average,omitempty"`
}
