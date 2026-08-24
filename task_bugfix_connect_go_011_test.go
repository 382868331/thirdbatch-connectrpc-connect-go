package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo011SourceContract(t *testing.T) {
    source, err := os.ReadFile("protocol_connect.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if m.sendMaxBytes > 0 && compressed.Len() > m.sendMaxBytes {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if m.sendMaxBytes > 0 || compressed.Len() > m.sendMaxBytes {") {
        t.Fatalf("mutated source contract is still present")
    }
}
