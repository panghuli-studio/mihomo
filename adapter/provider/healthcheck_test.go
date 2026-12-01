package provider

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/metacubex/mihomo/common/utils"
	C "github.com/metacubex/mihomo/constant"
)

type slowProxy struct {
	C.Proxy
	name  string
	tests *testLog
}

type testLog struct {
	mu   sync.Mutex
	urls []string
}

func (p slowProxy) Name() string { return p.name }

func (p slowProxy) AliveForTestUrl(string) bool       { return true }
func (p slowProxy) LastDelayForTestUrl(string) uint16 { return 1 }

func (p slowProxy) URLTest(_ context.Context, url string, _ utils.IntRanges[uint16]) (uint16, error) {
	p.tests.mu.Lock()
	p.tests.urls = append(p.tests.urls, url)
	p.tests.mu.Unlock()
	time.Sleep(5 * time.Millisecond)
	return 1, nil
}

// A pass over unreachable proxies takes a timeout per slot, so a URL that waits for the other
// URLs' passes leaves its url-test group on an untested proxy for minutes.
func TestHealthCheckStartsEveryURLTogether(t *testing.T) {
	log := &testLog{}
	proxies := make([]C.Proxy, 100)
	for i := range proxies {
		proxies[i] = slowProxy{name: fmt.Sprint(i), tests: log}
	}
	hc := NewHealthCheck(proxies, "https://default.invalid", 0, 300, false, nil)
	defer hc.close()
	extras := []string{"https://a.invalid", "https://b.invalid", "https://c.invalid"}
	for _, url := range extras {
		hc.registerHealthCheckTask(url, nil, "", 300)
	}
	hc.check()

	if want := len(proxies) * (len(extras) + 1); len(log.urls) != want {
		t.Fatalf("ran %d tests, want %d", len(log.urls), want)
	}
	early := map[string]bool{}
	for _, url := range log.urls[:len(proxies)/2] {
		early[url] = true
	}
	if len(early) != len(extras)+1 {
		t.Errorf("only %v started within the first %d tests", early, len(proxies)/2)
	}
}
