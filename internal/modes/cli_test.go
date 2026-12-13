package modes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// unsetForTest clears keys and lets testing restore their original values.
func unsetForTest(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDotEnvFilesPrecedence(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.env")
	second := filepath.Join(dir, "second.env")
	writeFile(t, first, "ANNAS_TEST_A=first\n")
	writeFile(t, second, "ANNAS_TEST_A=second\nANNAS_TEST_B=second\nANNAS_TEST_C=second\n")
	unsetForTest(t, "ANNAS_TEST_A", "ANNAS_TEST_B")
	t.Setenv("ANNAS_TEST_C", "process")

	failures := loadDotEnvFiles([]string{filepath.Join(dir, "missing.env"), first, second})
	if len(failures) != 0 {
		t.Fatalf("missing file must not be reported, got %v", failures)
	}
	for k, want := range map[string]string{"ANNAS_TEST_A": "first", "ANNAS_TEST_B": "second", "ANNAS_TEST_C": "process"} {
		if got := os.Getenv(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestLoadDotEnvFilesReportsMalformedWithoutLeakingContent(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.env")
	good := filepath.Join(dir, "good.env")
	writeFile(t, bad, "ANNAS_TEST_D=ok\nSUPERSECRET VALUE\n")
	writeFile(t, good, "ANNAS_TEST_E=good\n")
	unsetForTest(t, "ANNAS_TEST_D", "ANNAS_TEST_E")

	failures := loadDotEnvFiles([]string{bad, good})
	reason, ok := failures[bad]
	if !ok || len(failures) != 1 {
		t.Fatalf("expected only %s reported, got %v", bad, failures)
	}
	if strings.Contains(reason, "SUPERSECRET") {
		t.Errorf("reason leaks file content: %q", reason)
	}
	if os.Getenv("ANNAS_TEST_E") != "good" {
		t.Error("good file must still load after a bad one")
	}
}

func TestLoadDotEnvFilesReportsUnreadablePath(t *testing.T) {
	dir := t.TempDir() // a directory named as the .env path cannot be read as a file
	if failures := loadDotEnvFiles([]string{dir}); failures[dir] == "" {
		t.Fatalf("expected read failure for %s, got %v", dir, failures)
	}
}
