package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

type invocation struct {
	output, diag string
	err          error
}

func execute(t *testing.T, handler http.HandlerFunc, input string, args ...string) invocation {
	t.Helper()
	a := newApp(context.Background())
	s := httptest.NewServer(handler)
	defer s.Close()
	a.api = s.URL
	a.jev = s.URL
	var out, diag bytes.Buffer
	a.out = &out
	a.diag = &diag
	path := filepath.Join(t.TempDir(), "stdin")
	if e := os.WriteFile(path, []byte(input), 0600); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	a.in = f
	e = a.run(args)
	return invocation{out.String(), diag.String(), e}
}
func noCall(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s", r.URL.Path)
		w.WriteHeader(500)
	}
}
func (r invocation) expect(t *testing.T, code int, contains string) {
	t.Helper()
	if exitCode(r.err) != code || !strings.Contains(r.output, contains) {
		t.Fatalf("exit=%d stdout=%q diag=%q err=%v", exitCode(r.err), r.output, r.diag, r.err)
	}
}
func TestUsageBeforeNetwork(t *testing.T) {
	t.Setenv("BOCHA_API_KEY", "example-key")
	for _, args := range [][]string{
		{"web", "search", "hello", "--stdin"}, {"ai", "search", "x", "--freshness", "2025-01-01"},
		{"ai", "search", "x", "--exclude", "a.cn"}, {"ai", "search", "x", "--stream", "--output", "json"},
		{"web", "search", "x", "--count", "51"}, {"web", "search", "x", "--raw", "--rerank"},
		{"rerank"}, {"jev", "decide", "--stdin", "--input", "x"}, {"balance", "--output", "jsonl"},
		{"rerank", "--stdin"}, {"auth", "set", "positional-fake-key"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) { execute(t, noCall(t), "{}{}", args...).expect(t, 2, "") })
	}
}
func TestSearchAndRerank(t *testing.T) {
	t.Setenv("BOCHA_API_KEY", "example-key")
	for _, scenario := range []string{"applied", "invalid", "retry", "skipped"} {
		t.Run(scenario, func(t *testing.T) {
			var calls []string
			handler := func(w http.ResponseWriter, r *http.Request) {
				calls = append(calls, r.URL.Path)
				if r.Header.Get("Authorization") != "Bearer example-key" {
					t.Error("missing auth")
				}
				var p object
				if e := json.NewDecoder(r.Body).Decode(&p); e != nil {
					t.Error(e)
				}
				switch r.URL.Path {
				case "/v1/web-search":
					if p["include"] != "a.cn,b.cn,c.cn" || p["exclude"] != "z.cn" || p["freshness"] != "2025-01-01..2025-02-01" || p["query"] != "任务" {
						t.Error(p)
					}
					rows := []object{{"unranked": true}, {"name": "A", "snippet": "short", "summary": "long", "extra": 99}, {"name": "B", "snippet": "fallback"}}
					if scenario == "skipped" {
						rows = rows[:2]
					}
					writeJSON(w, object{"code": 200, "data": object{"webPages": object{"value": rows}, "images": object{"value": []string{"preserved"}}}})
				case "/v1/rerank":
					docs := arr(p["documents"])
					first := "A\nshort"
					if scenario == "retry" {
						first = "A\nlong"
					}
					if len(docs) != 2 || docs[0] != first || docs[1] != "B\nfallback" {
						t.Error(docs)
					}
					if scenario == "retry" && len(calls) == 2 {
						w.Header().Set("Retry-After", "0")
						w.WriteHeader(429)
						return
					}
					last := 0
					if scenario == "invalid" {
						last = 1
					}
					writeJSON(w, object{"code": 200, "data": object{"model": "gte-rerank", "results": []object{{"index": 1, "relevance_score": 0.9}, {"index": last, "relevance_score": 0.1}}}})
				default:
					t.Error(r.URL.Path)
				}
			}
			args := []string{"web", "search", "--stdin", "--include", "a.cn,b.cn", "--include", "c.cn", "--exclude", "z.cn", "--freshness", "2025-01-01..2025-02-01", "--rerank", "--output", "json"}
			if scenario == "retry" {
				args = append(args, "--summary", "--max-retries", "1")
			}
			result := execute(t, handler, " 任务\n", args...)
			status := map[string]string{"applied": "applied", "invalid": "failed", "retry": "applied", "skipped": "skipped"}[scenario]
			result.expect(t, 0, status)
			v, e := decode([]byte(result.output))
			if e != nil {
				t.Fatal(e)
			}
			meta := obj(v["rerank"])
			data := obj(v["data"])
			rows := arr(obj(data["webPages"])["value"])
			if arr(obj(data["images"])["value"])[0] != "preserved" {
				t.Fatal("image lost")
			}
			if status == "applied" {
				index, _ := integer(obj(arr(meta["results"])[0])["index"])
				if str(obj(rows[0])["name"]) != "B" || index != 2 || obj(rows[2])["unranked"] != true || obj(rows[1])["extra"] == nil {
					t.Fatal(v)
				}
			} else if obj(rows[0])["unranked"] != true {
				t.Fatal("lost search order")
			}
			n := map[string]int{"applied": 2, "invalid": 2, "retry": 3, "skipped": 1}[scenario]
			if len(calls) != n || slices.Contains(calls[1:], "/v1/web-search") {
				t.Fatal(calls)
			}
		})
	}
}

func TestStreaming(t *testing.T) {
	t.Setenv("BOCHA_API_KEY", "example")
	prefix := ": heartbeat\r\n\r\ndata: {\"event\":\"message\",\"seq_id\":0,\"message\":{\"type\":\"answer\",\"content\":\"你\"}}\r\n\r\ndata: {\"event\":\"message\",\"seq_id\":0,\"message\":{\"type\":\"answer\",\"content\":\"好\"}}\n\n"
	for _, tc := range []struct {
		name, end   string
		code, lines int
	}{
		{"done", "data: {\"event\":\"done\"}\n\n", 0, 3}, {"error", "data: {\"event\":\"error\",\"error_information\":{\"code\":400}}\n\n", 1, 3}, {"eof", "", 1, 2}, {"invalid", "data: {\n\n", 1, 2}} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			handler := func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "text/event-stream")
				io.WriteString(w, prefix+tc.end)
			}
			args := []string{"ai", "search", "问题", "--stream", "--max-retries", "2"}
			result := execute(t, handler, "", append(args, "--output", "jsonl")...)
			result.expect(t, tc.code, "")
			if strings.Count(result.output, "\n") != tc.lines || calls != 1 {
				t.Fatal(result, calls)
			}
			if tc.code == 0 {
				execute(t, handler, "", args...).expect(t, 0, "你好")
				raw := execute(t, handler, "", append(args, "--raw")...)
				if raw.err != nil || raw.output != prefix+tc.end {
					t.Fatal(raw)
				}
			} else {
				path := filepath.Join(t.TempDir(), "saved")
				if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
					t.Fatal(err)
				}
				execute(t, handler, "", append(args, "--output-file", path)...).expect(t, 1, "")
				b, _ := os.ReadFile(path)
				if string(b) != "previous" {
					t.Fatal("partial output committed")
				}
			}
		})
	}
}
func TestStructuredRequests(t *testing.T) {
	t.Setenv("BOCHA_API_KEY", "example")
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/rerank":
			var p object
			json.NewDecoder(r.Body).Decode(&p)
			if p["model"] != "gte-rerank" {
				t.Error(p)
			}
			io.WriteString(w, `{"code":200,"data":{"results":[{"index":1,"relevance_score":0.85}]}}`)
		case "/v1/systemone":
			io.WriteString(w, `{"model":"m","answers":{"x":{"type":"noul","noul":0.25}},"usage":{},"metadata":{}}`)
		default:
			t.Error(r.URL.Path)
		}
	}
	execute(t, handler, `{"query":"q","documents":["a","a"],"top_n":1}`, "rerank", "--stdin").expect(t, 0, "index=1")
	execute(t, handler, `{"state":"context","questions":{"x":{"type":"noul"}}}`, "jev", "decide", "--stdin").expect(t, 0, "x\tnoul\t0.25")
	for _, input := range []string{`{"model":null,"query":"q","documents":["a"]}`, `{"query":"q","documents":["a"],"top_n":2}`} {
		execute(t, noCall(t), input, "rerank", "--stdin").expect(t, 2, "")
	}
	for _, input := range []string{`{"state":false,"questions":{"x":{"type":"noul"}}}`, `{"state":"x","questions":{"x":{"type":"choice","criteria":{"a":1}}}}`, `{"state":[],"questions":{"x":{"type":"score","criteria":[false]}}}`, strings.Repeat(" ", 262145)} {
		execute(t, noCall(t), input, "jev", "decide", "--stdin").expect(t, 2, "")
	}
}
func TestAuthLifecycle(t *testing.T) {
	keyring.MockInit()
	t.Setenv("BOCHA_API_KEY", "")
	args := []string{"auth", "status", "--output", "json"}
	empty := execute(t, noCall(t), "", args...)
	empty.expect(t, 0, `"source":"none"`)
	execute(t, noCall(t), "", append(args, "--verify")...).expect(t, 2, "not_checked")
	stored := "example-stored-key1234"
	execute(t, noCall(t), stored+"\n", "auth", "set", "--stdin").expect(t, 0, "已保存")
	execute(t, noCall(t), "\n", "auth", "set", "--stdin").expect(t, 2, "")
	r := execute(t, noCall(t), "", args...)
	r.expect(t, 0, "…1234")
	if strings.Contains(r.output, stored) {
		t.Fatal("unmasked credential")
	}
	t.Setenv("BOCHA_API_KEY", "example-environment-key5678")
	execute(t, noCall(t), "", args...).expect(t, 0, "…5678")
	for _, tc := range []struct {
		status, exit int
		state        string
	}{{200, 0, "verified"}, {401, 1, "rejected"}, {429, 1, "inconclusive"}} {
		count := 0
		h := func(w http.ResponseWriter, r *http.Request) {
			count++
			if r.URL.Path != "/v1/fund/remaining" || r.Header.Get("Authorization") != "Bearer example-environment-key5678" {
				t.Error("wrong route or credential")
			}
			w.WriteHeader(tc.status)
			io.WriteString(w, `{"success":true,"code":"200","data":{"remaining":0},"timestamp":1}`)
		}
		v := execute(t, h, "", append(args, "--verify")...)
		v.expect(t, tc.exit, tc.state)
		if count != 1 || strings.Contains(v.output, "remaining") {
			t.Fatal(v)
		}
	}
	execute(t, noCall(t), "", "auth", "unset").expect(t, 0, "BOCHA_API_KEY")
	execute(t, noCall(t), "", "auth", "unset").expect(t, 0, "已移除")
	keyring.MockInitWithError(errors.New("unavailable"))
	execute(t, noCall(t), "", args...).expect(t, 0, "…5678")
	t.Setenv("BOCHA_API_KEY", "")
	execute(t, noCall(t), "", args...).expect(t, 1, `"source":"keyring"`)
}
func TestBalancePrecisionAndRaw(t *testing.T) {
	t.Setenv("BOCHA_API_KEY", "test")
	const body = `{"code":"200","success":true,"data":{"remaining":9999999999999999.99},"unknown":null}`
	h := func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }
	execute(t, h, "", "balance").expect(t, 0, "9999999999999999.99 元")
	r := execute(t, h, "", "balance", "--raw")
	if r.err != nil || r.output != body {
		t.Fatal(r)
	}
}

func TestSourceViewsAndFiles(t *testing.T) {
	t.Setenv("BOCHA_API_KEY", "example")
	card := `{"code":200,"messages":[{"type":"source","content_type":"weather_china_v2","content":"{\"city\":\"杭州\"}"},{"type":"source","content_type":"future_card","content":"opaque"},{"type":"source","content_type":"webpage","content":"{\"value\":[{\"name\":\"来源\",\"url\":\"https://example.org\"}]}"}]}`
	h := func(w http.ResponseWriter, r *http.Request) {
		var p object
		json.NewDecoder(r.Body).Decode(&p)
		if p["answer"] != false {
			t.Error(p)
		}
		io.WriteString(w, card)
	}
	args := []string{"ai", "search", "杭州", "--answer=false"}
	r := execute(t, h, "", args...)
	for _, s := range []string{"杭州", "future_card", "opaque", "https://example.org"} {
		r.expect(t, 0, s)
	}
	path := filepath.Join(t.TempDir(), "结果.json")
	result := execute(t, h, "", append(args, "--output-file", path, "--output", "json")...)
	result.expect(t, 0, "")
	b, e := os.ReadFile(path)
	if e != nil || result.output != "" {
		t.Fatal("file output", e)
	}
	var got, want any
	json.Unmarshal(b, &got)
	json.Unmarshal([]byte(card), &want)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("unknown fields lost")
	}
}
func TestIncompleteReplies(t *testing.T) {
	t.Setenv("BOCHA_API_KEY", "example")
	for _, tc := range []struct {
		args         []string
		input, reply string
	}{
		{[]string{"web", "search", "x"}, "", `{"code":200}`},
		{[]string{"ai", "search", "x"}, "", `{"code":200}`},
		{[]string{"rerank", "--stdin"}, `{"query":"x","documents":["1","2"],"top_n":1}`, `{"code":200,"data":{"results":[{"index":2,"relevance_score":0.5}]}}`},
		{[]string{"jev", "decide", "--stdin"}, `{"state":"s","questions":{"q":{"type":"noul"}}}`, `{"answers":{}}`},
	} {
		execute(t, func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, tc.reply) }, tc.input, tc.args...).expect(t, 1, "")
	}
}
func TestSearchEmptyAndCredentialErrors(t *testing.T) {
	t.Setenv("BOCHA_API_KEY", "sample")
	h := func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"code":200,"data":{"webPages":{"value":[]},"images":null}}`)
	}
	execute(t, h, "", "web", "search", "x").expect(t, 0, "无搜索结果")
	keyring.MockInitWithError(errors.New("locked"))
	t.Setenv("BOCHA_API_KEY", "bad value")
	execute(t, noCall(t), "", "auth", "status", "--output", "json").expect(t, 2, `"source":"env"`)
	t.Setenv("BOCHA_API_KEY", "")
	execute(t, noCall(t), "example", "auth", "set", "--stdin").expect(t, 1, "")
}
