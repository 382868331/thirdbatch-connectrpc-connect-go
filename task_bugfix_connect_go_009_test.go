package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo009SourceContract(t *testing.T) {
    source, err := os.ReadFile("protocol.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case r >= 'a' && r <= 'z':") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case r >= 'a' && r < 'z':") {
        t.Fatalf("mutated source contract is still present")
    }
}
