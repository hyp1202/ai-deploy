package doctor

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const PrivacyVersion = "2026-08-01"

type OnlineOptions struct {
	ServerURL   string
	Channel     string
	Campaign    string
	AnonymousID string
	HTTP        *http.Client
}

type OnlineReceipt struct {
	ScanID      string `json:"scanId"`
	ReportURL   string `json:"reportUrl"`
	DeleteToken string `json:"deleteToken"`
	ClaimToken  string `json:"claimToken"`
	ExpiredAt   string `json:"expiredAt"`
}

type onlinePayload struct {
	SchemaVersion        string              `json:"schemaVersion"`
	ScanID               string              `json:"scanId"`
	GeneratedAt          string              `json:"generatedAt"`
	DoctorVersion        string              `json:"doctorVersion"`
	RuleSetVersion       string              `json:"ruleSetVersion"`
	PrivacyVersion       string              `json:"privacyVersion"`
	AnonymousID          string              `json:"anonymousId,omitempty"`
	Channel              string              `json:"channel"`
	Campaign             string              `json:"campaign,omitempty"`
	ProjectFingerprint   string              `json:"projectFingerprint"`
	ProjectNameHash      string              `json:"projectNameHash"`
	EnvironmentVariables []string            `json:"environmentVariableNames"`
	Stacks               onlineStackGroups   `json:"stacks"`
	Server               onlineServer        `json:"server"`
	Compatibility        onlineCompatibility `json:"compatibility"`
	Issues               []onlineIssue       `json:"issues"`
	ScanStatistics       onlineStatistics    `json:"scanStatistics"`
}

type onlineStackGroups struct {
	Frontend     []onlineStack `json:"frontend"`
	Backend      []onlineStack `json:"backend"`
	DataServices []onlineStack `json:"dataServices"`
}

type onlineStack struct {
	Name          string   `json:"name"`
	SupportStatus string   `json:"supportStatus"`
	Evidence      []string `json:"evidence"`
}

type onlineServer struct {
	Checked      bool  `json:"checked"`
	Capabilities []any `json:"capabilities"`
	Ports        []any `json:"ports"`
	Networks     []any `json:"networks"`
}

type onlineCompatibility struct {
	Level   string `json:"level"`
	Result  string `json:"result"`
	Summary string `json:"summary"`
}

type onlineIssue struct {
	Code               string   `json:"code"`
	Name               string   `json:"name"`
	Severity           string   `json:"severity"`
	Category           string   `json:"category"`
	SupportStatus      string   `json:"supportStatus"`
	Message            string   `json:"message"`
	PossibleCauses     []string `json:"possibleCauses"`
	Suggestions        []string `json:"suggestions"`
	Blocking           bool     `json:"blocking"`
	SupportRecommended bool     `json:"supportRecommended"`
}

type onlineStatistics struct {
	VisitedEntries        int   `json:"visitedEntries"`
	AnalyzedFiles         int   `json:"analyzedFiles"`
	SkippedSensitiveFiles int   `json:"skippedSensitiveFiles"`
	SkippedIgnoredEntries int   `json:"skippedIgnoredEntries"`
	TotalAnalyzedBytes    int64 `json:"totalAnalyzedBytes"`
	DurationMS            int64 `json:"durationMs"`
	LimitReached          bool  `json:"limitReached"`
}

type onlineEnvelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// CreateOnlineReport uploads only a strict summary built from the already
// generated local report. It never sends source content or configuration values.
func CreateOnlineReport(ctx context.Context, root string, report Report, options OnlineOptions) (OnlineReceipt, error) {
	payload, err := buildOnlinePayload(root, report, options)
	if err != nil {
		return OnlineReceipt{}, err
	}
	base, err := normalizeServerURL(options.ServerURL)
	if err != nil {
		return OnlineReceipt{}, err
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return OnlineReceipt{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/doctor/scans", bytes.NewReader(data))
	if err != nil {
		return OnlineReceipt{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "ai-deploy-doctor/"+Version)
	client := options.HTTP
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	response, err := client.Do(request)
	if err != nil {
		return OnlineReceipt{}, fmt.Errorf("在线报告接口不可用: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 256*1024))
	if err != nil {
		return OnlineReceipt{}, err
	}
	var envelope onlineEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return OnlineReceipt{}, errors.New("在线报告响应格式无效")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 || envelope.Code != 200 {
		message := strings.TrimSpace(envelope.Msg)
		if message == "" {
			message = response.Status
		}
		return OnlineReceipt{}, fmt.Errorf("在线报告创建失败: %s", message)
	}
	var receipt OnlineReceipt
	if err := json.Unmarshal(envelope.Data, &receipt); err != nil || receipt.ScanID == "" || receipt.ReportURL == "" {
		return OnlineReceipt{}, errors.New("在线报告响应缺少必要字段")
	}
	return receipt, nil
}

func WriteOnlineReceipt(directory string, receipt OnlineReceipt) (string, error) {
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(directory, "online-report-access.json")
	return path, writePrivateFile(path, append(data, '\n'))
}

func buildOnlinePayload(root string, report Report, options OnlineOptions) (onlinePayload, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return onlinePayload{}, err
	}
	anonymousID := strings.TrimSpace(options.AnonymousID)
	if anonymousID == "" {
		anonymousID, err = loadOrCreateAnonymousID()
		if err != nil {
			return onlinePayload{}, err
		}
	}
	scanID, err := randomID("scn_", 32)
	if err != nil {
		return onlinePayload{}, err
	}
	name := filepath.Base(abs)
	fingerprint := sha256.Sum256([]byte("public-doctor-v1\x00" + abs))
	nameHash := sha256.Sum256([]byte(name))
	payload := onlinePayload{
		SchemaVersion: "1.0", ScanID: scanID, GeneratedAt: time.Now().UTC().Format(time.RFC3339Nano),
		DoctorVersion: Version, RuleSetVersion: "public-2026.08.1", PrivacyVersion: PrivacyVersion,
		AnonymousID: anonymousID, Channel: normalizeChannel(options.Channel), Campaign: limit(options.Campaign, 64),
		ProjectFingerprint: "fp_v1_" + hex.EncodeToString(fingerprint[:]), ProjectNameHash: hex.EncodeToString(nameHash[:]),
		EnvironmentVariables: []string{},
		Stacks:               onlineStackGroups{Frontend: []onlineStack{}, Backend: []onlineStack{}, DataServices: []onlineStack{}},
		Server:               onlineServer{Checked: false, Capabilities: []any{}, Ports: []any{}, Networks: []any{}},
		Compatibility:        onlineCompatibility{Level: report.Level, Result: report.Result, Summary: report.Summary},
		Issues:               []onlineIssue{},
		ScanStatistics: onlineStatistics{VisitedEntries: report.Statistics.FilesVisited,
			AnalyzedFiles:         report.Statistics.FilesVisited - report.Statistics.SkippedFiles,
			SkippedSensitiveFiles: report.Statistics.SkippedFiles, TotalAnalyzedBytes: report.Statistics.BytesRead},
	}
	for _, stack := range report.Stacks {
		item := onlineStack{Name: stack.Name, SupportStatus: stackStatus(report.Level), Evidence: []string{}}
		switch stack.Category {
		case "frontend":
			payload.Stacks.Frontend = append(payload.Stacks.Frontend, item)
		case "database", "cache":
			payload.Stacks.DataServices = append(payload.Stacks.DataServices, item)
		default:
			payload.Stacks.Backend = append(payload.Stacks.Backend, item)
		}
	}
	for _, issue := range report.Issues {
		suggestions := append([]string(nil), issue.Suggestions...)
		if len(suggestions) == 0 {
			suggestions = []string{"根据报告提示调整后重新检测"}
		}
		payload.Issues = append(payload.Issues, onlineIssue{Code: issue.Code, Name: issue.Code,
			Severity: issue.Severity, Category: "compatibility", SupportStatus: stackStatus(report.Level),
			Message: issue.Title, PossibleCauses: []string{}, Suggestions: suggestions,
			Blocking: issue.Severity == "ERROR", SupportRecommended: report.Level == "C"})
	}
	return payload, nil
}

func loadOrCreateAnonymousID() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	directory := filepath.Join(config, "aideploy", "doctor")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(directory, "anonymous-id")
	if data, readErr := os.ReadFile(path); readErr == nil {
		value := strings.TrimSpace(string(data))
		if strings.HasPrefix(value, "anon_") && len(value) >= 21 {
			return value, nil
		}
	}
	value, err := randomID("anon_", 24)
	if err != nil {
		return "", err
	}
	return value, writePrivateFile(path, []byte(value+"\n"))
}

func writePrivateFile(path string, data []byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".ai-deploy-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryPath, path)
}

func normalizeServerURL(value string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "", errors.New("--server 必须是有效的 HTTP(S) 地址")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("--server 不能包含凭据、query 或 fragment")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	if parsed.Path == "" {
		parsed.Path = "/api"
	}
	return strings.TrimRight(parsed.String(), "/"), nil
}

func randomID(prefix string, size int) (string, error) {
	data := make([]byte, size)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(data), nil
}

func stackStatus(level string) string {
	switch level {
	case "A":
		return "SUPPORTED"
	case "C":
		return "UNSUPPORTED"
	case "D":
		return "REVIEW_REQUIRED"
	default:
		return "ADJUSTABLE"
	}
}

func normalizeChannel(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "github", "gitee", "baidu", "zhihu", "juejin", "bilibili", "xiaohongshu", "cli", "other":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "direct"
	}
}

func limit(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) > max {
		return value[:max]
	}
	return value
}
