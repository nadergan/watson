package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v2"
)

// LoadWatsonConfig loads Watson configuration from file and environment variables
func LoadWatsonConfig() (*WatsonConfig, error) {
	config := &WatsonConfig{
		OpenAI: OpenAIConfig{
			Model: "gpt-4",
		},
		Kubernetes: KubernetesConfig{
			NamespaceRegex: []string{},
		},
		Analysis: AnalysisConfig{
			LogLines:     50,
			Interval:     "5m",
			OutputFormat: "json",
		},
	}

	// Load from config file if it exists
	if configFile := os.Getenv("WATSON_CONFIG_FILE"); configFile != "" {
		if err := loadWatsonConfigFromFile(config, configFile); err != nil {
			return nil, err
		}
	} else if _, err := os.Stat("watson-config.yaml"); err == nil {
		if err := loadWatsonConfigFromFile(config, "watson-config.yaml"); err != nil {
			return nil, err
		}
	} else if _, err := os.Stat("config.yaml"); err == nil {
		if err := loadWatsonConfigFromFile(config, "config.yaml"); err != nil {
			return nil, err
		}
	}

	// Override with environment variables
	if apiKey := os.Getenv("WATSON_OPENAI_API_KEY"); apiKey != "" {
		config.OpenAI.APIKey = apiKey
	} else if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		config.OpenAI.APIKey = apiKey
	}
	if model := os.Getenv("WATSON_OPENAI_MODEL"); model != "" {
		config.OpenAI.Model = model
	} else if model := os.Getenv("OPENAI_MODEL"); model != "" {
		config.OpenAI.Model = model
	}
	if namespaceRegex := os.Getenv("WATSON_K8S_NAMESPACE_REGEX"); namespaceRegex != "" {
		config.Kubernetes.NamespaceRegex = strings.Split(namespaceRegex, ",")
		// Trim whitespace from each pattern
		for i, pattern := range config.Kubernetes.NamespaceRegex {
			config.Kubernetes.NamespaceRegex[i] = strings.TrimSpace(pattern)
		}
	} else if namespaceRegex := os.Getenv("K8S_NAMESPACE_REGEX"); namespaceRegex != "" {
		config.Kubernetes.NamespaceRegex = strings.Split(namespaceRegex, ",")
		// Trim whitespace from each pattern
		for i, pattern := range config.Kubernetes.NamespaceRegex {
			config.Kubernetes.NamespaceRegex[i] = strings.TrimSpace(pattern)
		}
	}
	if labelSelector := os.Getenv("WATSON_K8S_LABEL_SELECTOR"); labelSelector != "" {
		config.Kubernetes.LabelSelector = labelSelector
	} else if labelSelector := os.Getenv("K8S_LABEL_SELECTOR"); labelSelector != "" {
		config.Kubernetes.LabelSelector = labelSelector
	}
	if fieldSelector := os.Getenv("WATSON_K8S_FIELD_SELECTOR"); fieldSelector != "" {
		config.Kubernetes.FieldSelector = fieldSelector
	} else if fieldSelector := os.Getenv("K8S_FIELD_SELECTOR"); fieldSelector != "" {
		config.Kubernetes.FieldSelector = fieldSelector
	}
	if logLines := os.Getenv("WATSON_LOG_LINES"); logLines != "" {
		if lines, err := strconv.Atoi(logLines); err == nil {
			config.Analysis.LogLines = lines
		}
	} else if logLines := os.Getenv("LOG_LINES"); logLines != "" {
		if lines, err := strconv.Atoi(logLines); err == nil {
			config.Analysis.LogLines = lines
		}
	}
	if interval := os.Getenv("WATSON_ANALYSIS_INTERVAL"); interval != "" {
		config.Analysis.Interval = interval
	} else if interval := os.Getenv("ANALYSIS_INTERVAL"); interval != "" {
		config.Analysis.Interval = interval
	}
	if outputFormat := os.Getenv("WATSON_OUTPUT_FORMAT"); outputFormat != "" {
		config.Analysis.OutputFormat = outputFormat
	} else if outputFormat := os.Getenv("OUTPUT_FORMAT"); outputFormat != "" {
		config.Analysis.OutputFormat = outputFormat
	}

	// Validate required fields
	if config.OpenAI.APIKey == "" {
		return nil, fmt.Errorf("Watson requires OpenAI API key (set WATSON_OPENAI_API_KEY or OPENAI_API_KEY environment variable, or api_key in watson-config.yaml)")
	}

	return config, nil
}

// loadWatsonConfigFromFile loads Watson configuration from a YAML file
func loadWatsonConfigFromFile(config *WatsonConfig, filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("Watson failed to read config file %s: %w", filename, err)
	}

	if err := yaml.Unmarshal(data, config); err != nil {
		return fmt.Errorf("Watson failed to parse config file %s: %w", filename, err)
	}

	log.Printf("Watson: Loaded configuration from %s", filename)
	return nil
}

// CreateWatsonSampleConfig creates a sample Watson configuration file
func CreateWatsonSampleConfig() {
	config := WatsonConfig{
		OpenAI: OpenAIConfig{
			APIKey: "your-openai-api-key",
			Model:  "gpt-4",
		},
		Kubernetes: KubernetesConfig{
			NamespaceRegex: []string{"^(default|kube-system)$", "prod-.*", "staging-.*"},
			LabelSelector:  "app=my-app",
			FieldSelector:  "status.phase=Running",
		},
		Analysis: AnalysisConfig{
			LogLines:     75,
			Interval:     "5m",
			OutputFormat: "json",
		},
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		log.Fatalf("Watson failed to marshal sample config: %v", err)
	}

	if err := os.WriteFile("watson-config.yaml", data, 0644); err != nil {
		log.Fatalf("Watson failed to write sample config: %v", err)
	}

	fmt.Println("Watson sample config (watson-config.yaml) created successfully!")
	fmt.Println("\nTo get started with Watson:")
	fmt.Println("1. Edit watson-config.yaml and add your OpenAI API key")
	fmt.Println("2. Run: go run main.go")
	fmt.Println("3. Or run: go run main.go discover")
	fmt.Println("4. Or run: go run main.go analyze <namespace> <pod-name>")
	fmt.Println("5. Or run: go run main.go continuous")
}
