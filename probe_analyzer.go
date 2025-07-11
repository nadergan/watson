package main

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
)

// analyzeProbes performs health probe configuration analysis
func (w *Watson) analyzeProbes(pod *corev1.Pod) ProbeAnalysis {
	analysis := ProbeAnalysis{
		ProbeIssues:          []string{},
		ProbeRecommendations: []string{},
		ProbeScore:           100,
	}

	hasAnyProbe := false

	for _, container := range pod.Spec.Containers {
		if container.LivenessProbe != nil {
			analysis.HasLivenessProbe = true
			hasAnyProbe = true
		} else {
			analysis.ProbeIssues = append(analysis.ProbeIssues, fmt.Sprintf("%s: Missing liveness probe", container.Name))
			analysis.ProbeRecommendations = append(analysis.ProbeRecommendations, fmt.Sprintf("Add liveness probe to %s container", container.Name))
		}

		if container.ReadinessProbe != nil {
			analysis.HasReadinessProbe = true
			hasAnyProbe = true
		} else {
			analysis.ProbeIssues = append(analysis.ProbeIssues, fmt.Sprintf("%s: Missing readiness probe", container.Name))
			analysis.ProbeRecommendations = append(analysis.ProbeRecommendations, fmt.Sprintf("Add readiness probe to %s container", container.Name))
		}

		if container.StartupProbe != nil {
			analysis.HasStartupProbe = true
			hasAnyProbe = true
		}
	}

	// Check probe failures from container statuses
	for _, containerStatus := range pod.Status.ContainerStatuses {
		if !containerStatus.Ready && containerStatus.Started != nil && *containerStatus.Started {
			analysis.ProbeFailures++
		}
	}

	// Calculate score
	if !hasAnyProbe {
		analysis.ProbeScore -= 40
		analysis.ProbeIssues = append(analysis.ProbeIssues, "No health probes configured")
		analysis.ProbeRecommendations = append(analysis.ProbeRecommendations, "Configure health probes for better reliability")
	}

	if !analysis.HasLivenessProbe {
		analysis.ProbeScore -= 20
	}
	if !analysis.HasReadinessProbe {
		analysis.ProbeScore -= 20
	}

	if analysis.ProbeFailures > 0 {
		analysis.ProbeScore -= analysis.ProbeFailures * 10
		analysis.ProbeIssues = append(analysis.ProbeIssues, fmt.Sprintf("Probe failures detected: %d", analysis.ProbeFailures))
	}

	if analysis.ProbeScore < 0 {
		analysis.ProbeScore = 0
	}

	return analysis
}