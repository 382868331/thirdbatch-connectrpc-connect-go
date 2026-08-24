package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo013SourceContract(t *testing.T) {
    source, err := os.ReadFile("duplex_http_call.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return 0, err") {
        t.Fatalf("expected source contract is missing")
    }
}
