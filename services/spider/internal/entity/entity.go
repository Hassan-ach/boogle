package entity

import (
	"time"
)

type MetaData struct {
	// OgURL is display metadata only; Page.URL is storage identity.
	OgURL       string    `json:"ogUrl,omitempty"`
	Title       string    `json:"title,omitempty"`
	Description string    `json:"description,omitempty"`
	Type        string    `json:"type,omitempty"`
	SiteName    string    `json:"siteName,omitempty"`
	Locale      string    `json:"locale,omitempty"`
	Keywords    []string  `json:"keywords,omitempty"`
	Icons       []string  `json:"icons,omitempty"`
	Lang        string    `json:"lang,omitempty"`
	CrawledAt   time.Time `json:"crawledAt"`
}

type Page struct {
	URL string `json:"url"`
	MetaData
	StatusCode int
	HTML       []byte
	Images     []string
	Links      []string
}
