// Package security - Input Sanitization
//
// Chapter 15: Security Hardening
// ==============================
// Input sanitization and validation

package security

import (
	"html"
	"regexp"
	"strings"
	"unicode"
)

// Sanitizer provides input sanitization functions
type Sanitizer struct{}

// NewSanitizer creates a new sanitizer
func NewSanitizer() *Sanitizer {
	return &Sanitizer{}
}

// SanitizeString sanitizes a string input
func (s *Sanitizer) SanitizeString(input string) string {
	// Trim whitespace
	input = strings.TrimSpace(input)

	// HTML escape to prevent XSS
	input = html.EscapeString(input)

	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")

	return input
}

// SanitizeEmail sanitizes an email address
func (s *Sanitizer) SanitizeEmail(email string) string {
	// Trim and lowercase
	email = strings.TrimSpace(strings.ToLower(email))

	// Basic email sanitization
	// Remove any characters that shouldn't be in an email
	var result strings.Builder
	for _, r := range email {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '@' || r == '.' || r == '-' || r == '_' || r == '+' {
			result.WriteRune(r)
		}
	}

	return result.String()
}

// SanitizePhone sanitizes a phone number
func (s *Sanitizer) SanitizePhone(phone string) string {
	// Keep only digits and +
	var result strings.Builder
	for _, r := range phone {
		if unicode.IsDigit(r) || r == '+' {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// SanitizeSlug sanitizes a URL slug
func (s *Sanitizer) SanitizeSlug(input string) string {
	// Lowercase
	input = strings.ToLower(input)

	// Replace spaces with hyphens
	input = strings.ReplaceAll(input, " ", "-")

	// Remove non-alphanumeric characters except hyphens
	reg := regexp.MustCompile(`[^a-z0-9-]`)
	input = reg.ReplaceAllString(input, "")

	// Remove multiple consecutive hyphens
	reg = regexp.MustCompile(`-+`)
	input = reg.ReplaceAllString(input, "-")

	// Trim hyphens from ends
	input = strings.Trim(input, "-")

	return input
}

// SanitizeFilename sanitizes a filename
func (s *Sanitizer) SanitizeFilename(filename string) string {
	// Remove path separators
	filename = strings.ReplaceAll(filename, "/", "")
	filename = strings.ReplaceAll(filename, "\\", "")

	// Remove null bytes
	filename = strings.ReplaceAll(filename, "\x00", "")

	// Keep only safe characters
	reg := regexp.MustCompile(`[^a-zA-Z0-9._-]`)
	filename = reg.ReplaceAllString(filename, "_")

	// Limit length
	if len(filename) > 255 {
		filename = filename[:255]
	}

	return filename
}

// SanitizeHTML strips HTML tags from input
func (s *Sanitizer) SanitizeHTML(input string) string {
	// Remove all HTML tags
	reg := regexp.MustCompile(`<[^>]*>`)
	input = reg.ReplaceAllString(input, "")

	// Decode HTML entities
	input = html.UnescapeString(input)

	// Re-escape for safety
	input = html.EscapeString(input)

	return input
}

// SanitizeJSON sanitizes JSON field names to prevent injection
func (s *Sanitizer) SanitizeJSON(input string) string {
	// Remove control characters
	var result strings.Builder
	for _, r := range input {
		if !unicode.IsControl(r) {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// ============================================================
// SQL INJECTION PREVENTION
// ============================================================

// ContainsSQLInjection checks for common SQL injection patterns
func ContainsSQLInjection(input string) bool {
	lowerInput := strings.ToLower(input)

	// Common SQL injection patterns
	patterns := []string{
		"'",
		"\"",
		";",
		"--",
		"/*",
		"*/",
		"xp_",
		"union",
		"select",
		"insert",
		"update",
		"delete",
		"drop",
		"exec",
		"execute",
		"1=1",
		"1=0",
		"or 1=",
		"and 1=",
	}

	for _, pattern := range patterns {
		if strings.Contains(lowerInput, pattern) {
			return true
		}
	}

	return false
}

// ============================================================
// XSS PREVENTION
// ============================================================

// ContainsXSS checks for common XSS patterns
func ContainsXSS(input string) bool {
	lowerInput := strings.ToLower(input)

	// Common XSS patterns
	patterns := []string{
		"<script",
		"javascript:",
		"onerror",
		"onclick",
		"onload",
		"onmouseover",
		"onfocus",
		"onchange",
		"<iframe",
		"<object",
		"<embed",
		"<svg",
		"expression(",
		"url(",
	}

	for _, pattern := range patterns {
		if strings.Contains(lowerInput, pattern) {
			return true
		}
	}

	return false
}

// ============================================================
// PATH TRAVERSAL PREVENTION
// ============================================================

// SanitizePath sanitizes a file path to prevent directory traversal
func (s *Sanitizer) SanitizePath(path string) string {
	// Remove .. sequences
	for strings.Contains(path, "..") {
		path = strings.ReplaceAll(path, "..", "")
	}

	// Remove null bytes
	path = strings.ReplaceAll(path, "\x00", "")

	// Normalize slashes
	path = strings.ReplaceAll(path, "\\", "/")

	// Remove leading slashes
	path = strings.TrimLeft(path, "/")

	return path
}

// IsPathSafe checks if a path is safe (no traversal)
func IsPathSafe(path string) bool {
	// Check for directory traversal
	if strings.Contains(path, "..") {
		return false
	}

	// Check for null bytes
	if strings.Contains(path, "\x00") {
		return false
	}

	// Check for absolute paths
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, "\\") {
		return false
	}

	return true
}

