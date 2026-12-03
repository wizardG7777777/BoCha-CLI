package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Exercise a real OS credential store only when explicitly requested. Each child
// starts a fresh CLI process and operates on a unique disposable service name.
func TestNativeKeyring(t *testing.T) {
	if os.Getenv("BOCHA_TEST_NATIVE_KEYRING") != "1" {
		t.Skip("requires an available native credential store")
	}
	service := fmt.Sprintf("BochaCLI-test-%d-%d", os.Getpid(), time.Now().UnixNano())
	run := func(input string, args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		argv := append([]string{"-test.run=^TestNativeCredentialProcess$", "--"}, args...)
		cmd := exec.CommandContext(ctx, os.Args[0], argv...)
		cmd.Env = append(os.Environ(), "BOCHA_TEST_SERVICE="+service, "BOCHA_API_KEY=")
		cmd.Stdin = strings.NewReader(input)
		output, err := cmd.CombinedOutput()
		return string(output), err
	}
	t.Cleanup(func() {
		if _, e := run("", "auth", "unset"); e != nil {
			t.Error("cleanup:", e)
		}
	})
	for _, key := range []string{"disposable-key-1111", "disposable-key-2222"} {
		if s, e := run(key+"\n", "auth", "set", "--stdin"); e != nil || strings.Contains(s, key) {
			t.Fatal("set failed or exposed input:", e)
		}
		s, e := run("", "auth", "status", "--output", "json")
		if e != nil || strings.Contains(s, key) || !strings.Contains(s, "…"+key[len(key)-4:]) {
			t.Fatal("cross-process lookup failed:", e)
		}
	}
	if _, e := run("", "auth", "unset"); e != nil {
		t.Fatal(e)
	}
	s, e := run("", "auth", "status", "--output", "json")
	if e != nil || !strings.Contains(s, "\"none\"") {
		t.Fatal("item still present:", e)
	}
}
func TestNativeCredentialProcess(t *testing.T) {
	id := os.Getenv("BOCHA_TEST_SERVICE")
	if !strings.HasPrefix(id, "BochaCLI-test-") {
		t.Skip("child process only")
	}
	a := newApp(context.Background())
	a.service = id
	for i, arg := range os.Args {
		if arg == "--" {
			if err := a.run(os.Args[i+1:]); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("missing command")
}
