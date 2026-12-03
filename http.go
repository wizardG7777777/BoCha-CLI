package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type httpFailure struct {
	status  int
	message string
}

func (e *httpFailure) Error() string { return fmt.Sprintf("HTTP %d: %s", e.status, e.message) }
func statusOf(err error) int {
	var h *httpFailure
	if errors.As(err, &h) {
		return h.status
	}
	return 0
}

func retryDelay(r *http.Response, attempt int) time.Duration {
	value := r.Header.Get("Retry-After")
	if n, e := strconv.ParseUint(value, 10, 32); e == nil {
		return time.Duration(n) * time.Second
	}
	if t, e := http.ParseTime(value); e == nil {
		return max(0, time.Until(t))
	}
	return time.Second << attempt
}
func (a *app) request(o options, url string, p object, handle func(*http.Response) error) error {
	ctx, cancel := context.WithTimeout(a.ctx, o.timeout)
	defer cancel()
	var body []byte
	method := "GET"
	if p != nil {
		var e error
		body, e = json.Marshal(p)
		if e != nil {
			return e
		}
		method = "POST"
	}
	for attempt := 0; ; attempt++ {
		req, e := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
		if e != nil {
			return e
		}
		req.Header.Set("Authorization", "Bearer "+a.key)
		if p != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, e := a.http.Do(req)
		if e != nil {
			return e
		}
		retry := false
		switch resp.StatusCode {
		case 429, 500, 502, 503, 504:
			retry = true
		case 529:
			retry = strings.HasPrefix(url, a.jev+"/")
		}
		if retry && attempt < o.retries {
			delay := retryDelay(resp, attempt)
			deadline, _ := ctx.Deadline()
			if time.Until(deadline) > delay {
				resp.Body.Close()
				fmt.Fprintf(a.diag, "HTTP %d，%s 后重试该步骤\n", resp.StatusCode, delay)
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(delay):
				}
				continue
			}
		}
		defer resp.Body.Close()
		return handle(resp)
	}
}
func responseError(r *http.Response, b []byte) error {
	v, _ := decode(b)
	var parts []string
	for _, k := range []string{"code", "msg", "message", "detail", "log_id"} {
		if value := v[k]; value != nil {
			parts = append(parts, k+"="+fmt.Sprint(value))
		}
	}
	for _, k := range []string{"X-Bocha-Request-Id", "X-Request-Id"} {
		if s := r.Header.Get(k); s != "" {
			parts = append(parts, k+"="+s)
		}
	}
	msg := strings.Join(parts, " ")
	if len(msg) > 2048 {
		msg = msg[:2048]
	}
	return &httpFailure{r.StatusCode, msg}
}
func (a *app) fetchJSON(o options, url string, p object, kind string, raw io.Writer) (object, error) {
	var result object
	e := a.request(o, url, p, func(r *http.Response) error {
		b, e := io.ReadAll(r.Body)
		if e != nil {
			return e
		}
		if raw != nil {
			if _, e = raw.Write(b); e != nil {
				return e
			}
		}
		if r.StatusCode/100 != 2 {
			return responseError(r, b)
		}
		result, e = decode(b)
		if e != nil {
			return fmt.Errorf("响应解码失败: %w", e)
		}
		valid := true
		switch kind {
		case "balance":
			_, amount := obj(result["data"])["remaining"].(json.Number)
			valid = result["success"] == true && result["code"] == "200" && amount
		case "jev models":
			valid = arr(result["models"]) != nil
		case "jev decide":
			answers := obj(result["answers"])
			for id, raw := range obj(p["questions"]) {
				kind := str(obj(raw)["type"])
				answer := obj(answers[id])
				if answer["type"] != kind || answer[kind] == nil {
					valid = false
					break
				}
			}
		default:
			code, ok := integer(result["code"])
			if kind == "ai search" {
				valid = arr(result["messages"]) != nil
			} else {
				valid = obj(result["data"]) != nil
			}
			valid = valid && ok && code == 200
		}
		if !valid {
			return responseError(r, b)
		}
		return nil
	})
	return result, e
}
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
