package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zalando/go-keyring"
	"golang.org/x/term"
)

const account = "default"

type credential struct{ source, key string }

func missingKey() error {
	return usage("未配置密钥。请运行 bocha auth set 或设置 BOCHA_API_KEY")
}
func validKey(s string) bool {
	return s != "" && utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
}
func (a *app) selected() (credential, error) {
	c := credential{source: "env", key: os.Getenv("BOCHA_API_KEY")}
	if c.key == "" {
		c.source = "keyring"
		k, e := keyring.Get(a.service, account)
		if errors.Is(e, keyring.ErrNotFound) {
			return credential{source: "none"}, nil
		}
		if e != nil {
			return c, errors.New("系统凭据库不可读，可向进程提供 BOCHA_API_KEY")
		}
		c.key = k
	}
	if !validKey(c.key) {
		return credential{source: c.source}, usage("生效来源 " + c.source + " 的密钥格式无效")
	}
	return c, nil
}
func hint(key string) any {
	if key == "" {
		return nil
	}
	r := []rune(key)
	if len(r) <= 8 {
		return "••••"
	}
	return "…" + string(r[len(r)-4:])
}

// A terminal password read can remain blocked after SIGINT. Preserve the
// original terminal settings so canceling the prompt also restores echo.
func (a *app) readPassword() ([]byte, error) {
	fd := int(a.in.Fd())
	initial, err := term.GetState(fd)
	if err != nil {
		return nil, err
	}
	type result struct {
		value []byte
		err   error
	}
	done := make(chan result, 1)
	go func() {
		value, err := term.ReadPassword(fd)
		done <- result{value, err}
	}()
	select {
	case <-a.ctx.Done():
		if err := term.Restore(fd, initial); err != nil {
			return nil, err
		}
		return nil, a.ctx.Err()
	case r := <-done:
		return r.value, r.err
	}
}
func (a *app) auth(o options, w io.Writer) error {
	switch o.command {
	case "auth set":
		var b []byte
		var e error
		if o.stdin {
			b, e = io.ReadAll(io.LimitReader(a.in, 65537))
		} else {
			if !term.IsTerminal(int(a.in.Fd())) {
				return usage("需要交互终端，管道请使用 --stdin")
			}
			fmt.Fprint(a.diag, "博查 API Key（隐藏输入）: ")
			b, e = a.readPassword()
			fmt.Fprintln(a.diag)
		}
		if e != nil {
			return errors.New("读取密钥失败")
		}
		s := strings.TrimSuffix(string(b), "\n")
		s = strings.TrimSuffix(s, "\r")
		if len(b) > 65536 || !validKey(s) {
			return usage("需要单行非空密钥")
		}
		if e = keyring.Set(a.service, account, s); e != nil {
			return errors.New("系统凭据库保存失败，可设置 BOCHA_API_KEY")
		}
		return authMessage(w, "已保存至当前用户的系统凭据库")
	case "auth unset":
		e := keyring.Delete(a.service, account)
		if e != nil && !errors.Is(e, keyring.ErrNotFound) {
			return errors.New("系统凭据库删除失败")
		}
		return authMessage(w, "本机保存项已移除")
	default:
		c, e := a.selected()
		state := "not_checked"
		if o.verify && e == nil {
			if c.key == "" {
				e = missingKey()
			} else {
				a.key = c.key
				_, e = a.fetchJSON(o, a.api+"/v1/fund/remaining", nil, "balance", nil)
				switch {
				case e == nil:
					state = "verified"
				case statusOf(e) == http.StatusUnauthorized:
					state = "rejected"
				default:
					state = "inconclusive"
				}
			}
		}
		var outputErr error
		if o.output == "json" {
			outputErr = writeJSON(w, object{"source": c.source, "key_hint": hint(c.key), "verification": state})
		} else {
			source := map[string]string{"none": "未配置", "env": "环境变量 BOCHA_API_KEY", "keyring": "系统凭据库"}[c.source]
			tail, _ := hint(c.key).(string)
			label := map[string]string{"verified": "余额接口验证成功", "not_checked": "未联网验证", "rejected": "鉴权被拒绝", "inconclusive": "未能确认"}[state]
			_, outputErr = fmt.Fprintln(w, strings.TrimSpace(source+" "+tail)+"，"+label)
		}
		if outputErr != nil {
			return outputErr
		}
		if e != nil && o.verify && c.key != "" {
			if status := statusOf(e); status != 0 {
				return fmt.Errorf("余额接口验证失败 (%s, HTTP %d)", state, status)
			}
			return fmt.Errorf("余额接口验证未完成: %w", e)
		}
		return e
	}
}
func authMessage(w io.Writer, msg string) error {
	if os.Getenv("BOCHA_API_KEY") != "" {
		msg += "。当前生效来源仍为 BOCHA_API_KEY"
	}
	_, err := fmt.Fprintln(w, msg)
	return err
}
