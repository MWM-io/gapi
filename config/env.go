package config

import (
	"os"
)

// PORT is the port used by the server to listen
// default value is 8080
var PORT string

// IS_LOCAL is a flag to indicate if the server is running locally
var IS_LOCAL = os.Getenv("IS_LOCAL") == "true"

// API_DOCS is a flag to serve the API documentation and its OpenAPI definition.
// It is false unless the API_DOCS environment variable is "true".
var API_DOCS = os.Getenv("API_DOCS") == "true"

func init() {
	if PORT = os.Getenv("PORT"); PORT == "" {
		PORT = "8080"
	}
}
