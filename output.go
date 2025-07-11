package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v2"
)

// OutputWatsonAnalysis outputs the Watson analysis results in the specified format
func OutputWatsonAnalysis(analyses []*WatsonHealthAnalysis, format string) error {
	switch strings.ToLower(format) {
	case "json":
		return outputWatsonJSON(analyses)
	case "yaml":
		return outputWatsonYAML(analyses)
	case "summary":
		return outputWatsonSummary(analyses)
	default:
		return outputWatsonJSON(analyses)
	}
}

// outputWatsonJSON outputs Watson analysis results in JSON format
func outputWatsonJSON(analyses []*WatsonHealthAnalysis) error {
	output, err := json.MarshalIndent(analyses, "", "  ")
	if err != nil {
		return fmt.Errorf("Watson failed to marshal JSON: %w", err)
	}
	fmt.Println(string(output))
	return nil
}

// outputWatsonYAML outputs Watson analysis results in YAML format
func outputWatsonYAML(analyses []*WatsonHealthAnalysis) error {
	output, err := yaml.Marshal(analyses)
	if err != nil {
		return fmt.Errorf("Watson failed to marshal YAML: %w", err)
	}
	fmt.Println(string(output))
	return nil
}

// outputWatsonSummary outputs a summary of Watson analysis results
func outputWatsonSummary(analyses []*WatsonHealthAnalysis) error {
	fmt.Printf("Watson Pod Health Analysis Summary\n")
	fmt.Printf("==================================\n")
	fmt.Printf("Total pods analyzed by Watson: %d\n\n", len(analyses))

	statusCounts := map[string]int{}
	var totalEventScore, totalResourceScore, totalRestartScore, totalProbeScore, totalSecurityScore int
	securityIssuesCount := 0
	crashLoopsCount := 0
	missingProbesCount := 0

	for _, analysis := range analyses {
		statusCounts[analysis.Status]++
		totalEventScore += analysis.EventAnalysis.EventScore
		totalResourceScore += analysis.ResourceAnalysis.ResourceScore
		totalRestartScore += analysis.RestartAnalysis.RestartScore
		totalProbeScore += analysis.ProbeAnalysis.ProbeScore
		totalSecurityScore += analysis.SecurityCheck.SecurityScore

		if len(analysis.SecurityCheck.SecurityIssues) > 0 {
			securityIssuesCount++
		}
		if analysis.RestartAnalysis.CrashLoopDetected {
			crashLoopsCount++
		}
		if !analysis.ProbeAnalysis.HasLivenessProbe || !analysis.ProbeAnalysis.HasReadinessProbe {
			missingProbesCount++
		}
	}

	fmt.Printf("Status Distribution:\n")
	for status, count := range statusCounts {
		fmt.Printf("  %s: %d pods\n", status, count)
	}

	if len(analyses) > 0 {
		fmt.Printf("\nWatson Average Component Scores:\n")
		fmt.Printf("  Events: %d/100\n", totalEventScore/len(analyses))
		fmt.Printf("  Resources: %d/100\n", totalResourceScore/len(analyses))
		fmt.Printf("  Restarts: %d/100\n", totalRestartScore/len(analyses))
		fmt.Printf("  Probes: %d/100\n", totalProbeScore/len(analyses))
		fmt.Printf("  Security: %d/100\n", totalSecurityScore/len(analyses))

		fmt.Printf("\nWatson Key Issues Summary:\n")
		fmt.Printf("  Pods with security issues: %d\n", securityIssuesCount)
		fmt.Printf("  Pods in crash loops: %d\n", crashLoopsCount)
		fmt.Printf("  Pods missing health probes: %d\n", missingProbesCount)
	}

	fmt.Printf("\nWatson Detailed Results:\n")
	for _, analysis := range analyses {
		fmt.Printf("\n%s/%s - %s (Score: %d) [Analyzed by %s]\n",
			analysis.Namespace, analysis.PodName, analysis.Status, analysis.HealthScore, analysis.AnalyzedBy)

		// Show component scores
		fmt.Printf("  Watson Component Scores: Events=%d, Resources=%d, Restarts=%d, Probes=%d, Security=%d\n",
			analysis.EventAnalysis.EventScore,
			analysis.ResourceAnalysis.ResourceScore,
			analysis.RestartAnalysis.RestartScore,
			analysis.ProbeAnalysis.ProbeScore,
			analysis.SecurityCheck.SecurityScore)

		// Show critical issues
		if len(analysis.EventAnalysis.CriticalEvents) > 0 {
			fmt.Printf("  Critical Events: %d\n", len(analysis.EventAnalysis.CriticalEvents))
		}
		if analysis.RestartAnalysis.TotalRestarts > 0 {
			fmt.Printf("  Restarts: %d (Pattern: %s)\n", analysis.RestartAnalysis.TotalRestarts, analysis.RestartAnalysis.RestartPattern)
		}
		if len(analysis.SecurityCheck.SecurityIssues) > 0 {
			fmt.Printf("  Security Issues: %d\n", len(analysis.SecurityCheck.SecurityIssues))
		}
		if len(analysis.Issues) > 0 {
			fmt.Printf("  Watson-Identified Issues: %s\n", strings.Join(analysis.Issues, ", "))
		}
	}

	return nil
}
