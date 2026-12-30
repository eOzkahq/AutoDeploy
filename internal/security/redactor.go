package security

import (
	"regexp"
	"sort"
	"strings"
	"sync"
)

const RedactedPlaceholder = "[REDACTED]"

var (
	privateKeyPattern = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)
	bearerPattern     = regexp.MustCompile(`(?i)\b(Bearer\s+)[A-Za-z0-9\-._~+/]+=*`)
	tokenPrefixPattern = regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{16,}\b|\bgithub_pat_[A-Za-z0-9_]{20,}\b|\bAIza[0-9A-Za-z\-_]{20,}\b`)
)

// Redactor masks registered secrets and well-known credential patterns in strings.
type Redactor struct {
	mu      sync.RWMutex
	secrets []string
}

// NewRedactor creates an empty thread-safe Redactor.
func NewRedactor() *Redactor {
	return &Redactor{}
}

// Register adds a sensitive literal so future Redact calls replace it with [REDACTED].
// Strings shorter than 4 characters are ignored to avoid false positives on normal text.
func (r *Redactor) Register(secret string) {
	if r == nil || len(secret) < 4 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.secrets {
		if existing == secret {
			return
		}
	}
	r.secrets = append(r.secrets, secret)
	// Replace longer secrets first so substrings never leave partial leaks.
	sort.Slice(r.secrets, func(i, j int) bool {
		return len(r.secrets[i]) > len(r.secrets[j])
	})
}

// Redact replaces registered secrets, private key blocks, and bearer/API tokens with [REDACTED].
func (r *Redactor) Redact(input string) string {
	if input == "" {
		return ""
	}
	out := privateKeyPattern.ReplaceAllString(input, RedactedPlaceholder)
	out = bearerPattern.ReplaceAllString(out, "${1}"+RedactedPlaceholder)
	out = tokenPrefixPattern.ReplaceAllString(out, RedactedPlaceholder)

	if r == nil {
		return out
	}
	r.mu.RLock()
	secrets := make([]string, len(r.secrets))
	copy(secrets, r.secrets)
	r.mu.RUnlock()

	for _, secret := range secrets {
		if strings.Contains(out, secret) {
			out = strings.ReplaceAll(out, secret, RedactedPlaceholder)
		}
	}
	return out
}
