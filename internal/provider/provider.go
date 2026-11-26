package provider

import "context"

// Finder searches metadata and returns only references and safe diagnostics.
type Finder interface {
	Find(ctx context.Context, query, field string) Result
}

type Issue struct {
	Provider string `json:"provider,omitempty"`
	Code     string `json:"code"`
	Item     string `json:"item,omitempty"`
}

type Result struct {
	Refs   []string `json:"refs"`
	Errors []Issue  `json:"errors,omitempty"`
}
