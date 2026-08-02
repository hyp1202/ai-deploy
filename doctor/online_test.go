package doctor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateOnlineReportUsesStrictSummary(t *testing.T) {
	root := t.TempDir()
	canary := "stage6-online-canary-secret-value"
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("TOKEN="+canary), 0o600); err != nil {
		t.Fatal(err)
	}
	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/v1/doctor/scans" {
			t.Fatalf("unexpected path: %s", request.URL.Path)
		}
		if err := json.NewDecoder(request.Body).Decode(&received); err != nil {
			t.Fatal(err)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"code":200,"msg":"ok","data":{"scanId":"scn_test","reportUrl":"https://example.test/doctor/report/scn_test","deleteToken":"del_test","claimToken":"clm_test","expiredAt":"2026-09-01T00:00:00Z"}}`))
	}))
	defer server.Close()

	receipt, err := CreateOnlineReport(context.Background(), root, Report{
		SchemaVersion: "1.0", DoctorVersion: Version, Level: "B", Result: "ADJUSTABLE", Summary: "需要调整",
		Stacks:     []Stack{{Name: "Vue", Category: "frontend"}},
		Issues:     []Issue{{Code: "DCT-004", Severity: "WARNING", Title: "缺少配置", Suggestions: []string{"补充配置"}}},
		Statistics: Statistics{FilesVisited: 3, SkippedFiles: 1, BytesRead: 120},
	}, OnlineOptions{ServerURL: server.URL, Channel: "github", AnonymousID: "anon_1234567890abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	if receipt.ScanID != "scn_test" {
		t.Fatalf("unexpected receipt: %#v", receipt)
	}
	encoded, _ := json.Marshal(received)
	if string(encoded) == "" || contains(string(encoded), canary) || contains(string(encoded), root) {
		t.Fatalf("payload leaked local data: %s", encoded)
	}
	if received["projectFingerprint"] == nil || received["projectNameHash"] == nil {
		t.Fatalf("hashed project identifiers missing: %#v", received)
	}
}

func TestWriteOnlineReceiptIsPrivate(t *testing.T) {
	path, err := WriteOnlineReceipt(t.TempDir(), OnlineReceipt{ScanID: "scn_test", ReportURL: "https://example.test/report"})
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("receipt permissions = %o", info.Mode().Perm())
	}
}
