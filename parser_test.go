package main

import (
	"testing"
	"time"
)

func TestParseGoroutineStacks(t *testing.T) {
	now := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	dump := `goroutine 1 [running]:
main.runApp()
	/app/runr.go:50 +0x123

goroutine 42 [chan receive, 5 minutes]:
main.runServer.func1(0xc000123456)
	/app/runr.go:85 +0x45

goroutine 99 [select]:
net/http.(*Server).Serve(0xc000200000, {0x1234, 0xc000200001})
	/usr/local/go/src/net/http/server.go:3000 +0x200
`

	got := parseGoroutineStacks(dump, now)
	if len(got) != 3 {
		t.Fatalf("expected 3 goroutines, got %d", len(got))
	}

	if got[0].ID != "1" || got[0].State != "running" || got[0].WaitReason != "" || got[0].Function != "main.runApp" {
		t.Errorf("unexpected goroutine[0]: %+v", got[0])
	}
	if got[1].ID != "42" || got[1].State != "chan receive" || got[1].WaitReason != "5 minutes" || got[1].Function != "main.runServer.func1" {
		t.Errorf("unexpected goroutine[1]: %+v", got[1])
	}
	if got[2].ID != "99" || got[2].State != "select" || got[2].WaitReason != "" || got[2].Function != "net/http.(*Server).Serve" {
		t.Errorf("unexpected goroutine[2]: %+v", got[2])
	}
	for i, g := range got {
		if !g.CreatedAt.Equal(now) {
			t.Errorf("goroutine[%d] CreatedAt = %v, want %v", i, g.CreatedAt, now)
		}
	}
}

func TestCollectGoroutines(t *testing.T) {
	gs := collectGoroutines()
	if len(gs) == 0 {
		t.Fatal("expected at least 1 goroutine from runtime.Stack")
	}
	for _, g := range gs {
		if g.ID == "" || g.State == "" {
			t.Errorf("invalid goroutine entry: %+v", g)
		}
	}
}
