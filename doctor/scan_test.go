package doctor

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestScanIsReadOnlyAndSkipsSecrets(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go.mod", "module example.test/app\n")
	write(t, root, "Dockerfile", "FROM scratch\n")
	write(t, root, ".env", "TOKEN=doctor-canary-secret-value\n")
	before := treeHash(t, root)
	report, err := Scan(root, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	after := treeHash(t, root)
	if before != after {
		t.Fatalf("project tree changed: %s != %s", before, after)
	}
	data, _ := JSON(report)
	if string(data) == "" || contains(string(data), "doctor-canary-secret-value") {
		t.Fatal("secret leaked")
	}
	if report.Level != "A" {
		t.Fatalf("level=%s", report.Level)
	}
}

func TestGoldenLevels(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"a", map[string]string{"go.mod": "module demo/a", "Dockerfile": "FROM scratch"}, "A"},
		{"b", map[string]string{"package.json": `{"scripts":{"start":"node app.js"}}`}, "B"},
		{"c", map[string]string{"requirements.txt": "django==5.0", "Dockerfile": "FROM python"}, "C"},
		{"d", map[string]string{"README.md": "empty"}, "D"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for n, v := range tc.files {
				write(t, root, n, v)
			}
			r, e := Scan(root, DefaultOptions())
			if e != nil || r.Level != tc.want {
				t.Fatalf("level=%s err=%v", r.Level, e)
			}
		})
	}
}

func write(t *testing.T, root, name, value string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}
}
func treeHash(t *testing.T, root string) string {
	t.Helper()
	h := sha256.New()
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		h.Write([]byte(rel))
		if !info.IsDir() {
			b, _ := os.ReadFile(path)
			h.Write(b)
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))
}
func contains(value, needle string) bool {
	for i := 0; i+len(needle) <= len(value); i++ {
		if value[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
