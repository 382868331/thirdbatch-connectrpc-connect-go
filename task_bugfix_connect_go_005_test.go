package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixConnectGo005SourceContract(t *testing.T) {
    source, err := os.ReadFile("protocol_grpc.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if key == lower {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if key != lower {") {
        t.Fatalf("mutated source contract is still present")
    }
}
