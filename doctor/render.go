package doctor

import (
	"encoding/json"
	"fmt"
	"strings"
)

func JSON(report Report) ([]byte, error) {
	return json.MarshalIndent(report, "", "  ")
}

func Markdown(report Report) []byte {
	var out strings.Builder
	fmt.Fprintf(&out, "# AI-Deploy Doctor 报告\n\n- 等级：**%s**\n- 结果：`%s`\n- 摘要：%s\n\n", report.Level, report.Result, report.Summary)
	out.WriteString("## 技术栈\n\n")
	for _, stack := range report.Stacks {
		fmt.Fprintf(&out, "- %s（%s）\n", stack.Name, stack.Category)
	}
	out.WriteString("\n## 问题与建议\n\n")
	if len(report.Issues) == 0 {
		out.WriteString("未发现阻断问题。\n")
	}
	for _, issue := range report.Issues {
		fmt.Fprintf(&out, "### %s · %s\n\n%s\n\n", issue.Code, issue.Severity, issue.Title)
		for _, suggestion := range issue.Suggestions {
			fmt.Fprintf(&out, "- %s\n", suggestion)
		}
	}
	return []byte(out.String())
}
