package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// Watson encapsulates the Kubernetes pod health analysis functionality
type Watson struct {
	clientset *kubernetes.Clientset
	config    *WatsonConfig
}

// NewWatson creates a new instance of Watson analyzer
func NewWatson(config *WatsonConfig) (*Watson, error) {
	// Initialize Kubernetes client
	k8sConfig, err := getK8sConfig()
	if err != nil {
		return nil, fmt.Errorf("Watson failed to get k8s config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		return nil, fmt.Errorf("Watson failed to create k8s clientset: %w", err)
	}

	log.Println("Watson: Kubernetes pod health analyzer initialized")
	return &Watson{
		clientset: clientset,
		config:    config,
	}, nil
}

// getK8sConfig attempts to get Kubernetes configuration
func getK8sConfig() (*rest.Config, error) {
	// Try in-cluster config first
	config, err := rest.InClusterConfig()
	if err == nil {
		return config, nil
	}

	// Fall back to kubeconfig
	var kubeconfig string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = filepath.Join(home, ".kube", "config")
	}

	if kubeconfigEnv := os.Getenv("KUBECONFIG"); kubeconfigEnv != "" {
		kubeconfig = kubeconfigEnv
	}

	return clientcmd.BuildConfigFromFlags("", kubeconfig)
}

// DiscoverPods discovers pods based on Watson configuration
func (w *Watson) DiscoverPods(ctx context.Context) ([]corev1.Pod, error) {
	var allPods []corev1.Pod

	// Get all accessible namespaces first
	allNamespaces, err := w.clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("Watson failed to list namespaces: %w", err)
	}

	// Determine which namespaces to analyze
	namespacesToAnalyze, err := w.filterNamespaces(allNamespaces.Items)
	if err != nil {
		return nil, fmt.Errorf("Watson failed to filter namespaces: %w", err)
	}

	log.Printf("Watson: Analyzing pods in %d namespaces: %v", len(namespacesToAnalyze), namespacesToAnalyze)

	for _, namespace := range namespacesToAnalyze {
		listOptions := metav1.ListOptions{}
		if w.config.Kubernetes.LabelSelector != "" {
			listOptions.LabelSelector = w.config.Kubernetes.LabelSelector
		}
		if w.config.Kubernetes.FieldSelector != "" {
			listOptions.FieldSelector = w.config.Kubernetes.FieldSelector
		}

		pods, err := w.clientset.CoreV1().Pods(namespace).List(ctx, listOptions)
		if err != nil {
			log.Printf("Watson warning: failed to list pods in namespace %s: %v", namespace, err)
			continue
		}

		log.Printf("Watson: Found %d pods in namespace %s", len(pods.Items), namespace)
		allPods = append(allPods, pods.Items...)
	}

	return allPods, nil
}

// filterNamespaces filters namespaces based on regex patterns
func (w *Watson) filterNamespaces(allNamespaces []corev1.Namespace) ([]string, error) {
	var namespacesToAnalyze []string

	// If no regex patterns specified, use all namespaces
	if len(w.config.Kubernetes.NamespaceRegex) == 0 {
		for _, ns := range allNamespaces {
			namespacesToAnalyze = append(namespacesToAnalyze, ns.Name)
		}
		return namespacesToAnalyze, nil
	}

	// Create a set to avoid duplicates
	namespaceSet := make(map[string]bool)

	// Add regex pattern matches
	for _, pattern := range w.config.Kubernetes.NamespaceRegex {
		regex, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("Watson: invalid namespace regex pattern '%s': %w", pattern, err)
		}

		for _, ns := range allNamespaces {
			if regex.MatchString(ns.Name) {
				namespaceSet[ns.Name] = true
			}
		}
	}

	// Convert set to slice
	for ns := range namespaceSet {
		namespacesToAnalyze = append(namespacesToAnalyze, ns)
	}

	// Sort for consistent output
	sort.Strings(namespacesToAnalyze)

	return namespacesToAnalyze, nil
}
