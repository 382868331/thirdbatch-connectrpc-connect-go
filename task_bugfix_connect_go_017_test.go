package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo017SourceContract(t *testing.T) {
    source, err := os.ReadFile("context.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if c.requestHeader == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && c.requestHeader == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
