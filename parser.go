package main

import (
	"runtime"
	"strings"
	"sync"
	"time"
)

const sz = 65536

var stackBufPool = sync.Pool{
	New: func() any { return new(make([]byte, sz)) },
}

func collectGoroutines() []Goroutine {
	bp := stackBufPool.Get().(*[]byte)
	buf := *bp
	for {
		if n := runtime.Stack(buf, true); n < len(buf) {
			gs := parseGoroutineStacks(string(buf[:n]), time.Now().UTC())
			*bp = buf
			stackBufPool.Put(bp)
			return gs
		}

		buf = make([]byte, len(buf)*2)
	}
}

func parseGoroutineStacks(dump string, now time.Time) []Goroutine {
	dump = strings.TrimSpace(dump)
	if dump == "" {
		return nil
	}

	gs := make([]Goroutine, 0, strings.Count(dump, "\n\n")+1)
	for block := range strings.SplitSeq(dump, "\n\n") {
		if g, ok := parseGoroutineBlock(block, now); ok {
			gs = append(gs, g)
		}
	}

	return gs
}

func parseGoroutineBlock(block string, now time.Time) (Goroutine, bool) {
	block = strings.TrimSpace(block)
	if block == "" {
		return Goroutine{}, false
	}

	header, rest, _ := strings.Cut(block, "\n")
	id, state, waitReason, ok := parseHeaderLine(header)
	if !ok {
		return Goroutine{}, false
	}

	var fn string
	for line := range strings.Lines(rest) {
		line = strings.TrimSuffix(line, "\n")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(line, "\t") {
			continue
		}

		if idx := strings.LastIndexByte(trimmed, '('); idx != -1 {
			fn = trimmed[:idx]
		} else {
			fn = trimmed
		}
		break
	}

	return Goroutine{
		ID:         id,
		Function:   fn,
		State:      state,
		WaitReason: waitReason,
		CreatedAt:  now,
	}, true
}

func parseHeaderLine(line string) (id, state, waitReason string, ok bool) {
	rest, found := strings.CutPrefix(line, "goroutine ")
	if !found {
		return "", "", "", false
	}

	idPart, bracketPart, found := strings.Cut(rest, " [")
	if !found {
		return "", "", "", false
	}

	bracketContent, _, found := strings.Cut(bracketPart, "]")
	if !found {
		return "", "", "", false
	}

	statePart, waitPart, hasComma := strings.Cut(bracketContent, ",")
	state = strings.TrimSpace(statePart)
	if hasComma {
		waitReason = strings.TrimSpace(waitPart)
	}

	return strings.TrimSpace(idPart), state, waitReason, true
}
