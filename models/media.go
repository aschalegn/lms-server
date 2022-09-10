package models

type Type string

const (
	Video Type = "video"
	Text  Type = "text"
	Audio Type = "audio"
	Book  Type = "book"
	PDF   Type = "pdf"
	Link  Type = "link"
)

type Media struct {
	// Title *string `josn:"title"`
	Src  *string `json:"src"`
	Type *Type   `json:"type"`
}
