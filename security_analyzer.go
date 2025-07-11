package main

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
)

// analyzeSecurityConfig performs basic security configuration analysis
func (w *Watson) analyzeSecurityConfig(pod *corev1.Pod) SecurityCheck {
	analysis := SecurityCheck{
		SecurityIssues:          []string{},
		SecurityRecommendations: []string{},
		SecurityScore:           100,
	}

	hasAnySecurityContext := false

	// Check pod-level security context
	if pod.Spec.SecurityContext != nil {
		hasAnySecurityContext = true
		if pod.Spec.SecurityContext.RunAsUser != nil && *pod.Spec.SecurityContext.RunAsUser == 0 {
			analysis.RunAsRoot = true
			analysis.SecurityIssues = append(analysis.SecurityIssues, "Pod runs as root user")
			analysis.SecurityRecommendations = append(analysis.SecurityRecommendations, "Configure non-root user in security context")
			analysis.SecurityScore -= 25
		}
	}

	// Check container-level security contexts
	for _, container := range pod.Spec.Containers {
		if container.SecurityContext != nil {
			hasAnySecurityContext = true

			if container.SecurityContext.Privileged != nil && *container.SecurityContext.Privileged {
				analysis.Privileged = true
				analysis.SecurityIssues = append(analysis.SecurityIssues, fmt.Sprintf("%s: Runs in privileged mode", container.Name))
				analysis.SecurityRecommendations = append(analysis.SecurityRecommendations, fmt.Sprintf("Remove privileged mode from %s", container.Name))
				analysis.SecurityScore -= 40
			}

			if container.SecurityContext.AllowPrivilegeEscalation != nil && *container.SecurityContext.AllowPrivilegeEscalation {
				analysis.AllowPrivilegeEscalation = true
				analysis.SecurityIssues = append(analysis.SecurityIssues, fmt.Sprintf("%s: Allows privilege escalation", container.Name))
				analysis.SecurityRecommendations = append(analysis.SecurityRecommendations, fmt.Sprintf("Disable privilege escalation for %s", container.Name))
				analysis.SecurityScore -= 30
			}

			if container.SecurityContext.ReadOnlyRootFilesystem != nil && *container.SecurityContext.ReadOnlyRootFilesystem {
				analysis.ReadOnlyRootFilesystem = true
			} else {
				analysis.SecurityIssues = append(analysis.SecurityIssues, fmt.Sprintf("%s: Root filesystem is writable", container.Name))
				analysis.SecurityRecommendations = append(analysis.SecurityRecommendations, fmt.Sprintf("Set read-only root filesystem for %s", container.Name))
				analysis.SecurityScore -= 15
			}

			if container.SecurityContext.RunAsUser != nil && *container.SecurityContext.RunAsUser == 0 {
				analysis.RunAsRoot = true
				analysis.SecurityIssues = append(analysis.SecurityIssues, fmt.Sprintf("%s: Runs as root user", container.Name))
				analysis.SecurityRecommendations = append(analysis.SecurityRecommendations, fmt.Sprintf("Configure non-root user for %s", container.Name))
				analysis.SecurityScore -= 25
			}
		} else {
			analysis.SecurityIssues = append(analysis.SecurityIssues, fmt.Sprintf("%s: No security context configured", container.Name))
			analysis.SecurityRecommendations = append(analysis.SecurityRecommendations, fmt.Sprintf("Add security context to %s container", container.Name))
			analysis.SecurityScore -= 10
		}
	}

	analysis.HasSecurityContext = hasAnySecurityContext

	if !hasAnySecurityContext {
		analysis.SecurityIssues = append(analysis.SecurityIssues, "No security context configured")
		analysis.SecurityRecommendations = append(analysis.SecurityRecommendations, "Configure pod and container security contexts")
		analysis.SecurityScore -= 30
	}

	if analysis.SecurityScore < 0 {
		analysis.SecurityScore = 0
	}

	return analysis
}