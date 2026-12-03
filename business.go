package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

func (a *app) business(o options, p object, w io.Writer) error {
	url := map[string]string{"web search": a.api + "/v1/web-search", "ai search": a.api + "/v1/ai-search", "rerank": a.api + "/v1/rerank", "balance": a.api + "/v1/fund/remaining", "jev decide": a.jev + "/v1/systemone", "jev models": a.jev + "/v1/models"}[o.command]
	if o.stream {
		return a.stream(o, url, p, w)
	}
	var raw io.Writer
	if o.raw {
		raw = w
	}
	v, e := a.fetchJSON(o, url, p, o.command, raw)
	if e != nil {
		return e
	}
	if o.command == "rerank" {
		count := len(arr(p["documents"]))
		n := count
		if i, ok := integer(p["top_n"]); ok {
			n = i
		}
		if _, e = rankResults(v, count, n); e != nil {
			return e
		}
	}
	if o.raw {
		return nil
	}
	if o.rerank {
		a.rankPages(o, str(p["query"]), v)
	}
	if o.output == "json" {
		return writeJSON(w, v)
	}
	return render(o.command, v, w)
}

func rankResults(v object, count, expected int) ([]any, error) {
	rows := arr(obj(v["data"])["results"])
	if len(rows) != expected {
		return nil, fmt.Errorf("重排响应有 %d 项，预期 %d", len(rows), expected)
	}
	seen := make(map[int]bool)
	for _, raw := range rows {
		row := obj(raw)
		i, ok := integer(row["index"])
		_, score := row["relevance_score"].(json.Number)
		if !ok || i < 0 || i >= count || seen[i] || !score {
			return nil, errors.New("重排响应分数或索引无效")
		}
		seen[i] = true
	}
	return rows, nil
}
func (a *app) rankPages(o options, query string, response object) {
	pages := obj(obj(response["data"])["webPages"])
	items := arr(pages["value"])
	var texts []string
	var positions []int
	var empty []any
	for i, raw := range items {
		page := obj(raw)
		title := strings.TrimSpace(str(page["name"]))
		desc := strings.TrimSpace(str(page["snippet"]))
		if summary := strings.TrimSpace(str(page["summary"])); o.summary && summary != "" {
			desc = summary
		}
		s := strings.TrimSpace(title + "\n" + desc)
		if s == "" {
			empty = append(empty, raw)
			continue
		}
		positions = append(positions, i)
		texts = append(texts, s)
	}
	meta := object{"status": "skipped"}
	response["rerank"] = meta
	if len(texts) < 2 {
		return
	}
	p := object{"model": "gte-rerank", "query": query, "documents": texts}
	v, e := a.fetchJSON(o, a.api+"/v1/rerank", p, "rerank", nil)
	var ranks []any
	if e == nil {
		ranks, e = rankResults(v, len(texts), len(texts))
	}
	if e != nil {
		meta["status"] = "failed"
		fmt.Fprintln(a.diag, "网页重排失败，保留原顺序:", strings.ReplaceAll(e.Error(), a.key, "[redacted]"))
		return
	}
	sorted := make([]any, 0, len(items))
	scores := make([]object, 0, len(ranks))
	for _, raw := range ranks {
		rank := obj(raw)
		i, _ := integer(rank["index"])
		original := positions[i]
		sorted = append(sorted, items[original])
		scores = append(scores, object{"index": original, "relevance_score": rank["relevance_score"]})
	}
	pages["value"] = append(sorted, empty...)
	meta["status"] = "applied"
	meta["results"] = scores
	meta["log_id"] = v["log_id"]
	meta["model"] = obj(v["data"])["model"]
}
