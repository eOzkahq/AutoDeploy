package security

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func TestJSONLoggerRedactsRegisteredSecretsAndPatterns(t *testing.T) {
	redactor := NewRedactor()
	const dbPassword = "super-secret-db-password-123"
	const sshKey = "-----BEGIN OPENSSH PRIVATE KEY-----\nabcdef123456\n-----END OPENSSH PRIVATE KEY-----"
	const bearerToken = "Bearer tok_example_987654321"

	redactor.Register(dbPassword)

	var buf bytes.Buffer
	logger := NewJSONLogger(&buf, "info", redactor).With(
		"deployment_id", "dep_01",
		"app_id", "app_02",
		"server_id", "srv_03",
	)

	logger.Info("connecting with "+dbPassword,
		slog.String("auth_header", bearerToken),
		slog.String("ssh_key", sshKey),
		slog.Any("err", errors.New("dial failed using "+dbPassword)),
		slog.Group("nested", slog.String("dsn", "postgres://user:"+dbPassword+"@localhost:5432/db")),
	)

	output := buf.String()
	for _, secret := range []string{dbPassword, "abcdef123456", "tok_example_987654321"} {
		if strings.Contains(output, secret) {
			t.Fatalf("expected secret %q to be redacted in log output: %s", secret, output)
		}
	}

	var parsed map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("expected valid JSON log line, got error: %v", err)
	}
	if parsed["deployment_id"] != "dep_01" || parsed["app_id"] != "app_02" || parsed["server_id"] != "srv_03" {
		t.Fatalf("expected structured metadata to be preserved, got: %v", parsed)
	}
	if !strings.Contains(parsed["msg"].(string), RedactedPlaceholder) {
		t.Fatalf("expected redacted placeholder in msg, got: %v", parsed["msg"])
	}
}
