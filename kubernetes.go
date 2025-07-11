package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// getPodLogs retrieves the recent logs from a pod
func (w *Watson) getPodLogs(ctx context.Context, namespace, podName string, lines int) (string, error) {
	tailLines := int64(lines)
	logOptions := &corev1.PodLogOptions{
		TailLines: &tailLines,
	}

	req := w.clientset.CoreV1().Pods(namespace).GetLogs(podName, logOptions)
	podLogs, err := req.Stream(ctx)
	if err != nil {
		return "", err
	}
	defer podLogs.Close()

	buf := new(bytes.Buffer)
	_, err = io.Copy(buf, podLogs)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

// getPodEvents retrieves recent events related to a pod
func (w *Watson) getPodEvents(ctx context.Context, namespace, podName string) (string, error) {
	events, err := w.clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.name=%s", podName),
	})
	if err != nil {
		return "", err
	}

	// Sort events by timestamp (most recent first)
	sort.Slice(events.Items, func(i, j int) bool {
		return events.Items[i].CreationTimestamp.Time.After(events.Items[j].CreationTimestamp.Time)
	})

	var eventStrings []string
	for _, event := range events.Items {
		eventStr := fmt.Sprintf("[%s] %s: %s - %s",
			event.CreationTimestamp.Format(time.RFC3339),
			event.Type,
			event.Reason,
			event.Message,
		)
		eventStrings = append(eventStrings, eventStr)
	}

	if len(eventStrings) == 0 {
		return "No recent events found", nil
	}

	return strings.Join(eventStrings, "\n"), nil
}

// getPodEventObjects retrieves detailed event objects for analysis
func (w *Watson) getPodEventObjects(ctx context.Context, namespace, podName string) ([]corev1.Event, error) {
	events, err := w.clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.name=%s", podName),
	})
	if err != nil {
		return nil, err
	}

	// Sort events by timestamp (most recent first)
	sort.Slice(events.Items, func(i, j int) bool {
		return events.Items[i].CreationTimestamp.Time.After(events.Items[j].CreationTimestamp.Time)
	})

	return events.Items, nil
}

// formatPodInfo formats pod information into a readable string
func (w *Watson) formatPodInfo(pod *corev1.Pod) string {
	var info strings.Builder

	info.WriteString(fmt.Sprintf("Pod Name: %s\n", pod.Name))
	info.WriteString(fmt.Sprintf("Namespace: %s\n", pod.Namespace))
	info.WriteString(fmt.Sprintf("Phase: %s\n", pod.Status.Phase))
	info.WriteString(fmt.Sprintf("Creation Time: %s\n", pod.CreationTimestamp.Format(time.RFC3339)))

	// Pod conditions
	info.WriteString("Conditions:\n")
	for _, condition := range pod.Status.Conditions {
		info.WriteString(fmt.Sprintf("  - %s: %s (Last Transition: %s)\n",
			condition.Type, condition.Status, condition.LastTransitionTime.Format(time.RFC3339)))
		if condition.Message != "" {
			info.WriteString(fmt.Sprintf("    Message: %s\n", condition.Message))
		}
	}

	// Container statuses
	info.WriteString("Container Statuses:\n")
	for _, containerStatus := range pod.Status.ContainerStatuses {
		info.WriteString(fmt.Sprintf("  - %s:\n", containerStatus.Name))
		info.WriteString(fmt.Sprintf("    Ready: %t\n", containerStatus.Ready))
		info.WriteString(fmt.Sprintf("    Restart Count: %d\n", containerStatus.RestartCount))
		info.WriteString(fmt.Sprintf("    Started: %t\n", containerStatus.Started != nil && *containerStatus.Started))

		if containerStatus.State.Running != nil {
			info.WriteString(fmt.Sprintf("    State: Running (Started: %s)\n",
				containerStatus.State.Running.StartedAt.Format(time.RFC3339)))
		} else if containerStatus.State.Waiting != nil {
			info.WriteString(fmt.Sprintf("    State: Waiting (Reason: %s)\n",
				containerStatus.State.Waiting.Reason))
		} else if containerStatus.State.Terminated != nil {
			info.WriteString(fmt.Sprintf("    State: Terminated (Reason: %s, Exit Code: %d)\n",
				containerStatus.State.Terminated.Reason, containerStatus.State.Terminated.ExitCode))
		}
	}

	// Resource requests and limits
	info.WriteString("Resource Specifications:\n")
	for _, container := range pod.Spec.Containers {
		info.WriteString(fmt.Sprintf("  Container %s:\n", container.Name))
		if container.Resources.Requests != nil {
			info.WriteString("    Requests:\n")
			for resource, quantity := range container.Resources.Requests {
				info.WriteString(fmt.Sprintf("      %s: %s\n", resource, quantity.String()))
			}
		}
		if container.Resources.Limits != nil {
			info.WriteString("    Limits:\n")
			for resource, quantity := range container.Resources.Limits {
				info.WriteString(fmt.Sprintf("      %s: %s\n", resource, quantity.String()))
			}
		}
	}

	return info.String()
}

// formatEnhancedPodInfo formats pod information with enhanced analysis results
func (w *Watson) formatEnhancedPodInfo(pod *corev1.Pod, eventAnalysis EventAnalysis, resourceAnalysis ResourceAnalysis, restartAnalysis RestartAnalysis, probeAnalysis ProbeAnalysis, securityCheck SecurityCheck) string {
	var info strings.Builder

	// Start with basic pod info
	info.WriteString(w.formatPodInfo(pod))

	// Add enhanced analysis summary
	info.WriteString("\n=== WATSON ENHANCED ANALYSIS SUMMARY ===\n")

	// Event analysis summary
	info.WriteString(fmt.Sprintf("Event Analysis Score: %d/100\n", eventAnalysis.EventScore))
	if len(eventAnalysis.CriticalEvents) > 0 {
		info.WriteString(fmt.Sprintf("Critical Events: %d\n", len(eventAnalysis.CriticalEvents)))
		for _, event := range eventAnalysis.CriticalEvents {
			info.WriteString(fmt.Sprintf("  - %s\n", event))
		}
	}

	// Resource analysis summary
	info.WriteString(fmt.Sprintf("Resource Analysis Score: %d/100\n", resourceAnalysis.ResourceScore))
	info.WriteString(fmt.Sprintf("Has Resource Limits: %t\n", resourceAnalysis.HasResourceLimits))
	info.WriteString(fmt.Sprintf("Has Resource Requests: %t\n", resourceAnalysis.HasResourceRequests))

	// Restart analysis summary
	info.WriteString(fmt.Sprintf("Restart Analysis Score: %d/100\n", restartAnalysis.RestartScore))
	info.WriteString(fmt.Sprintf("Total Restarts: %d\n", restartAnalysis.TotalRestarts))
	info.WriteString(fmt.Sprintf("Restart Pattern: %s\n", restartAnalysis.RestartPattern))
	info.WriteString(fmt.Sprintf("Crash Loop Detected: %t\n", restartAnalysis.CrashLoopDetected))

	// Probe analysis summary
	info.WriteString(fmt.Sprintf("Probe Analysis Score: %d/100\n", probeAnalysis.ProbeScore))
	info.WriteString(fmt.Sprintf("Has Liveness Probe: %t\n", probeAnalysis.HasLivenessProbe))
	info.WriteString(fmt.Sprintf("Has Readiness Probe: %t\n", probeAnalysis.HasReadinessProbe))

	// Security analysis summary
	info.WriteString(fmt.Sprintf("Security Analysis Score: %d/100\n", securityCheck.SecurityScore))
	info.WriteString(fmt.Sprintf("Runs as Root: %t\n", securityCheck.RunAsRoot))
	info.WriteString(fmt.Sprintf("Privileged: %t\n", securityCheck.Privileged))
	info.WriteString(fmt.Sprintf("Has Security Context: %t\n", securityCheck.HasSecurityContext))

	// Calculate and show composite score
	compositeScore := w.calculateCompositeHealthScore(eventAnalysis, resourceAnalysis, restartAnalysis, probeAnalysis, securityCheck)
	info.WriteString(fmt.Sprintf("\nWatson Composite Health Score: %d/100\n", compositeScore))
	info.WriteString(fmt.Sprintf("Watson Computed Status: %s\n", w.getStatusFromScore(compositeScore)))

	return info.String()
}