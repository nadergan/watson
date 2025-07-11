package main

import (
	"time"

	corev1 "k8s.io/api/core/v1"
)

// analyzeRestarts performs restart pattern analysis
func (w *Watson) analyzeRestarts(pod *corev1.Pod) RestartAnalysis {
	analysis := RestartAnalysis{
		RestartScore:   100,
		RestartPattern: "normal",
	}

	var totalRestarts int32
	var maxRestarts int32
	var lastRestartTime *time.Time

	oneHourAgo := time.Now().Add(-1 * time.Hour)

	for _, containerStatus := range pod.Status.ContainerStatuses {
		totalRestarts += containerStatus.RestartCount
		if containerStatus.RestartCount > maxRestarts {
			maxRestarts = containerStatus.RestartCount
		}

		// Check for recent restarts
		if containerStatus.LastTerminationState.Terminated != nil {
			terminationTime := containerStatus.LastTerminationState.Terminated.FinishedAt.Time
			if terminationTime.After(oneHourAgo) {
				analysis.RecentRestarts++
			}
			if lastRestartTime == nil || terminationTime.After(*lastRestartTime) {
				lastRestartTime = &terminationTime
			}
		}
	}

	analysis.TotalRestarts = totalRestarts
	analysis.MaxRestarts = maxRestarts
	analysis.LastRestartTime = lastRestartTime

	// Calculate restart rate (restarts per hour)
	if pod.CreationTimestamp.Time.Before(time.Now()) {
		ageHours := time.Since(pod.CreationTimestamp.Time).Hours()
		if ageHours > 0 {
			analysis.RestartRate = float64(totalRestarts) / ageHours
		}
	}

	// Analyze restart patterns and calculate score
	if totalRestarts == 0 {
		analysis.RestartPattern = "excellent"
	} else if totalRestarts <= 3 {
		analysis.RestartPattern = "acceptable"
		analysis.RestartScore -= int(totalRestarts) * 5
	} else if totalRestarts <= 10 {
		analysis.RestartPattern = "concerning"
		analysis.RestartScore -= 30 + int(totalRestarts-3)*3
	} else {
		analysis.RestartPattern = "critical"
		analysis.RestartScore -= 50
	}

	// Check for crash loop pattern
	if analysis.RecentRestarts >= 3 || analysis.RestartRate > 2.0 {
		analysis.CrashLoopDetected = true
		analysis.RestartPattern = "crash_loop"
		analysis.RestartScore -= 40
	}

	if analysis.RestartScore < 0 {
		analysis.RestartScore = 0
	}

	return analysis
}