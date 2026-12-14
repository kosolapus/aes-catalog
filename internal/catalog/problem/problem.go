// Package problem writes RFC 9457 `application/problem+json` error
// responses for the catalog HTTP surface.
package problem

import (
	"encoding/json"
	"net/http"
)

// Details is the problem document body.
type Details struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

// Write sends a problem document with the given status. Title defaults to
// the HTTP status text; detail is the operator-readable cause.
func Write(w http.ResponseWriter, r *http.Request, status int, detail string) {
	WriteTitled(w, r, status, http.StatusText(status), detail)
}

// WriteTitled sends a problem document with an explicit title.
func WriteTitled(w http.ResponseWriter, r *http.Request, status int, title, detail string) {
	doc := Details{Type: "about:blank", Title: title, Status: status, Detail: detail}
	if r != nil && r.URL != nil {
		doc.Instance = r.URL.RequestURI()
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(doc)
}
