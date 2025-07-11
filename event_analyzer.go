package main

import (
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
)

// analyzeEvents performs event pattern analysis
func (w *Watson) analyzeEvents(events []corev1.Event) EventAnalysis {
	analysis := EventAnalysis{
		CriticalEvents: []string{},
		WarningEvents:  []string{},
		EventFrequency: make(map[string]int),
		CommonPatterns: []string{},
		EventScore:     100,
	}

	criticalPatterns := map[string]bool{
		"Failed":           true,
		"FailedScheduling": true,
		"FailedMount":      true,
		"ImagePullBackOff": true,
		"CrashLoopBackOff": true,
		"OOMKilled":        true,
		"Evicted":          true,
		"NodeNotReady":     true,
	}

	warningPatterns := map[string]bool{
		"BackOff":          true,
		"Unhealthy":        true,
		"ProbeWarning":     true,
		"Killing":          true,
		"Preempting":       true,
		"FailedValidation": true,
	}

	recentTime := time.Now().Add(-1 * time.Hour)

	for _, event := range events {
		reason := event.Reason
		analysis.EventFrequency[reason]++

		// Check for critical events
		if criticalPatterns[reason] {
			eventStr := fmt.Sprintf("%s: %s", reason, event.Message)
			analysis.CriticalEvents = append(analysis.CriticalEvents, eventStr)

			if event.CreationTimestamp.Time.After(recentTime) {
				analysis.EventScore -= 20
				if analysis.LastCriticalTime == nil || event.CreationTimestamp.Time.After(*analysis.LastCriticalTime) {
					analysis.LastCriticalTime = &event.CreationTimestamp.Time
				}
			} else {
				analysis.EventScore -= 10
			}
		}

		// Check for warning events
		if warningPatterns[reason] {
			eventStr := fmt.Sprintf("%s: %s", reason, event.Message)
			analysis.WarningEvents = append(analysis.WarningEvents, eventStr)

			if event.CreationTimestamp.Time.After(recentTime) {
				analysis.EventScore -= 10
			} else {
				analysis.EventScore -= 5
			}
		}
	}

	// Detect common patterns
	if analysis.EventFrequency["ImagePullBackOff"] > 0 {
		analysis.CommonPatterns = append(analysis.CommonPatterns, "Image pull issues detected")
	}
	if analysis.EventFrequency["CrashLoopBackOff"] > 0 {
		analysis.CommonPatterns = append(analysis.CommonPatterns, "Crash loop detected")
	}
	if analysis.EventFrequency["OOMKilled"] > 0 {
		analysis.CommonPatterns = append(analysis.CommonPatterns, "Out of memory issues")
	}
	if analysis.EventFrequency["FailedScheduling"] > 0 {
		analysis.CommonPatterns = append(analysis.CommonPatterns, "Scheduling problems")
	}

	// Ensure score doesn't go below 0
	if analysis.EventScore < 0 {
		analysis.EventScore = 0
	}

	return analysis
}