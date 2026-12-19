//go:build e2e

package pilot

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

// outside stands in for the internet. kam reaches AI providers through Go's default transport, which honours
// HTTPS_PROXY, so pointing that here means every call to a provider lands in this list and is refused. Nothing leaves
// the machine, and a suite can tell whether a model was asked at all.
var outside = &wall{}

type wall struct {
	sync.Mutex
	hosts []string
}

func (w *wall) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	host := r.Host
	if r.Method != http.MethodConnect {
		host = r.URL.Host
	}
	w.Lock()
	w.hosts = append(w.hosts, host)
	w.Unlock()
	http.Error(rw, "no outside network in the end-to-end tests", http.StatusForbidden)
}

// Since gives the hosts asked for since mark, and the new mark.
func (w *wall) Since(mark int) ([]string, int) {
	w.Lock()
	defer w.Unlock()
	return append([]string(nil), w.hosts[mark:]...), len(w.hosts)
}

func TestMain(m *testing.M) {
	server := httptest.NewServer(outside)
	for _, name := range []string{"NO_PROXY", "no_proxy", "https_proxy", "http_proxy", "ALL_PROXY", "all_proxy"} {
		_ = os.Unsetenv(name)
	}
	_ = os.Setenv("HTTPS_PROXY", server.URL)
	_ = os.Setenv("HTTP_PROXY", server.URL)
	// The default transport reads these once. Prove they took before kam can call anyone.
	probe, _ := http.NewRequest("GET", "https://api.anthropic.com/v1/models", nil)
	if proxy, err := http.ProxyFromEnvironment(probe); err != nil || proxy == nil || !strings.HasSuffix(server.URL, proxy.Host) {
		fmt.Fprintf(os.Stderr, "the stand-in for the internet is not in use (%v, %v); not running, so nothing reaches a real provider\n", proxy, err)
		os.Exit(1)
	}
	code := m.Run()
	server.Close()
	os.Exit(code)
}
