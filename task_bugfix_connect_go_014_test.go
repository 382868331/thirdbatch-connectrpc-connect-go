package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo014SourceContract(t *testing.T) {
    source, err := os.ReadFile("envelope.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if w.sendMaxBytes > 0 && env.Data.Len() > w.sendMaxBytes {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if w.sendMaxBytes > 0 || env.Data.Len() > w.sendMaxBytes {") {
        t.Fatalf("mutated source contract is still present")
    }
}
