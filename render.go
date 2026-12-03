package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/big"
	"slices"
	"strings"
)

func first(m object, keys ...string) string {
	for _, k := range keys {
		if s := str(m[k]); s != "" {
			return s
		}
	}
	return ""
}
func webItem(m object) string {
	values := []string{}
	for _, s := range []string{first(m, "name", "title"), str(m["url"]), str(m["datePublished"]), first(m, "summary", "snippet")} {
		if s != "" {
			values = append(values, s)
		}
	}
	return strings.Join(values, "\n")
}
func mediaItem(m object) string {
	var parts []string
	for _, k := range []string{"name", "hostPageUrl", "contentUrl", "thumbnailUrl"} {
		if s := str(m[k]); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n")
}
func sourceText(kind, content string) string {
	switch kind {
	case "webpage", "image", "video":
	default:
		return content
	}
	v, e := decode([]byte(content))
	if e != nil {
		return content
	}
	items, ok := v["value"].([]any)
	if !ok {
		items = []any{v}
	}
	var lines []string
	for _, raw := range items {
		m := obj(raw)
		s := ""
		switch kind {
		case "webpage":
			s = webItem(m)
		case "image", "video":
			s = mediaItem(m)
		}
		if s == "" && len(m) > 0 {
			b, _ := json.Marshal(raw)
			s = string(b)
		}
		if s != "" {
			lines = append(lines, s)
		}
	}
	return strings.Join(lines, "\n")
}
func messageText(m object) string {
	content := str(m["content"])
	switch str(m["type"]) {
	case "answer":
		return content
	case "follow_up":
		return "\n追问：" + content + "\n"
	case "source":
		kind := str(m["content_type"])
		s := sourceText(kind, content)
		if s == "" {
			return ""
		}
		return fmt.Sprintf("\n[%s] %s\n", kind, s)
	default:
		return content
	}
}
func render(kind string, v object, w io.Writer) error {
	var b strings.Builder
	data := obj(v["data"])
	switch kind {
	case "web search":
		for _, raw := range arr(obj(data["webPages"])["value"]) {
			fmt.Fprintln(&b, webItem(obj(raw)))
		}
		for _, raw := range arr(obj(data["images"])["value"]) {
			fmt.Fprintln(&b, "[图片]", mediaItem(obj(raw)))
		}
	case "ai search":
		for _, raw := range arr(v["messages"]) {
			fmt.Fprint(&b, messageText(obj(raw)))
		}
	case "rerank":
		for i, raw := range arr(data["results"]) {
			m := obj(raw)
			fmt.Fprintf(&b, "%d. index=%v  score=%v", i+1, m["index"], m["relevance_score"])
			if s := str(obj(m["document"])["text"]); s != "" {
				fmt.Fprint(&b, "  ", s)
			}
			b.WriteByte('\n')
		}
	case "jev models":
		for _, raw := range arr(v["models"]) {
			m := obj(raw)
			fmt.Fprintf(&b, "%s\t%s\t%s\n", str(m["name"]), str(m["release_date"]), str(m["description"]))
		}
	case "jev decide":
		answers := obj(v["answers"])
		for _, id := range slices.Sorted(maps.Keys(answers)) {
			m := obj(answers[id])
			k := str(m["type"])
			fmt.Fprintf(&b, "%s\t%s\t%v\n", id, k, m[k])
		}
	case "balance":
		n := data["remaining"].(json.Number)
		// Format the decimal value without converting large account balances to float64.
		amount, e := decimalAmount(n)
		if e != nil {
			return e
		}
		fmt.Fprintf(&b, "余额：%s 元", amount)
	}
	result := strings.TrimSpace(b.String())
	if result == "" {
		result = "无结果"
		if kind == "web search" || kind == "ai search" {
			result = "无搜索结果"
		}
	}
	_, e := fmt.Fprintln(w, result)
	return e
}

func decimalAmount(n json.Number) (string, error) {
	r, ok := new(big.Rat).SetString(n.String())
	if !ok {
		return "", errors.New("无效的余额")
	}
	return r.FloatString(2), nil
}
