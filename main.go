package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sort"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Watson CLI main function
func main() {
	log.Println("Watson: Kubernetes Pod Health Analyzer v1.0")
	log.Println("Watson: AI-powered pod diagnostics and recommendations")

	config, err := LoadWatsonConfig()
	if err != nil {
		log.Fatalf("Watson failed to load config: %v", err)
	}

	watson, err := NewWatson(config)
	if err != nil {
		log.Fatalf("Watson failed to initialize: %v", err)
	}

	ctx := context.Background()

	// Check command line arguments
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "discover":
			// Discover pods only
			pods, err := watson.DiscoverPods(ctx)
			if err != nil {
				log.Fatalf("Watson failed to discover pods: %v", err)
			}
			fmt.Printf("Watson discovered %d pods:\n", len(pods))

			// Group pods by namespace for better output
			podsByNamespace := make(map[string][]string)
			for _, pod := range pods {
				podsByNamespace[pod.Namespace] = append(podsByNamespace[pod.Namespace], pod.Name)
			}

			for namespace, podNames := range podsByNamespace {
				fmt.Printf("\nNamespace: %s (%d pods)\n", namespace, len(podNames))
				sort.Strings(podNames)
				for _, podName := range podNames {
					fmt.Printf("  - %s\n", podName)
				}
			}
		case "analyze":
			// Analyze specific pod
			if len(os.Args) < 4 {
				log.Fatal("Watson usage: go run main.go analyze <namespace> <pod-name>")
			}
			namespace := os.Args[2]
			podName := os.Args[3]

			pod, err := watson.clientset.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
			if err != nil {
				log.Fatalf("Watson failed to get pod: %v", err)
			}

			log.Printf("Watson: Analyzing pod %s/%s...", namespace, podName)
			analysis, err := watson.AnalyzePod(ctx, *pod)
			if err != nil {
				log.Fatalf("Watson failed to analyze pod: %v", err)
			}

			if err := OutputWatsonAnalysis([]*WatsonHealthAnalysis{analysis}, config.Analysis.OutputFormat); err != nil {
				log.Fatalf("Watson failed to output analysis: %v", err)
			}
		case "continuous":
			// Run continuous analysis
			if err := RunWatsonContinuousAnalysis(ctx, watson); err != nil {
				log.Fatalf("Watson continuous analysis failed: %v", err)
			}
		case "config":
			// Create sample config
			CreateWatsonSampleConfig()
		case "version":
			fmt.Println("Watson Kubernetes Pod Health Analyzer v1.0")
			fmt.Println("AI-powered pod diagnostics and recommendations")
			fmt.Println("https://github.com/your-org/watson")
		case "help":
			printWatsonHelp()
		default:
			log.Printf("Watson unknown command: %s", os.Args[1])
			printWatsonHelp()
		}
	} else {
		// Default: analyze all pods once
		log.Println("Watson: Starting comprehensive pod analysis...")
		analyses, err := watson.AnalyzeAllPods(ctx)
		if err != nil {
			log.Fatalf("Watson failed to analyze pods: %v", err)
		}

		log.Printf("Watson: Analysis complete. Processed %d pods.", len(analyses))
		if err := OutputWatsonAnalysis(analyses, config.Analysis.OutputFormat); err != nil {
			log.Fatalf("Watson failed to output analysis: %v", err)
		}
	}
}

// printWatsonHelp displays Watson usage information
func printWatsonHelp() {
	fmt.Println(`
Watson - Kubernetes Pod Health Analyzer v1.0
AI-powered pod diagnostics and recommendations

USAGE:
    go run main.go [COMMAND] [OPTIONS]

COMMANDS:
    (no command)           Analyze all pods in configured namespaces
    discover              List all discoverable pods without analysis
    analyze <ns> <pod>    Analyze a specific pod
    continuous            Run continuous monitoring with specified interval
    config                Create sample watson-config.yaml file
    version               Show Watson version information
    help                  Show this help message

CONFIGURATION:
    Watson can be configured via:
    1. watson-config.yaml file (preferred)
    2. config.yaml file (fallback)
    3. Environment variables (see below)

ENVIRONMENT VARIABLES:
    WATSON_OPENAI_API_KEY          OpenAI API key (required)
    WATSON_OPENAI_MODEL           OpenAI model (default: gpt-4)
    WATSON_K8S_NAMESPACE_REGEX    Comma-separated regex patterns for namespaces
    WATSON_K8S_LABEL_SELECTOR     Kubernetes label selector
    WATSON_K8S_FIELD_SELECTOR     Kubernetes field selector
    WATSON_LOG_LINES              Number of log lines to analyze (default: 50)
    WATSON_ANALYSIS_INTERVAL      Analysis interval for continuous mode (default: 5m)
    WATSON_OUTPUT_FORMAT          Output format: json, yaml, summary (default: json)
    WATSON_CONFIG_FILE            Path to config file

    Legacy environment variables (without WATSON_ prefix) are also supported.

EXAMPLES:
    # Create sample config
    go run main.go config

    # Discover all pods
    go run main.go discover

    # Analyze specific pod
    go run main.go analyze default my-pod

    # Analyze all pods once
    go run main.go

    # Run continuous monitoring
    go run main.go continuous

    # Set environment variables
    export WATSON_OPENAI_API_KEY="your-api-key"
    export WATSON_K8S_NAMESPACE_REGEX="^(prod|staging)-.*"
    go run main.go

WATSON FEATURES:
    ✓ AI-powered health analysis using OpenAI GPT models
    ✓ Comprehensive scoring across 5 dimensions:
      - Event analysis (critical/warning events)
      - Resource analysis (requests/limits configuration)
      - Restart analysis (crash loop detection)
      - Probe analysis (liveness/readiness/startup probes)
      - Security analysis (security context validation)
    ✓ Automated pattern detection and recommendations
    ✓ Multiple output formats (JSON, YAML, Summary)
    ✓ Namespace filtering with regex patterns
    ✓ Continuous monitoring capability
    ✓ Detailed logging and error handling

For more information, visit: https://github.com/your-org/watson
`)
}