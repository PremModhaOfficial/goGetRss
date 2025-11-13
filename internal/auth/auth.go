// Package auth
package auth

import (
	"errors"
	"net/http"
	"strings"
)

// GetApiKey extracts api key form  http headers
// Example
// Autherization: ApiKey {incert  apikey here}
func GetApiKey(headers http.Header) (string, error) {
	val := headers.Get("Autherization")
	if val == "" {
		return val, errors.New("no Autherization info found")
	}

	vals := strings.Split(val, " ")
	if len(vals) != 2 {
		return val, errors.New("malformed Autherization headers")
	}
	if vals[0] != "ApiKey" {
		return val, errors.New("malformed First Part for Autherization headers")
	}
	return vals[1], nil
}
