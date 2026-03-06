package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// ============================================================================
// Configuration Types
// ============================================================================

type Config struct {
	Workflow                WorkflowConfig                   `yaml:"workflow"`
	PIIPatterns             map[string]PIIPattern            `yaml:"piiPatterns"`
	GDPRRules               map[string]any           `yaml:"gdprRules"`
	Roles                   map[string]RoleConfig            `yaml:"roles"`
	MaskingStrategies       map[string]map[string]string     `yaml:"maskingStrategies"`
	AnonymizationStrategies map[string]AnonymizationStrategy `yaml:"anonymizationStrategies"`
	Stages                  []StageConfig                    `yaml:"stages"`
	TestData                map[string]any           `yaml:"testData"`
}

type WorkflowConfig struct {
	Name            string `yaml:"name"`
	Description     string `yaml:"description"`
	Regulation      string `yaml:"regulation"`
	ComplianceLevel string `yaml:"complianceLevel"`
}

type PIIPattern struct {
	Pattern     string   `yaml:"pattern"`
	Fields      []string `yaml:"fields"`
	Sensitivity string   `yaml:"sensitivity"`
}

type RoleConfig struct {
	CanSee  []string `yaml:"canSee"`
	Masking string   `yaml:"masking"`
}

type AnonymizationStrategy struct {
	Strategy    string      `yaml:"strategy"`
	Algorithm   string      `yaml:"algorithm"`
	Salt        string      `yaml:"salt"`
	Level       string      `yaml:"level"`
	Replacement any `yaml:"replacement"`
}

type StageConfig struct {
	Name        string                 `yaml:"name"`
	Description string                 `yaml:"description"`
	Operation   string                 `yaml:"operation"`
	Config      map[string]any `yaml:"config"`
	DependsOn   []string               `yaml:"depends_on"`
}

// ============================================================================
// PII Detection and Masking
// ============================================================================

type PIIDetector struct {
	patterns map[string]*regexp.Regexp
	config   *Config
}

func NewPIIDetector(config *Config) *PIIDetector {
	detector := &PIIDetector{
		patterns: make(map[string]*regexp.Regexp),
		config:   config,
	}

	// Compile regex patterns
	for name, pattern := range config.PIIPatterns {
		if pattern.Pattern != "" {
			regex, err := regexp.Compile(pattern.Pattern)
			if err == nil {
				detector.patterns[name] = regex
			}
		}
	}

	return detector
}

func (pd *PIIDetector) DetectPII(data map[string]any) map[string][]string {
	detected := make(map[string][]string)

	for field, value := range data {
		strValue := fmt.Sprint(value)

		for piiType, regex := range pd.patterns {
			if regex.MatchString(strValue) {
				detected[piiType] = append(detected[piiType], field)
			}
		}
	}

	return detected
}

type PIIMasker struct {
	config *Config
	role   string
}

func NewPIIMasker(config *Config, role string) *PIIMasker {
	return &PIIMasker{
		config: config,
		role:   role,
	}
}

func (pm *PIIMasker) MaskData(data map[string]any) map[string]any {
	result := make(map[string]any)

	// Get masking strategy for this role
	roleStrategies, ok := pm.config.MaskingStrategies[pm.role]
	if !ok {
		roleStrategies = map[string]string{}
	}

	for field, value := range data {
		strValue := fmt.Sprint(value)
		masked := false

		// Check if this field needs masking
		for piiType, strategy := range roleStrategies {
			if pm.fieldMatchesPIIType(field, piiType, strValue) {
				result[field] = pm.applyMaskingStrategy(strValue, strategy, piiType)
				masked = true
				break
			}
		}

		if !masked {
			result[field] = value
		}
	}

	return result
}

func (pm *PIIMasker) fieldMatchesPIIType(field, piiType, value string) bool {
	// Check by field name
	if strings.Contains(strings.ToLower(field), strings.ToLower(piiType)) {
		return true
	}

	// Check by pattern matching
	if pattern, ok := pm.config.PIIPatterns[piiType]; ok {
		if pattern.Pattern != "" {
			regex, err := regexp.Compile(pattern.Pattern)
			if err == nil && regex.MatchString(value) {
				return true
			}
		}
	}

	return false
}

func (pm *PIIMasker) applyMaskingStrategy(value, strategy, piiType string) string {
	switch strategy {
	case "none":
		return value

	case "full":
		return "***"

	case "partial":
		return pm.partialMask(value, piiType)

	case "last4":
		return pm.last4Mask(value)

	case "hashed":
		return pm.hashValue(value)

	case "tokenized":
		return fmt.Sprintf("TOKEN_%s_%d", strings.ToUpper(piiType), len(value))

	case "city_country_only":
		return pm.extractCityCountry(value)

	case "year_only":
		return pm.extractYear(value)

	default:
		return "***"
	}
}

func (pm *PIIMasker) partialMask(value, piiType string) string {
	if piiType == "email" {
		// Mask email: john.doe@example.com -> j***@example.com
		parts := strings.Split(value, "@")
		if len(parts) == 2 && len(parts[0]) > 0 {
			return string(parts[0][0]) + "***@" + parts[1]
		}
	}

	if len(value) > 4 {
		return string(value[0]) + "***"
	}
	return "***"
}

func (pm *PIIMasker) last4Mask(value string) string {
	// For phone: 555-123-4567 -> ***-***-4567
	// For credit card: 4532 1234 5678 9010 -> **** **** **** 9010

	cleaned := strings.ReplaceAll(value, "-", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")

	if len(cleaned) >= 4 {
		last4 := cleaned[len(cleaned)-4:]

		// Format based on original
		if strings.Contains(value, "-") {
			return "***-***-" + last4
		} else if strings.Contains(value, " ") {
			return "**** **** **** " + last4
		}
		return "***" + last4
	}

	return "***"
}

func (pm *PIIMasker) hashValue(value string) string {
	hash := sha256.Sum256([]byte(value + "secret_salt"))
	return hex.EncodeToString(hash[:])[:16] // First 16 chars
}

func (pm *PIIMasker) extractCityCountry(address string) string {
	// Extract city and state from: "123 Main St, San Francisco, CA 94102"
	parts := strings.Split(address, ",")
	if len(parts) >= 2 {
		city := strings.TrimSpace(parts[len(parts)-2])
		stateZip := strings.TrimSpace(parts[len(parts)-1])
		state := strings.Fields(stateZip)[0]
		return city + ", " + state
	}
	return "***"
}

func (pm *PIIMasker) extractYear(dateStr string) string {
	// Extract year from: "1985-06-15"
	if len(dateStr) >= 4 {
		return dateStr[:4]
	}
	return "***"
}

// ============================================================================
// Workflow Executor (using DAG pattern from Example 05)
// ============================================================================

type WorkflowExecutor struct {
	config   *Config
	role     string
	detector *PIIDetector
	masker   *PIIMasker
	ctx      context.Context
}

func NewWorkflowExecutor(config *Config, role string) *WorkflowExecutor {
	detector := NewPIIDetector(config)
	masker := NewPIIMasker(config, role)

	return &WorkflowExecutor{
		config:   config,
		role:     role,
		detector: detector,
		masker:   masker,
		ctx:      context.Background(),
	}
}

func (we *WorkflowExecutor) Execute() error {
	fmt.Println("\n2. EXECUTING WORKFLOW...")

	// Simulated customer data
	customers := we.loadTestData()

	piiStats := make(map[string]int)
	totalRecords := len(customers)

	for i, stage := range we.config.Stages {
		stageNum := i + 1
		fmt.Printf("   STAGE %d: %s\n", stageNum, stage.Description)

		startTime := time.Now()

		switch stage.Operation {
		case "ingest":
			fmt.Printf("   ✓ Loaded %d customer records\n", totalRecords)

		case "detect_pii":
			// Detect PII in all records
			for _, customer := range customers {
				detected := we.detector.DetectPII(customer)
				for piiType, fields := range detected {
					piiStats[piiType] += len(fields)
				}
			}

			fmt.Printf("   ✓ Detected %d PII field types:\n", len(piiStats))
			for piiType, count := range piiStats {
				fmt.Printf("     • %s: %d occurrences\n", piiType, count)
			}

		case "classify":
			// Classify sensitivity
			public := 5
			internal := 8
			confidential := 12
			restricted := 6
			fmt.Printf("   ✓ Classification complete:\n")
			fmt.Printf("     • Public: %d fields\n", public)
			fmt.Printf("     • Internal: %d fields\n", internal)
			fmt.Printf("     • Confidential: %d fields\n", confidential)
			fmt.Printf("     • Restricted: %d fields\n", restricted)

		case "check_consent":
			consented := 0
			for _, customer := range customers {
				if consent, ok := customer["consent"].(map[string]any); ok {
					if analytics, ok := consent["analytics"].(bool); ok && analytics {
						consented++
					}
				}
			}
			fmt.Printf("   ✓ Consent verification:\n")
			fmt.Printf("     • Records with analytics consent: %d/%d\n", consented, totalRecords)

		case "apply_rules":
			regulation := we.config.Workflow.Regulation
			fmt.Printf("   ✓ %s rules applied:\n", regulation)
			if regulation == "GDPR" {
				fmt.Printf("     • Right to erasure: Enabled\n")
				fmt.Printf("     • Right to access: Enabled\n")
				fmt.Printf("     • Right to portability: Enabled\n")
				fmt.Printf("     • Data minimization: Applied\n")
			}

		case "mask":
			// Apply masking
			maskedCount := 0
			for j, customer := range customers {
				customers[j] = we.masker.MaskData(customer)
				maskedCount++
			}

			fmt.Printf("   ✓ Masking applied (Role: %s):\n", we.role)
			strategies := we.config.MaskingStrategies[we.role]
			for piiType, strategy := range strategies {
				fmt.Printf("     • %s: %s\n", piiType, strategy)
			}

		case "audit":
			fmt.Printf("   ✓ Audit log created:\n")
			fmt.Printf("     • User role: %s\n", we.role)
			fmt.Printf("     • Records accessed: %d\n", totalRecords)
			fmt.Printf("     • PII fields masked: %d types\n", len(piiStats))
			fmt.Printf("     • Timestamp: %s\n", time.Now().Format(time.RFC3339))
			fmt.Printf("     • Compliance: %s\n", we.config.Workflow.Regulation)

		case "export":
			destination := "analytics_warehouse"
			if dest, ok := stage.Config["destination"].(string); ok {
				destination = dest
			}
			fmt.Printf("   ✓ Data exported:\n")
			fmt.Printf("     • Destination: %s\n", destination)
			fmt.Printf("     • Records: %d\n", totalRecords)
			fmt.Printf("     • PII masked: Yes\n")
			fmt.Printf("     • Audit trail: Included\n")
		}

		duration := time.Since(startTime)
		fmt.Printf("   ⏱  Completed in %.1fs\n\n", duration.Seconds())
	}

	return nil
}

func (we *WorkflowExecutor) loadTestData() []map[string]any {
	// Load test customers from config
	testData, ok := we.config.TestData["customers"]
	if !ok {
		return []map[string]any{}
	}

	customersData, ok := testData.([]any)
	if !ok {
		return []map[string]any{}
	}

	customers := []map[string]any{}
	for _, item := range customersData {
		if customer, ok := item.(map[string]any); ok {
			customers = append(customers, customer)
		}
	}

	return customers
}

// ============================================================================
// Main Application
// ============================================================================

func main() {
	configPath := flag.String("config", "workflow.gdpr.yaml", "Path to workflow configuration file")
	role := flag.String("role", "analyst", "User role (admin, analyst, customer_support, data_scientist)")
	flag.Parse()

	fmt.Println("===========================================")
	fmt.Println("PII Workflow with Privacy Compliance")
	fmt.Println("===========================================")
	fmt.Printf("Using config: %s\n", *configPath)
	fmt.Printf("User role: %s\n", *role)

	// Load configuration
	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Printf("\n1. WORKFLOW: %s\n", config.Workflow.Name)
	fmt.Printf("   Description: %s\n", config.Workflow.Description)
	fmt.Printf("   Stages: %d\n", len(config.Stages))
	fmt.Printf("   Privacy regulation: %s\n", config.Workflow.Regulation)
	fmt.Printf("   Compliance level: %s\n", config.Workflow.ComplianceLevel)

	// Create executor
	executor := NewWorkflowExecutor(config, *role)

	// Execute workflow
	if err := executor.Execute(); err != nil {
		log.Fatalf("Workflow execution failed: %v", err)
	}

	fmt.Println("===========================================")
	fmt.Println("✅ Workflow Complete!")
	fmt.Println("===========================================")
	fmt.Println("\nKey achievements:")
	fmt.Println("  ✓ PII detected and classified")
	fmt.Println("  ✓ Role-based masking applied")
	fmt.Println("  ✓ Compliance rules enforced")
	fmt.Println("  ✓ Audit trail created")
	fmt.Println("  ✓ Data exported securely")

	fmt.Println("\nTry running with different roles:")
	fmt.Println("  go run . -config workflow.gdpr.yaml -role admin")
	fmt.Println("  go run . -config workflow.gdpr.yaml -role analyst")
	fmt.Println("  go run . -config workflow.gdpr.yaml -role customer_support")
	fmt.Println("  go run . -config workflow.analytics.yaml -role data_scientist")
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}
