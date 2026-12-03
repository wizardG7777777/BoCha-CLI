package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type object = map[string]any

func obj(v any) object { m, _ := v.(map[string]any); return m }
func arr(v any) []any  { s, _ := v.([]any); return s }
func str(v any) string { s, _ := v.(string); return s }
func integer(v any) (int, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	i, e := strconv.Atoi(n.String())
	return i, e == nil
}
func decode(b []byte) (object, error) {
	if !json.Valid(b) || !utf8.Valid(b) {
		return nil, fmt.Errorf("需要一个完整的 UTF-8 JSON 对象")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v object
	if e := d.Decode(&v); e != nil || v == nil {
		return nil, fmt.Errorf("需要 JSON 对象")
	}
	return v, nil
}
func domainList(items []string) (string, error) {
	var out []string
	for _, item := range items {
		for _, v := range strings.Split(strings.ReplaceAll(item, "|", ","), ",") {
			v = strings.TrimSpace(v)
			if v == "" {
				return "", usage("域名不能为空")
			}
			out = append(out, v)
		}
	}
	if len(out) > 100 {
		return "", usage("每个站点选项最多 100 个域名")
	}
	return strings.Join(out, ","), nil
}
func validFresh(s string, web bool) bool {
	switch s {
	case "noLimit", "oneDay", "oneWeek", "oneMonth", "oneYear":
		return true
	}
	if !web {
		return false
	}
	dates := strings.Split(s, "..")
	if len(dates) > 2 {
		return false
	}
	for _, date := range dates {
		if _, e := time.Parse("2006-01-02", date); e != nil {
			return false
		}
	}
	return dates[0] <= dates[len(dates)-1]
}
func (a *app) payload(o options) (object, error) {
	switch o.command {
	case "web search", "ai search":
		if (o.stdin && len(o.args) != 0) || (!o.stdin && len(o.args) != 1) {
			return nil, usage("提供一个查询或 --stdin")
		}
		if o.count < 1 || o.count > 50 || !validFresh(o.freshness, o.command == "web search") {
			return nil, usage("无效的 --count 或 --freshness")
		}
		p := object{"freshness": o.freshness, "count": o.count}
		for k, list := range map[string][]string{"include": o.include, "exclude": o.exclude} {
			s, e := domainList(list)
			if e != nil {
				return nil, e
			}
			if s != "" {
				p[k] = s
			}
		}
		var query string
		if o.stdin {
			b, e := io.ReadAll(a.in)
			if e != nil {
				return nil, e
			}
			query = string(b)
		} else {
			query = o.args[0]
		}
		query = strings.TrimSpace(query)
		if query == "" || !utf8.ValidString(query) {
			return nil, usage("查询必须为非空 UTF-8 文本")
		}
		p["query"] = query
		if o.command == "web search" {
			p["summary"] = o.summary
		} else {
			p["answer"] = o.answer
			p["stream"] = o.stream
		}
		return p, nil
	case "rerank", "jev decide":
		if o.stdin == (o.input != "") {
			return nil, usage("请选择 --input <文件> 或 --stdin")
		}
		var r io.Reader = a.in
		if o.input != "" {
			f, e := os.Open(o.input)
			if e != nil {
				return nil, e
			}
			defer f.Close()
			r = f
		}
		if o.command == "jev decide" {
			r = io.LimitReader(r, 262145)
		}
		b, e := io.ReadAll(r)
		if e != nil {
			return nil, e
		}
		if o.command == "jev decide" && len(b) > 262144 {
			return nil, usage("Jev 请求超过 256 KiB")
		}
		p, e := decode(b)
		if e != nil {
			return nil, usage(e.Error())
		}
		if o.command == "rerank" {
			e = validateRank(p)
		} else {
			e = validateJev(p)
		}
		return p, e
	default:
		return nil, nil
	}
}
func known(p object, allowed ...string) bool {
	for k := range p {
		found := false
		for _, a := range allowed {
			if k == a {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
func validateRank(p object) error {
	if !known(p, "model", "query", "documents", "top_n", "return_documents") {
		return usage("未知重排字段")
	}
	if _, ok := p["model"]; !ok {
		p["model"] = "gte-rerank"
	}
	if strings.TrimSpace(str(p["model"])) == "" || strings.TrimSpace(str(p["query"])) == "" {
		return usage("重排需要非空 model 和 query")
	}
	docs := arr(p["documents"])
	if len(docs) < 1 || len(docs) > 50 {
		return usage("documents 必须包含 1–50 条文本")
	}
	for _, v := range docs {
		if _, ok := v.(string); !ok {
			return usage("documents 仅接受字符串")
		}
	}
	if v, ok := p["top_n"]; ok {
		i, valid := integer(v)
		if !valid || i < 1 || i > len(docs) {
			return usage("top_n 超出候选范围")
		}
	}
	if v, ok := p["return_documents"]; ok {
		if _, valid := v.(bool); !valid {
			return usage("return_documents 必须是布尔值")
		}
	}
	return nil
}
func contextValue(v any) bool {
	switch v.(type) {
	case string, []any, map[string]any:
		return true
	}
	return false
}
func validateJev(p object) error {
	if !known(p, "model", "state", "questions") || !contextValue(p["state"]) {
		return usage("Jev 需要有效的 state 和 questions")
	}
	if v, ok := p["model"]; ok && str(v) == "" {
		return usage("model 必须为非空字符串")
	}
	qs := obj(p["questions"])
	if len(qs) < 1 || len(qs) > 32 {
		return usage("questions 须含 1–32 个问题")
	}
	total := 0
	for _, raw := range qs {
		q := obj(raw)
		if !known(q, "type", "criteria", "instructions") {
			return usage("未知 Jev 问题字段")
		}
		if v := q["instructions"]; v != nil && (!contextValue(v) || utf8.RuneCountInString(str(v)) > 8192) {
			return usage("instructions 类型或长度无效")
		}
		switch str(q["type"]) {
		case "choice":
			n := len(obj(q["criteria"]))
			if n < 2 || n > 255 {
				return usage("choice 需要 2–255 个候选")
			}
			total += n
		case "score":
			cs := arr(q["criteria"])
			if len(cs) < 1 || len(cs) > 10 {
				return usage("score 需要 1–10 个等级")
			}
			for _, c := range cs {
				if !contextValue(c) {
					return usage("无效的评分等级")
				}
			}
			total += len(cs)
		case "noul":
			if v := q["criteria"]; v != nil {
				m := obj(v)
				if m == nil || !known(m, "true", "false") {
					return usage("无效的 noul criteria")
				}
				for _, c := range m {
					if c != nil && !contextValue(c) {
						return usage("无效的 noul 描述")
					}
				}
			}
			total += 2
		default:
			return usage("问题类型应为 choice、score 或 noul")
		}
	}
	if total > 1024 {
		return usage("候选总数超过 1024")
	}
	return nil
}
