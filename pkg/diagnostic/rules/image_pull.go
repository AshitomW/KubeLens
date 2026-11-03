package rules

import (
	"context"
	"fmt"
	"strings"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

// ImagePullRule detects ImagePullBackOff and ErrImagePull failures.
type ImagePullRule struct{}

func (r ImagePullRule) ID() string   { return "workload.image_pull_failed" }
func (r ImagePullRule) Name() string { return "Container Image Pull Failed" }

func (r ImagePullRule) Evaluate(_ context.Context, snap *diagnostic.ClusterSnapshot, scope diagnostic.ScopeContext) ([]diagnostic.Finding, []diagnostic.EvidenceRef) {
	var findings []diagnostic.Finding
	var evidence []diagnostic.EvidenceRef

	for _, pod := range scope.Pods {
		podRef := diagnostic.ResourceRef{Kind: "Pod", Namespace: pod.Namespace, Name: pod.Name, UID: pod.UID}
		for _, c := range append(append([]diagnostic.ContainerState{}, pod.InitContainers...), pod.Containers...) {
			if c.WaitingReason != "ImagePullBackOff" && c.WaitingReason != "ErrImagePull" && c.WaitingReason != "InvalidImageName" {
				continue
			}

			evID := fmt.Sprintf("pod-img-%s-%s", pod.Name, c.Name)
			facts := map[string]any{
				"pod":       pod.Name,
				"container": c.Name,
				"image":     c.Image,
				"reason":    c.WaitingReason,
			}
			if c.WaitingMessage != "" {
				facts["message"] = c.WaitingMessage
			}
			summary := fmt.Sprintf("Container %s in pod %s cannot pull image %s (%s).", c.Name, pod.Name, c.Image, c.WaitingReason)

			evIDs := []string{evID}
			evidence = append(evidence, diagnostic.EvidenceRef{
				ID:        evID,
				Type:      "pod_state",
				Resource:  podRef,
				Timestamp: snap.Freshness.SyncedAt,
				Summary:   summary,
				Source:    "kubernetes-pod-status",
				Details:   copyAnyMap(facts),
			})

			ts := snap.Freshness.SyncedAt
			for _, ev := range scope.Events {
				if ev.InvolvedObject.Namespace == pod.Namespace && ev.InvolvedObject.Name == pod.Name &&
					(ev.Reason == "Failed" || ev.Reason == "BackOff") &&
					strings.Contains(strings.ToLower(ev.Message), "image") {
					evRefID := "event-" + ev.ID
					evIDs = append(evIDs, evRefID)
					ts = ev.LastTimestamp
					evidence = append(evidence, diagnostic.EvidenceRef{
						ID:        evRefID,
						Type:      "event",
						Resource:  podRef,
						Timestamp: ev.LastTimestamp,
						Summary:   fmt.Sprintf("%s: %s", ev.Reason, ev.Message),
						Source:    "kubernetes-event",
					})
				}
			}

			findings = append(findings, diagnostic.Finding{
				RuleID:      r.ID(),
				Severity:    diagnostic.SeverityCritical,
				Title:       "Failed to pull container image",
				Summary:     summary,
				Resource:    podRef,
				Facts:       facts,
				ObservedAt:  ts,
				EvidenceIDs: evIDs,
			})
		}
	}

	return findings, evidence
}

