package connect

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisConnectGo008SourceContract(t *testing.T) {
    source, err := os.ReadFile("protocol_grpc.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil || num < 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err != nil || num <= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
