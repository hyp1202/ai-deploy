package doctor

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var errBudget = errors.New("扫描预算已用尽")

var skippedDirectories = map[string]bool{
	".git": true, ".svn": true, "node_modules": true, "vendor": true,
	"target": true, "dist": true, "build": true, ".idea": true,
}

func Scan(root string, options Options) (Report, error) {
	if options.MaxFiles <= 0 || options.MaxFileSize <= 0 || options.Timeout <= 0 {
		options = DefaultOptions()
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return Report{}, err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return Report{}, errors.New("项目目录不存在或不可读")
	}

	ctx, cancel := context.WithTimeout(context.Background(), options.Timeout)
	defer cancel()
	files := map[string][]byte{}
	stats := Statistics{}
	walkErr := filepath.WalkDir(abs, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			stats.SkippedFiles++
			return nil
		}
		select {
		case <-ctx.Done():
			return errBudget
		default:
		}
		if entry.Type()&os.ModeSymlink != 0 {
			stats.SkippedFiles++
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if path != abs && skippedDirectories[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		stats.FilesVisited++
		if stats.FilesVisited > options.MaxFiles {
			return errBudget
		}
		rel, relErr := filepath.Rel(abs, path)
		if relErr != nil || sensitivePath(rel) {
			stats.SkippedFiles++
			return nil
		}
		fileInfo, infoErr := entry.Info()
		if infoErr != nil || fileInfo.Size() > options.MaxFileSize || !interesting(entry.Name()) {
			if infoErr != nil || fileInfo.Size() > options.MaxFileSize {
				stats.SkippedFiles++
			}
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			stats.SkippedFiles++
			return nil
		}
		stats.BytesRead += int64(len(data))
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	if walkErr != nil && !errors.Is(walkErr, errBudget) {
		return Report{}, walkErr
	}
	report := analyze(files, stats)
	if errors.Is(walkErr, errBudget) {
		report.Issues = append(report.Issues, Issue{Code: "DCT-010", Severity: "WARNING", Title: "扫描预算已用尽", Suggestions: []string{"排除生成目录后重新检测"}})
	}
	return report, nil
}

func interesting(name string) bool {
	lower := strings.ToLower(name)
	return lower == "package.json" || lower == "pom.xml" || lower == "go.mod" ||
		lower == "requirements.txt" || lower == "pyproject.toml" ||
		lower == "dockerfile" || lower == "compose.yml" || lower == "compose.yaml" ||
		lower == "docker-compose.yml" || lower == "docker-compose.yaml"
}

func sensitivePath(path string) bool {
	lower := strings.ToLower(filepath.ToSlash(path))
	base := strings.ToLower(filepath.Base(lower))
	if base == ".env" || strings.HasPrefix(base, ".env.") || strings.HasSuffix(base, ".pem") ||
		strings.HasSuffix(base, ".key") || strings.HasSuffix(base, ".p12") || strings.HasSuffix(base, ".pfx") {
		return true
	}
	return strings.Contains(lower, "/secrets/") || strings.Contains(lower, "/credentials/")
}

func analyze(files map[string][]byte, stats Statistics) Report {
	stackSet := map[string]Stack{}
	hasContainer := false
	unsupported := false
	for name, data := range files {
		base := strings.ToLower(filepath.Base(name))
		text := strings.ToLower(string(data))
		switch base {
		case "package.json":
			var pkg struct {
				Dependencies, DevDependencies map[string]json.RawMessage
				Scripts                       map[string]string
			}
			if json.Unmarshal(data, &pkg) == nil {
				all := map[string]bool{}
				for key := range pkg.Dependencies {
					all[key] = true
				}
				for key := range pkg.DevDependencies {
					all[key] = true
				}
				if all["vue"] {
					stackSet["Vue"] = Stack{Name: "Vue", Category: "frontend"}
				}
				if all["react"] {
					stackSet["React"] = Stack{Name: "React", Category: "frontend"}
				}
				startCommand := strings.TrimSpace(strings.ToLower(pkg.Scripts["start"]))
				if all["express"] || all["@nestjs/core"] || strings.HasPrefix(startCommand, "node ") {
					stackSet["Node.js"] = Stack{Name: "Node.js", Category: "backend"}
				}
			}
		case "pom.xml":
			if strings.Contains(text, "spring-boot") {
				stackSet["Spring Boot"] = Stack{Name: "Spring Boot", Category: "backend"}
			}
		case "go.mod":
			stackSet["Go"] = Stack{Name: "Go", Category: "backend"}
		case "requirements.txt", "pyproject.toml":
			stackSet["Python"] = Stack{Name: "Python", Category: "backend"}
			if strings.Contains(text, "django") {
				unsupported = true
				stackSet["Django"] = Stack{Name: "Django", Category: "backend"}
			}
		case "dockerfile":
			hasContainer = true
		case "compose.yml", "compose.yaml", "docker-compose.yml", "docker-compose.yaml":
			hasContainer = true
			if strings.Contains(text, "mysql") {
				stackSet["MySQL"] = Stack{Name: "MySQL", Category: "database"}
			}
			if strings.Contains(text, "postgres") {
				stackSet["PostgreSQL"] = Stack{Name: "PostgreSQL", Category: "database"}
			}
			if strings.Contains(text, "redis") {
				stackSet["Redis"] = Stack{Name: "Redis", Category: "cache"}
			}
			if strings.Contains(text, "mongo") {
				unsupported = true
				stackSet["MongoDB"] = Stack{Name: "MongoDB", Category: "database"}
			}
		}
	}
	stacks := make([]Stack, 0, len(stackSet))
	for _, stack := range stackSet {
		stacks = append(stacks, stack)
	}
	sort.Slice(stacks, func(i, j int) bool { return stacks[i].Name < stacks[j].Name })
	report := Report{SchemaVersion: "1.0", DoctorVersion: Version, Stacks: stacks, Statistics: stats}
	switch {
	case len(stacks) == 0:
		report.Level, report.Result, report.Summary = "D", "INCOMPLETE", "未发现可识别的项目清单"
		report.Issues = []Issue{{Code: "DCT-001", Severity: "WARNING", Title: "项目信息不足", Suggestions: []string{"在项目根目录执行检测", "确认依赖清单未被排除"}}}
	case unsupported:
		report.Level, report.Result, report.Summary = "C", "UNSUPPORTED", "检测到 V1 暂不支持的技术栈"
		report.Issues = []Issue{{Code: "DCT-006", Severity: "ERROR", Title: "技术栈超出 V1 支持范围", Suggestions: []string{"查看不支持范围文档", "申请真实项目共创评估"}}}
	case !hasContainer:
		report.Level, report.Result, report.Summary = "B", "ADJUSTABLE", "技术栈可识别，但缺少容器部署清单"
		report.Issues = []Issue{{Code: "DCT-004", Severity: "WARNING", Title: "缺少 Dockerfile 或 Compose", Suggestions: []string{"补充可复现的容器配置后重新检测"}}}
	default:
		report.Level, report.Result, report.Summary = "A", "COMPATIBLE", "符合 Linux 单机容器部署的 V1 基线"
		report.Issues = []Issue{}
	}
	return report
}
