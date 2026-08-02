package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hyp1202/ai-deploy/doctor"
)

func main() {
	arguments := os.Args[1:]
	if len(arguments) > 0 {
		if arguments[0] != "doctor" {
			fmt.Fprintln(os.Stderr, "当前公开版本只支持：ai-deploy doctor")
			os.Exit(2)
		}
		arguments = arguments[1:]
	}
	flags := flag.NewFlagSet("doctor", flag.ExitOnError)
	project := flags.String("project", ".", "项目目录")
	output := flags.String("output", "doctor-report.json", "JSON 报告路径")
	markdown := flags.String("markdown", "doctor-report.md", "Markdown 报告路径")
	local := flags.Bool("local", false, "仅生成本地报告（默认）")
	online := flags.Bool("online", false, "同时生成私密在线报告")
	onlineRequired := flags.Bool("online-required", false, "在线报告失败时返回非零退出码")
	format := flags.String("format", "all", "报告格式：json、markdown 或 all")
	nonInteractive := flags.Bool("non-interactive", false, "禁止交互")
	acceptPrivacy := flags.String("accept-privacy-version", "", "非交互在线模式接受的隐私版本")
	serverURL := flags.String("server", defaultServerURL(), "在线报告服务地址")
	channel := flags.String("channel", "direct", "来源渠道")
	campaign := flags.String("campaign", "", "活动标识")
	if err := flags.Parse(arguments); err != nil {
		os.Exit(2)
	}
	if *local && *online {
		fmt.Fprintln(os.Stderr, "--local 与 --online 不能同时使用")
		os.Exit(2)
	}
	if *onlineRequired && !*online {
		fmt.Fprintln(os.Stderr, "--online-required 必须与 --online 同时使用")
		os.Exit(2)
	}
	if *format != "json" && *format != "markdown" && *format != "all" {
		fmt.Fprintln(os.Stderr, "--format 只允许 json、markdown 或 all")
		os.Exit(2)
	}
	report, err := doctor.Scan(*project, doctor.DefaultOptions())
	if err != nil {
		fmt.Fprintln(os.Stderr, "检测失败：", err)
		os.Exit(1)
	}
	jsonReport, err := doctor.JSON(report)
	if err != nil {
		fmt.Fprintln(os.Stderr, "报告生成失败：", err)
		os.Exit(1)
	}
	if *format == "json" || *format == "all" {
		if err = writePrivate(*output, jsonReport); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if *format == "markdown" || *format == "all" {
		if err = writePrivate(*markdown, doctor.Markdown(report)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Printf("Doctor 完成：%s 级（%s）\nJSON：%s\nMarkdown：%s\n", report.Level, report.Result, *output, *markdown)
	if !*online {
		return
	}
	if !confirmPrivacy(*nonInteractive, *acceptPrivacy) {
		fmt.Println("已保留本地报告，未上传任何扫描摘要。")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	receipt, uploadErr := doctor.CreateOnlineReport(ctx, *project, report, doctor.OnlineOptions{
		ServerURL: *serverURL, Channel: *channel, Campaign: *campaign,
	})
	cancel()
	if uploadErr != nil {
		fmt.Fprintf(os.Stderr, "在线报告创建失败，本地报告已安全保留：%v\n", uploadErr)
		if *onlineRequired {
			os.Exit(5)
		}
		return
	}
	receiptPath, receiptErr := doctor.WriteOnlineReceipt(filepath.Dir(*output), receipt)
	if receiptErr != nil {
		fmt.Fprintf(os.Stderr, "在线报告已创建，但访问凭证写入失败：%v\n", receiptErr)
		if *onlineRequired {
			os.Exit(5)
		}
		return
	}
	fmt.Printf("在线报告：%s\n访问凭证：%s（权限 0600，请勿分享）\n", receipt.ReportURL, receiptPath)
}

func defaultServerURL() string {
	if value := strings.TrimSpace(os.Getenv("AIDEPLOY_SERVER_URL")); value != "" {
		return value
	}
	return "https://www.leshengtongpro.cn"
}

func confirmPrivacy(nonInteractive bool, accepted string) bool {
	fmt.Println("在线隐私说明：只上传项目结构摘要、依赖名称、技术栈和扫描统计。")
	fmt.Println("不会上传完整源码、配置值、密码、Token、API Key、Cookie、SSH 私钥或业务数据。")
	if strings.TrimSpace(accepted) == doctor.PrivacyVersion {
		return true
	}
	if nonInteractive {
		fmt.Fprintf(os.Stderr, "非交互在线模式必须增加 --accept-privacy-version %s\n", doctor.PrivacyVersion)
		return false
	}
	fmt.Print("请选择：1 只生成本地报告；2 同时生成在线报告；3 取消检测：")
	value, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(value) == "2"
}

func writePrivate(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}
