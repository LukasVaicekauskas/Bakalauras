package api

import (
	"net/http"
	"strings"
)

const maxRequestBodyBytes = 1 << 20
const maxGedcomImportBodyBytes = 32 << 20

func LimitRequestBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
			if r.Body != nil {
				max := int64(maxRequestBodyBytes)
				switch {
				case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/gedcom/import"):
					max = maxGedcomImportBodyBytes
				case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/attachments"):
					max = maxGedcomImportBodyBytes
				}
				r.Body = http.MaxBytesReader(w, r.Body, max)
			}
		}
		next.ServeHTTP(w, r)
	})
}
