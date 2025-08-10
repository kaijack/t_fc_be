package utils

import (
	"net/url"
	"strings"
)

// Operation types
const (
	OpCanonical   = "canonical"
	OpRedirection = "redirection"
	OpAll         = "all"
)

// CleanCanonical removes query params and trailing slash (except root).
// It preserves the scheme, host, and path casing.
func CleanCanonical(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}

	// Remove query and fragment
	u.RawQuery = ""
	u.Fragment = ""

	// Remove trailing slash from path (except if path == "/")
	if u.Path != "" && u.Path != "/" {
		u.Path = strings.TrimRight(u.Path, "/")
	}

	return u.String(), nil
}

// ApplyRedirection ensures domain is www.byfood.com and returns lowercase URL.
// This converts entire URL to lowercase (scheme, host, path, query removed?).
// Redirection requirement: ensure domain is www.byfood.com, convert entire URL to lowercase.
func ApplyRedirection(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}

	// Keep scheme if present; if not, default to https
	scheme := u.Scheme
	if scheme == "" {
		scheme = "https"
	}

	// Set required host
	u.Scheme = scheme
	u.Host = "www.byfood.com"

	// For redirection the requirement says convert entire URL to lowercase.
	// We'll build the string and lowercase it.
	// First, ensure no trailing slash (optional - but example shows no trailing slash)
	if u.Path != "" && u.Path != "/" {
		u.Path = strings.TrimRight(u.Path, "/")
	}

	// Remove query and fragment for redirect target
	u.RawQuery = ""
	u.Fragment = ""

	res := u.String()
	res = strings.ToLower(res)
	return res, nil
}

// ProcessURL runs the requested operation
func ProcessURL(raw, op string) (string, error) {
	switch op {
	case OpCanonical:
		return CleanCanonical(raw)
	case OpRedirection:
		return ApplyRedirection(raw)
	case OpAll:
		// Do canonical first, then redirection (based on your example)
		cleaned, err := CleanCanonical(raw)
		if err != nil {
			return "", err
		}
		return ApplyRedirection(cleaned)
	default:
		return "", &url.Error{Op: "process", URL: raw, Err: errInvalidOp(op)}
	}
}

func errInvalidOp(op string) error {
	return &invalidOpError{op}
}

type invalidOpError struct{ op string }

func (e *invalidOpError) Error() string { return "invalid operation: " + e.op }
