package main

import "time"

// WatsonConfig represents the Watson application configuration
type WatsonConfig struct {
	OpenAI     OpenAIConfig     `yaml:"openai"`
	Kubernetes KubernetesConfig `yaml:"kubernetes"`
	Analysis   AnalysisConfig   `yaml:"analysis"`
}

// OpenAIConfig contains OpenAI-related configuration for Watson
type OpenAIConfig struct {
	APIKey string `yaml:"api_key"`
	Model  string `yaml:"model"`
}

// KubernetesConfig contains Kubernetes-related configuration for Watson
type KubernetesConfig struct {
	NamespaceRegex []string `yaml:"namespace_regex"`
	LabelSelector  string   `yaml:"label_selector"`
	FieldSelector  string   `yaml:"field_selector"`
}

// AnalysisConfig contains Watson analysis-related configuration
type AnalysisConfig struct {
	LogLines     int    `yaml:"log_lines"`
	Interval     string `yaml:"interval"`
	OutputFormat string `yaml:"output_format"`
}

// WatsonHealthAnalysis represents the structure of Watson's health analysis response
type WatsonHealthAnalysis struct {
	PodName          string   `json:"pod_name"`
	Namespace        string   `json:"namespace"`
	Timestamp        string   `json:"timestamp"`
	HealthScore      int      `json:"health_score"`
	Status           string   `json:"status"`
	Issues           []string `json:"issues"`
	Recommendations  []string `json:"recommendations"`
	DetailedAnalysis string   `json:"detailed_analysis"`
	AnalyzedBy       string   `json:"analyzed_by"`

	// Enhanced analysis components
	EventAnalysis    EventAnalysis    `json:"event_analysis"`
	ResourceAnalysis ResourceAnalysis `json:"resource_analysis"`
	RestartAnalysis  RestartAnalysis  `json:"restart_analysis"`
	ProbeAnalysis    ProbeAnalysis    `json:"probe_analysis"`
	SecurityCheck    SecurityCheck    `json:"security_check"`
}

// EventAnalysis analyzes Kubernetes events for patterns
type EventAnalysis struct {
	CriticalEvents   []string       `json:"critical_events"`
	WarningEvents    []string       `json:"warning_events"`
	EventFrequency   map[string]int `json:"event_frequency"`
	LastCriticalTime *time.Time     `json:"last_critical_time,omitempty"`
	EventScore       int            `json:"event_score"`
	CommonPatterns   []string       `json:"common_patterns"`
}

// ResourceAnalysis analyzes resource configuration and usage
type ResourceAnalysis struct {
	HasResourceLimits   bool               `json:"has_resource_limits"`
	HasResourceRequests bool               `json:"has_resource_requests"`
	MissingLimits       []string           `json:"missing_limits"`
	MissingRequests     []string           `json:"missing_requests"`
	ResourceRatios      map[string]float64 `json:"resource_ratios"`
	ResourceScore       int                `json:"resource_score"`
	ResourceIssues      []string           `json:"resource_issues"`
}

// RestartAnalysis analyzes container restart patterns
type RestartAnalysis struct {
	TotalRestarts     int32      `json:"total_restarts"`
	MaxRestarts       int32      `json:"max_restarts"`
	RecentRestarts    int32      `json:"recent_restarts_1h"`
	RestartRate       float64    `json:"restart_rate_per_hour"`
	LastRestartTime   *time.Time `json:"last_restart_time,omitempty"`
	RestartScore      int        `json:"restart_score"`
	RestartPattern    string     `json:"restart_pattern"`
	CrashLoopDetected bool       `json:"crash_loop_detected"`
}

// ProbeAnalysis analyzes health probe configurations
type ProbeAnalysis struct {
	HasLivenessProbe     bool     `json:"has_liveness_probe"`
	HasReadinessProbe    bool     `json:"has_readiness_probe"`
	HasStartupProbe      bool     `json:"has_startup_probe"`
	ProbeFailures        int      `json:"probe_failures"`
	ProbeScore           int      `json:"probe_score"`
	ProbeIssues          []string `json:"probe_issues"`
	ProbeRecommendations []string `json:"probe_recommendations"`
}

// SecurityCheck performs basic security configuration analysis
type SecurityCheck struct {
	RunAsRoot                bool     `json:"run_as_root"`
	Privileged               bool     `json:"privileged"`
	AllowPrivilegeEscalation bool     `json:"allow_privilege_escalation"`
	HasSecurityContext       bool     `json:"has_security_context"`
	ReadOnlyRootFilesystem   bool     `json:"read_only_root_filesystem"`
	SecurityScore            int      `json:"security_score"`
	SecurityIssues           []string `json:"security_issues"`
	SecurityRecommendations  []string `json:"security_recommendations"`
}

// OpenAIRequest represents the request structure for OpenAI API
type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// Message represents a message in the OpenAI conversation
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// OpenAIResponse represents the response from OpenAI API
type OpenAIResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}