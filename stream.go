package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func (a *app) stream(o options, url string, p object, w io.Writer) error {
	return a.request(o, url, p, func(r *http.Response) error {
		var reader io.Reader = r.Body
		if o.raw {
			reader = io.TeeReader(reader, w)
		}
		if r.StatusCode/100 != 2 {
			b, e := io.ReadAll(reader)
			if e != nil {
				return e
			}
			return responseError(r, b)
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "text/event-stream") {
			b, e := io.ReadAll(reader)
			if e != nil {
				return e
			}
			return fmt.Errorf("预期 SSE 响应: %w", responseError(r, b))
		}
		return readEvents(reader, func(b []byte) (bool, error) {
			event, e := decode(b)
			if e != nil {
				return false, fmt.Errorf("无效 SSE 数据: %w", e)
			}
			if !o.raw && o.output == "jsonl" {
				if e = writeJSON(w, event); e != nil {
					return false, e
				}
			}
			switch str(event["event"]) {
			case "done":
				if !o.raw && o.output == "text" {
					_, e = fmt.Fprintln(w)
				}
				return true, e
			case "error":
				return false, fmt.Errorf("SSE 错误: %v", event["error_information"])
			case "message":
				if !o.raw && o.output == "text" {
					_, e = io.WriteString(w, messageText(obj(event["message"])))
				}
			}
			return false, e
		})
	})
}
func readEvents(r io.Reader, consume func([]byte) (bool, error)) error {
	reader := bufio.NewReader(r)
	var data bytes.Buffer
	for {
		line, e := reader.ReadString('\n')
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if line == "" && data.Len() > 0 {
			done, err := consume(bytes.TrimSuffix(data.Bytes(), []byte("\n")))
			data.Reset()
			if err != nil {
				return err
			}
			if done {
				return nil
			}
		} else if line == "data" || strings.HasPrefix(line, "data:") {
			payload := strings.TrimPrefix(strings.TrimPrefix(line, "data"), ":")
			data.WriteString(strings.TrimPrefix(payload, " "))
			data.WriteByte('\n')
		}
		if e != nil {
			if errors.Is(e, io.EOF) {
				return errors.New("SSE 在 done 前中断")
			}
			return e
		}
	}
}
