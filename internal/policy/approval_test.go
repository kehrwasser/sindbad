package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApprovalPolicy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "policy.yaml")
	data := []byte("name: example\napproval:\n  required:\n    - deployment\n")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	p, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Approval.RequiresApproval("deployment") {
		t.Error("deployment must require approval")
	}
	if p.Approval.RequiresApproval("read") {
		t.Error("read must not require approval")
	}
	if (ApprovalPolicy{}).RequiresApproval("deployment") {
		t.Error("empty policy must not require approval")
	}
}
