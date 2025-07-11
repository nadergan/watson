package main

import (
	"context"
	"fmt"
	"log"
	"time"

	corev1 "k8s.io/api/core/v1"
)

// AnalyzePod performs comprehensive health analysis of a Kubernetes pod using Watson
func (w *Watson) AnalyzePod(ctx context.Context, pod corev1.Pod) (*WatsonHealthAnalysis, error) {
	// Get pod logs
	logs, err := w.getPodLogs(ctx, pod.Namespace, pod.Name, w.config.Analysis.LogLines)
	if err != nil {
		log.Printf("Watson warning: failed to get pod logs for %s/%s: %v", pod.Namespace, pod.Name, err)
		logs = "Unable to retrieve logs"
	}

	// Get pod events
	events, err := w.getPodEvents(ctx, pod.Namespace, pod.Name)
	if err != nil {
		log.Printf("Watson warning: failed to get pod events for %s/%s: %v", pod.Namespace, pod.Name, err)
		events = "Unable to retrieve events"
	}

	// Get detailed events for analysis
	eventObjects, err := w.getPodEventObjects(ctx, pod.Namespace, pod.Name)
	if err != nil {
		log.Printf("Watson warning: failed to get detailed events: %v", err)
		eventObjects = []corev1.Event{}
	}

	// Perform enhanced analysis
	eventAnalysis := w.analyzeEvents(eventObjects)
	resourceAnalysis := w.analyzeResources(&pod)
	restartAnalysis := w.analyzeRestarts(&pod)
	probeAnalysis := w.analyzeProbes(&pod)
	securityCheck := w.analyzeSecurityConfig(&pod)

	// Calculate composite health score
	compositeScore := w.calculateCompositeHealthScore(eventAnalysis, resourceAnalysis, restartAnalysis, probeAnalysis, securityCheck)

	// Enhance pod info with analysis results
	enhancedPodInfo := w.formatEnhancedPodInfo(&pod, eventAnalysis, resourceAnalysis, restartAnalysis, probeAnalysis, securityCheck)

	// Analyze using OpenAI with enhanced information
	analysis, err := w.analyzeWithOpenAI(ctx, enhancedPodInfo, logs, events, w.config.Analysis.LogLines)
	if err != nil {
		return nil, fmt.Errorf("Watson failed to analyze with OpenAI: %w", err)
	}

	// Override with composite score if it's more conservative
	if compositeScore < analysis.HealthScore {
		analysis.HealthScore = compositeScore
		analysis.Status = w.getStatusFromScore(compositeScore)
	}

	// Add metadata and enhanced analysis to response
	analysis.PodName = pod.Name
	analysis.Namespace = pod.Namespace
	analysis.Timestamp = time.Now().Format(time.RFC3339)
	analysis.AnalyzedBy = "Watson v1.0"
	analysis.EventAnalysis = eventAnalysis
	analysis.ResourceAnalysis = resourceAnalysis
	analysis.RestartAnalysis = restartAnalysis
	analysis.ProbeAnalysis = probeAnalysis
	analysis.SecurityCheck = securityCheck

	return analysis, nil
}

// AnalyzeAllPods discovers and analyzes all pods based on Watson configuration
func (w *Watson) AnalyzeAllPods(ctx context.Context) ([]*WatsonHealthAnalysis, error) {
	pods, err := w.DiscoverPods(ctx)
	if err != nil {
		return nil, fmt.Errorf("Watson failed to discover pods: %w", err)
	}

	log.Printf("Watson: Discovered %d pods for analysis", len(pods))

	var analyses []*WatsonHealthAnalysis
	for _, pod := range pods {
		log.Printf("Watson: Analyzing pod %s/%s", pod.Namespace, pod.Name)
		analysis, err := w.AnalyzePod(ctx, pod)
		if err != nil {
			log.Printf("Watson error analyzing pod %s/%s: %v", pod.Namespace, pod.Name, err)
			// Create a basic error analysis
			analysis = &WatsonHealthAnalysis{
				PodName:          pod.Name,
				Namespace:        pod.Namespace,
				Timestamp:        time.Now().Format(time.RFC3339),
				HealthScore:      0,
				Status:           "Error",
				Issues:           []string{"Watson failed to analyze pod: " + err.Error()},
				Recommendations:  []string{"Check pod accessibility and OpenAI API connectivity"},
				DetailedAnalysis: "Watson analysis failed due to system error",
				AnalyzedBy:       "Watson v1.0",
			}
		}
		analyses = append(analyses, analysis)
	}

	return analyses, nil
}

// calculateCompositeHealthScore calculates overall health score from all analysis components
func (w *Watson) calculateCompositeHealthScore(eventAnalysis EventAnalysis, resourceAnalysis ResourceAnalysis, restartAnalysis RestartAnalysis, probeAnalysis ProbeAnalysis, securityCheck SecurityCheck) int {
	// Weighted average of different components
	weights := map[string]float64{
		"events":    0.25,
		"resources": 0.20,
		"restarts":  0.25,
		"probes":    0.15,
		"security":  0.15,
	}

	totalScore := float64(eventAnalysis.EventScore)*weights["events"] +
		float64(resourceAnalysis.ResourceScore)*weights["resources"] +
		float64(restartAnalysis.RestartScore)*weights["restarts"] +
		float64(probeAnalysis.ProbeScore)*weights["probes"] +
		float64(securityCheck.SecurityScore)*weights["security"]

	return int(totalScore)
}

// getStatusFromScore converts health score to status string
func (w *Watson) getStatusFromScore(score int) string {
	if score >= 90 {
		return "Healthy"
	} else if score >= 70 {
		return "Warning"
	} else if score >= 50 {
		return "Critical"
	} else {
		return "Error"
	}
}