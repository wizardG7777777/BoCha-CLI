package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/pflag"
)

const version = "0.1.0"
const rootHelp = `bocha 0.1.0 — 博查搜索与结构化决策
用法: bocha <命令> [选项]

  web search     搜索网页及图片，可选语义重排
  ai search      搜索来源、模态卡和回答，支持 SSE
  rerank         对输入的文本候选重排
  jev decide     对共享上下文执行结构化决策
  jev models     查询 Jev 模型
  balance        查询账户余额
  auth set       在本机安全保存密钥
  auth status    查看密钥来源和尾号，--verify 可在线验证
  auth unset     移除本机保存的密钥

首次使用: bocha auth set，或配置环境变量 BOCHA_API_KEY。
运行 bocha <命令> --help 查看参数。`

type options struct {
	command, output, file, input, freshness             string
	stdin, raw, rerank, summary, answer, stream, verify bool
	count, retries                                      int
	timeout                                             time.Duration
	include, exclude                                    []string
	args                                                []string
}
type app struct {
	service   string
	ctx       context.Context
	in        *os.File
	out, diag io.Writer
	http      *http.Client
	api, jev  string
	key       string
}

func newApp(ctx context.Context) *app {
	return &app{service: "BochaCLI", ctx: ctx, in: os.Stdin, out: os.Stdout, diag: os.Stderr,
		http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		api:  "https://api.bocha.cn", jev: "https://jev.bocha.cn"}
}

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }
func usage(msg string) error       { return usageError{msg} }
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var u usageError
	if errors.As(err, &u) {
		return 2
	}
	return 1
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	a := newApp(ctx)
	err := a.run(os.Args[1:])
	cancel()
	if err != nil {
		msg := err.Error()
		if a.key != "" {
			msg = strings.ReplaceAll(msg, a.key, "[redacted]")
		}
		fmt.Fprintln(os.Stderr, msg)
	}
	os.Exit(exitCode(err))
}

var groups = map[string]string{"web": "search", "ai": "search", "jev": "decide models", "auth": "set status unset"}

func (a *app) run(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		_, e := fmt.Fprintln(a.out, rootHelp)
		return e
	}
	if args[0] == "--version" {
		_, e := fmt.Fprintln(a.out, version)
		return e
	}
	cmd := args[0]
	args = args[1:]
	if children, ok := groups[cmd]; ok {
		if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
			_, e := fmt.Fprintf(a.out, "bocha %s <%s>\n", cmd, strings.ReplaceAll(children, " ", "|"))
			return e
		}
		if !slices.Contains(strings.Fields(children), args[0]) {
			return usage("未知子命令，请使用 --help")
		}
		cmd += " " + args[0]
		args = args[1:]
	} else if cmd != "balance" && cmd != "rerank" {
		return usage("未知命令，请使用 bocha --help")
	}
	o := options{command: cmd}
	f := pflag.NewFlagSet(cmd, pflag.ContinueOnError)
	f.SetOutput(io.Discard)
	help := f.BoolP("help", "h", false, "显示用法")
	f.StringVar(&o.output, "output", "text", "输出格式 text、json，流式支持 jsonl")
	f.StringVar(&o.file, "output-file", "", "完成后将结果保存至文件")
	f.Bool("no-color", false, "关闭颜色（默认无颜色）")
	auth := strings.HasPrefix(cmd, "auth ")
	if !auth {
		f.BoolVar(&o.raw, "raw", false, "输出原始响应体")
	}
	if !auth || cmd == "auth status" {
		f.DurationVar(&o.timeout, "timeout", 60*time.Second, "每个远程步骤的总时限")
		f.IntVar(&o.retries, "max-retries", 0, "临时服务错误额外尝试次数（0–3）")
	}
	search := cmd == "web search" || cmd == "ai search"
	structured := cmd == "rerank" || cmd == "jev decide"
	if search || structured || cmd == "auth set" {
		f.BoolVar(&o.stdin, "stdin", false, "从标准输入读取")
	}
	if structured {
		f.StringVar(&o.input, "input", "", "JSON 请求文件")
	}
	if search {
		f.StringVar(&o.freshness, "freshness", "noLimit", "时间范围（Web 也接受日期及区间）")
		f.StringArrayVar(&o.include, "include", nil, "仅搜索这些域名，可重复")
		f.IntVar(&o.count, "count", 10, "请求数量 1–50")
	}
	switch cmd {
	case "web search":
		f.BoolVar(&o.summary, "summary", false, "请求长摘要")
		f.BoolVar(&o.rerank, "rerank", false, "额外调用重排接口")
		f.StringArrayVar(&o.exclude, "exclude", nil, "排除域名，可重复")
	case "ai search":
		f.BoolVar(&o.answer, "answer", true, "生成回答和追问")
		f.BoolVar(&o.stream, "stream", false, "流式返回")
	case "auth status":
		f.BoolVar(&o.verify, "verify", false, "通过余额接口在线验证")
	}
	if err := f.Parse(args); err != nil {
		return usage("选项有误，请使用 bocha " + cmd + " --help")
	}
	if *help {
		suffix := ""
		if search {
			suffix = " (<查询> | --stdin)"
		}
		if structured {
			suffix = " (--input <文件> | --stdin)"
		}
		_, e := fmt.Fprintf(a.out, "用法: bocha %s%s [选项]\n%s", cmd, suffix, f.FlagUsages())
		return e
	}
	o.args = f.Args()
	if !search && len(o.args) > 0 {
		return usage("此命令不接受位置参数")
	}
	if (!auth || cmd == "auth status") && (o.timeout <= 0 || o.retries < 0 || o.retries > 3) {
		return usage("timeout 必须为正，max-retries 范围为 0–3")
	}
	if o.raw && (f.Changed("output") || o.rerank) {
		return usage("--raw 与 --output 或 --rerank 互斥")
	}
	switch o.output {
	case "text":
	case "json":
		if o.stream || cmd == "auth set" || cmd == "auth unset" {
			return usage("此模式不支持 JSON")
		}
	case "jsonl":
		if !o.stream {
			return usage("JSONL 仅适用于 AI 流式响应")
		}
	default:
		return usage("未知输出格式")
	}
	return a.withOutput(o.file, func(w io.Writer) error {
		if auth {
			return a.auth(o, w)
		}
		body, err := a.payload(o)
		if err != nil {
			return err
		}
		cred, err := a.selected()
		if err != nil {
			return err
		}
		if cred.key == "" {
			return missingKey()
		}
		a.key = cred.key
		return a.business(o, body, w)
	})
}
func (a *app) withOutput(path string, fn func(io.Writer) error) error {
	if path == "" {
		return fn(a.out)
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".bocha-output-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = fn(f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
