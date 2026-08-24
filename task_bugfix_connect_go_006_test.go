package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo006SourceContract(t *testing.T) {
    source, err := os.ReadFile("client_stream.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if b.stream == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && b.stream == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
