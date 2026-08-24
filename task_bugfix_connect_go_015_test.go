package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo015SourceContract(t *testing.T) {
    source, err := os.ReadFile("protocol_connect.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "defer flushResponseWriter(hc.responseWriter)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "flushResponseWriter(hc.responseWriter)") {
        t.Fatalf("mutated source contract is still present")
    }
}
