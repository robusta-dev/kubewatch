package utils

import (
	"net/http"
	"os"
	"regexp"
)

var envReference = regexp.MustCompile(`\{\{\s*env\.(\w+)\s*\}\}`)

// SetHeaders sets the configured headers, replacing {{ env.NAME }} with that environment variable.
func SetHeaders(req *http.Request, headers map[string]string) {
	for name, value := range headers {
		req.Header.Set(name, envReference.ReplaceAllStringFunc(value, expandEnvReference))
	}
}

func expandEnvReference(reference string) string {
	return os.Getenv(envReference.FindStringSubmatch(reference)[1])
}
