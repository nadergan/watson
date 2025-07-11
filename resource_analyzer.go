package main

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
)

// analyzeResources performs resource configuration analysis
func (w *Watson) analyzeResources(pod *corev1.Pod) ResourceAnalysis {
	analysis := ResourceAnalysis{
		MissingLimits:   []string{},
		MissingRequests: []string{},
		ResourceRatios:  make(map[string]float64),
		ResourceIssues:  []string{},
		ResourceScore:   100,
	}

	hasAnyLimits := false
	hasAnyRequests := false

	for _, container := range pod.Spec.Containers {
		// Check resource requests
		if container.Resources.Requests != nil {
			hasAnyRequests = true
			if _, hasCPU := container.Resources.Requests[corev1.ResourceCPU]; !hasCPU {
				analysis.MissingRequests = append(analysis.MissingRequests, fmt.Sprintf("%s: CPU request", container.Name))
			}
			if _, hasMemory := container.Resources.Requests[corev1.ResourceMemory]; !hasMemory {
				analysis.MissingRequests = append(analysis.MissingRequests, fmt.Sprintf("%s: Memory request", container.Name))
			}
		} else {
			analysis.MissingRequests = append(analysis.MissingRequests, fmt.Sprintf("%s: All requests", container.Name))
		}

		// Check resource limits
		if container.Resources.Limits != nil {
			hasAnyLimits = true
			if _, hasCPU := container.Resources.Limits[corev1.ResourceCPU]; !hasCPU {
				analysis.MissingLimits = append(analysis.MissingLimits, fmt.Sprintf("%s: CPU limit", container.Name))
			}
			if _, hasMemory := container.Resources.Limits[corev1.ResourceMemory]; !hasMemory {
				analysis.MissingLimits = append(analysis.MissingLimits, fmt.Sprintf("%s: Memory limit", container.Name))
			}
		} else {
			analysis.MissingLimits = append(analysis.MissingLimits, fmt.Sprintf("%s: All limits", container.Name))
		}

		// Calculate ratios if both requests and limits exist
		if container.Resources.Requests != nil && container.Resources.Limits != nil {
			if cpuRequest, hasReqCPU := container.Resources.Requests[corev1.ResourceCPU]; hasReqCPU {
				if cpuLimit, hasLimitCPU := container.Resources.Limits[corev1.ResourceCPU]; hasLimitCPU {
					ratio := float64(cpuRequest.MilliValue()) / float64(cpuLimit.MilliValue())
					analysis.ResourceRatios[fmt.Sprintf("%s_cpu_ratio", container.Name)] = ratio
					if ratio > 0.9 {
						analysis.ResourceIssues = append(analysis.ResourceIssues, fmt.Sprintf("%s: CPU request too close to limit", container.Name))
					}
				}
			}

			if memRequest, hasReqMem := container.Resources.Requests[corev1.ResourceMemory]; hasReqMem {
				if memLimit, hasLimitMem := container.Resources.Limits[corev1.ResourceMemory]; hasLimitMem {
					ratio := float64(memRequest.Value()) / float64(memLimit.Value())
					analysis.ResourceRatios[fmt.Sprintf("%s_memory_ratio", container.Name)] = ratio
					if ratio > 0.9 {
						analysis.ResourceIssues = append(analysis.ResourceIssues, fmt.Sprintf("%s: Memory request too close to limit", container.Name))
					}
				}
			}
		}
	}

	analysis.HasResourceLimits = hasAnyLimits
	analysis.HasResourceRequests = hasAnyRequests

	// Calculate score
	if !hasAnyLimits {
		analysis.ResourceScore -= 30
		analysis.ResourceIssues = append(analysis.ResourceIssues, "No resource limits configured")
	}
	if !hasAnyRequests {
		analysis.ResourceScore -= 20
		analysis.ResourceIssues = append(analysis.ResourceIssues, "No resource requests configured")
	}

	penaltyPerMissing := 5
	if len(analysis.MissingLimits) > 0 {
		analysis.ResourceScore -= len(analysis.MissingLimits) * penaltyPerMissing
	}
	if len(analysis.MissingRequests) > 0 {
		analysis.ResourceScore -= len(analysis.MissingRequests) * penaltyPerMissing
	}

	if analysis.ResourceScore < 0 {
		analysis.ResourceScore = 0
	}

	return analysis
}