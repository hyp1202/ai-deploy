package doctor

import "time"

const Version = "1.0.0"

type Options struct {
	MaxFiles    int
	MaxFileSize int64
	Timeout     time.Duration
}

func DefaultOptions() Options {
	return Options{MaxFiles: 20_000, MaxFileSize: 2 << 20, Timeout: 60 * time.Second}
}

type Stack struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}

type Issue struct {
	Code        string   `json:"code"`
	Severity    string   `json:"severity"`
	Title       string   `json:"title"`
	Suggestions []string `json:"suggestions"`
}

type Statistics struct {
	FilesVisited int   `json:"filesVisited"`
	BytesRead    int64 `json:"bytesRead"`
	SkippedFiles int   `json:"skippedFiles"`
}

type Report struct {
	SchemaVersion string     `json:"schemaVersion"`
	DoctorVersion string     `json:"doctorVersion"`
	Level         string     `json:"level"`
	Result        string     `json:"result"`
	Summary       string     `json:"summary"`
	Stacks        []Stack    `json:"stacks"`
	Issues        []Issue    `json:"issues"`
	Statistics    Statistics `json:"statistics"`
}
