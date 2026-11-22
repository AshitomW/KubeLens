package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/AshitomW/KubeLens/internal/kubernetes"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func TestRenderInvestigation_NoColorAndUnavailableMetrics(t *testing.T) {
	now := time.Now().UTC()
	inv := diagnostic.Investigation{
		SchemaVersion: diagnostic.SchemaVersion,
		ID:            "INV-ABCD1234",
		Cluster:       "production",
		Target:        diagnostic.ResourceRef{Kind: "Deployment", Namespace: "production", Name: "api-service"},
		Status:        diagnostic.StatusOpen,
		HealthStatus:  diagnostic.HealthDegraded,
		Severity:      diagnostic.SeverityCritical,
		Title:         "Deployment api-service has reduced availability (1/3)",
		Summary:       "Available replicas are 1 of 3 desired.",
		DetectedAt:    now.Add(-2 * time.Minute),
		UpdatedAt:     now,
		Findings: []diagnostic.Finding{
			{
				RuleID:     "workload.oom_killed",
				Severity:   diagnostic.SeverityCritical,
				Title:      "Container terminated with OOMKilled",
				Summary:    "Container api in pod api-service-abc terminated with OOMKilled (exit code 137).",
				ObservedAt: now.Add(-2 * time.Minute),
			},
		},
		Evidence: []diagnostic.EvidenceRef{
			{ID: "ev-1", Type: "pod_state", Timestamp: now.Add(-2 * time.Minute), Summary: "OOMKilled"},
		},
		Timeline: []diagnostic.TimelineEvent{
			{Timestamp: now.Add(-2 * time.Minute), Kind: "pod_state", Summary: "OOMKilled"},
		},
		Assessment: diagnostic.Assessment{
			Statement:        "Memory exhaustion is a likely contributor.",
			Confidence:       diagnostic.ConfidenceMedium,
			ConfidenceReason: "Supported by 1 pod state. Usage metrics were unavailable.",
			IsHypothesis:     true,
		},
		RecommendedChecks: []string{"Inspect application memory consumption."},
		MetricsStatus:     diagnostic.MetricsStatus{Available: false, Source: "metrics-server", Message: errmsg.MetricsServerNotInstalled},
	}

	var buf bytes.Buffer
	RenderInvestigation(&buf, inv, FormatOptions{Output: "table", NoColor: true, IsTTY: true})
	out := buf.String()
	if strings.Contains(out, "\033[") {
		t.Fatal("expected zero ANSI codes when NoColor=true")
	}
	for _, want := range []string{"[CRITICAL]", "SUMMARY", "FINDINGS", "CORRELATED TIMELINE", "ASSESSMENT", "Hypothesis", "RECOMMENDED CHECKS", "Metrics: unavailable"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected output to contain %q\ngot:\n%s", want, out)
		}
	}

	var jsonBuf bytes.Buffer
	if err := RenderJSON(&jsonBuf, inv); err != nil {
		t.Fatalf("RenderJSON failed: %v", err)
	}
	if strings.Contains(jsonBuf.String(), "\033[") {
		t.Fatal("JSON output must not contain ANSI escape codes")
	}
	var decoded diagnostic.Investigation
	if err := json.Unmarshal(jsonBuf.Bytes(), &decoded); err != nil {
		t.Fatalf("JSON decode failed: %v", err)
	}
	if decoded.ID != inv.ID || decoded.Target.Name != "api-service" {
		t.Fatalf("unexpected JSON round-trip: %+v", decoded)
	}
}

func TestPrintError_ActionableClusterError(t *testing.T) {
	var buf bytes.Buffer
	PrintError(&buf, &kubernetes.ClusterError{
		Context: "production",
		Cause:   errmsg.K8sConnectionTimedOut,
		Checks:  []string{errmsg.K8sCheckKubeconfigCtx, errmsg.K8sCheckNetworkVPN},
		Hint:    errmsg.K8sHintClusterInfoTest,
	}, false)
	out := buf.String()
	for _, want := range []string{"production", errmsg.K8sConnectionTimedOut, errmsg.K8sCheckNetworkVPN, errmsg.K8sHintClusterInfoTest} {
		if !strings.Contains(out, want) {
			t.Errorf("expected error output to contain %q, got:\n%s", want, out)
		}
	}
}

func TestExitCodes(t *testing.T) {
	if got := ExitCodeForError(nil); got != ExitOK {
		t.Fatalf("expected 0, got %d", got)
	}
	if got := ExitCodeForError(UsageError{Msg: "bad"}); got != ExitUsageError {
		t.Fatalf("expected 2, got %d", got)
	}
	if got := ExitCodeForError(ThresholdError{Msg: "fail"}); got != ExitFindingsThreshold {
		t.Fatalf("expected 3, got %d", got)
	}
}

