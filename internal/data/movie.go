package data

import "time"

// annotate the movie struct with struct tags to control how the keys appear in the JSON-encoded output
type Movie struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"-"` // Timestamp for when the Movie is added to our database
	Title     string    `json:"title"`
	Year      int32     `json:"year,omitempty"`
	Runtime   int32     `json:"runtime,omitempty,string"`
	Geners    []string  `json:"geners,omitempty"`
	Version   int32     `json:"version"` // the version number starts at 1 and will be incrementede each time the Movie information is updated
}
