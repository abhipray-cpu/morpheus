package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// ============================================================================
// Configuration Types
// ============================================================================

type Config struct {
	Rules         []Rule                   `yaml:"rules"`
	TestOrders    []map[string]any `yaml:"testOrders"`
	TestCustomers []map[string]any `yaml:"testCustomers"`
	TestProducts  []map[string]any `yaml:"testProducts"`
}

type Rule struct {
	Name            string           `yaml:"name"`
	Description     string           `yaml:"description"`
	Condition       Condition        `yaml:"condition"`
	Transformations []Transformation `yaml:"transformations"`
}

type Condition struct {
	Field    string      `yaml:"field"`
	Operator string      `yaml:"operator"`
	Value    any `yaml:"value"`
}

type Transformation struct {
	Type   string                 `yaml:"type"`
	Config map[string]any `yaml:"config"`
}

// ============================================================================
// Rule Engine
// ============================================================================

type RuleEngine struct {
	rules []Rule
}

func NewRuleEngine(rules []Rule) *RuleEngine {
	return &RuleEngine{rules: rules}
}

func (re *RuleEngine) Evaluate(data map[string]any) map[string]any {
	result := copyMap(data)
	appliedRules := []string{}

	for _, rule := range re.rules {
		if re.evaluateCondition(rule.Condition, result) {
			appliedRules = append(appliedRules, rule.Name)
			result = re.applyTransformations(rule.Transformations, result)
		}
	}

	// Add metadata about applied rules
	result["_applied_rules"] = appliedRules

	return result
}

func (re *RuleEngine) evaluateCondition(cond Condition, data map[string]any) bool {
	value, exists := data[cond.Field]
	if !exists {
		return false
	}

	switch cond.Operator {
	case "equals":
		return fmt.Sprint(value) == fmt.Sprint(cond.Value)

	case "not_equals":
		return fmt.Sprint(value) != fmt.Sprint(cond.Value)

	case "greater_than":
		v1, ok1 := toFloat64(value)
		v2, ok2 := toFloat64(cond.Value)
		return ok1 && ok2 && v1 > v2

	case "less_than":
		v1, ok1 := toFloat64(value)
		v2, ok2 := toFloat64(cond.Value)
		return ok1 && ok2 && v1 < v2

	case "contains":
		str := fmt.Sprint(value)
		search := fmt.Sprint(cond.Value)
		return strings.Contains(str, search)

	case "in_list":
		if list, ok := cond.Value.([]any); ok {
			valueStr := fmt.Sprint(value)
			for _, item := range list {
				if fmt.Sprint(item) == valueStr {
					return true
				}
			}
		}
		return false

	default:
		return false
	}
}

func (re *RuleEngine) applyTransformations(transformations []Transformation, data map[string]any) map[string]any {
	result := copyMap(data)

	for _, trans := range transformations {
		result = re.applyTransformation(trans, result)
	}

	return result
}

func (re *RuleEngine) applyTransformation(trans Transformation, data map[string]any) map[string]any {
	result := copyMap(data)

	switch trans.Type {
	case "apply_discount":
		result = applyDiscount(result, trans.Config)

	case "set_shipping":
		result = setShipping(result, trans.Config)

	case "add_field":
		result = addField(result, trans.Config)

	case "calculate_tax":
		result = calculateTax(result, trans.Config)

	case "calculate_total":
		result = calculateTotal(result)

	case "mask_email":
		result = maskEmail(result)

	case "mask_phone":
		result = maskPhone(result)

	case "normalize_email":
		result = normalizeEmail(result)

	case "trim_string":
		result = trimString(result, trans.Config)

	case "capitalize":
		result = capitalizeField(result, trans.Config)
	}

	return result
}

// ============================================================================
// Transformation Functions (Real Data Operations!)
// ============================================================================

func applyDiscount(data map[string]any, config map[string]any) map[string]any {
	result := copyMap(data)

	percent, _ := toFloat64(config["percent"])
	reason := fmt.Sprint(config["reason"])

	if subtotal, ok := toFloat64(result["subtotal"]); ok {
		discount := subtotal * (percent / 100.0)
		newSubtotal := subtotal - discount

		result["discount_percent"] = percent
		result["discount_amount"] = fmt.Sprintf("%.2f", discount)
		result["discount_reason"] = reason
		result["subtotal_after_discount"] = fmt.Sprintf("%.2f", newSubtotal)
		result["subtotal"] = newSubtotal
	}

	return result
}

func setShipping(data map[string]any, config map[string]any) map[string]any {
	result := copyMap(data)

	shippingType := fmt.Sprint(config["type"])
	priority := fmt.Sprint(config["priority"])

	result["shipping_type"] = shippingType
	result["shipping_priority"] = priority

	if shippingType == "FREE" {
		result["shipping_cost"] = 0.0
	}

	return result
}

func addField(data map[string]any, config map[string]any) map[string]any {
	result := copyMap(data)

	field := fmt.Sprint(config["field"])
	value := config["value"]

	result[field] = value

	return result
}

func calculateTax(data map[string]any, config map[string]any) map[string]any {
	result := copyMap(data)

	rate, _ := toFloat64(config["rate"])

	// Try subtotal first, then price
	var amount float64
	if subtotal, ok := toFloat64(result["subtotal"]); ok {
		amount = subtotal
	} else if price, ok := toFloat64(result["price"]); ok {
		amount = price
	} else {
		return result
	}

	tax := amount * rate
	result["tax"] = fmt.Sprintf("%.2f", tax)
	result["tax_rate"] = fmt.Sprintf("%.1f%%", rate*100)

	return result
}

func calculateTotal(data map[string]any) map[string]any {
	result := copyMap(data)

	subtotal, _ := toFloat64(result["subtotal"])
	tax, _ := toFloat64(result["tax"])
	shippingCost, _ := toFloat64(result["shipping_cost"])

	total := subtotal + tax + shippingCost
	result["total"] = fmt.Sprintf("%.2f", total)

	return result
}

func maskEmail(data map[string]any) map[string]any {
	result := copyMap(data)

	if email, ok := result["email"].(string); ok {
		parts := strings.Split(email, "@")
		if len(parts) == 2 && len(parts[0]) > 0 {
			masked := string(parts[0][0]) + "***@" + parts[1]
			result["email"] = masked
			result["email_masked"] = true
		}
	}

	return result
}

func maskPhone(data map[string]any) map[string]any {
	result := copyMap(data)

	if phone, ok := result["phone"].(string); ok {
		parts := strings.Split(phone, "-")
		if len(parts) == 3 {
			masked := "***-***-" + parts[2]
			result["phone"] = masked
			result["phone_masked"] = true
		}
	}

	return result
}

func normalizeEmail(data map[string]any) map[string]any {
	result := copyMap(data)

	if email, ok := result["email"].(string); ok {
		result["email"] = strings.ToLower(strings.TrimSpace(email))
	}

	return result
}

func trimString(data map[string]any, config map[string]any) map[string]any {
	result := copyMap(data)

	field := fmt.Sprint(config["field"])

	if value, ok := result[field].(string); ok {
		result[field] = strings.TrimSpace(value)
	}

	return result
}

func capitalizeField(data map[string]any, config map[string]any) map[string]any {
	result := copyMap(data)

	field := fmt.Sprint(config["field"])

	if value, ok := result[field].(string); ok {
		words := strings.Fields(value)
		for i, word := range words {
			if len(word) > 0 {
				words[i] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
			}
		}
		result[field] = strings.Join(words, " ")
	}

	return result
}

// ============================================================================
// Helper Functions
// ============================================================================

func copyMap(m map[string]any) map[string]any {
	result := make(map[string]any)
	for k, v := range m {
		result[k] = v
	}
	return result
}

func toFloat64(v any) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case string:
		var f float64
		_, err := fmt.Sscanf(val, "%f", &f)
		return f, err == nil
	default:
		return 0, false
	}
}

// ============================================================================
// Main Application
// ============================================================================

func main() {
	configPath := flag.String("config", "rules.orders.yaml", "Path to rules configuration file")
	flag.Parse()

	fmt.Println("===========================================")
	fmt.Println("Rule Engine + Data Transformation Example")
	fmt.Println("===========================================")
	fmt.Printf("Using config: %s\n\n", *configPath)

	// Load configuration
	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create rule engine
	engine := NewRuleEngine(config.Rules)

	// Display rules
	fmt.Printf("1. RULES: Loaded %d rules\n", len(config.Rules))
	for i, rule := range config.Rules {
		fmt.Printf("   %d. %s\n", i+1, rule.Name)
		fmt.Printf("      Condition: %s %s %v\n", rule.Condition.Field, rule.Condition.Operator, rule.Condition.Value)
		fmt.Printf("      Transformations: %d operations\n", len(rule.Transformations))
	}

	// Process test data
	fmt.Println("\n2. PROCESSING: Applying rules to test data...")

	// Determine which test data to use
	var testData []map[string]any
	var dataType string

	if len(config.TestOrders) > 0 {
		testData = config.TestOrders
		dataType = "Order"
	} else if len(config.TestCustomers) > 0 {
		testData = config.TestCustomers
		dataType = "Customer"
	} else if len(config.TestProducts) > 0 {
		testData = config.TestProducts
		dataType = "Product"
	}

	for i, data := range testData {
		fmt.Printf("\n   %s %d:\n", dataType, i+1)
		fmt.Printf("   INPUT:\n")
		printData(data, "      ")

		// Apply rules and transformations
		result := engine.Evaluate(data)

		fmt.Printf("\n   OUTPUT (after applying rules):\n")
		printData(result, "      ")

		// Show which rules were applied
		if appliedRules, ok := result["_applied_rules"].([]string); ok {
			fmt.Printf("\n   ✅ Applied %d rules:\n", len(appliedRules))
			for _, ruleName := range appliedRules {
				fmt.Printf("      • %s\n", ruleName)
			}
		}

		fmt.Println("   " + strings.Repeat("-", 60))
	}

	fmt.Println("\n===========================================")
	fmt.Println("✅ Demo complete!")
	fmt.Println("===========================================")
	fmt.Println("\nTry running with different configs:")
	fmt.Println("  go run . -config rules.orders.yaml     # E-commerce order processing")
	fmt.Println("  go run . -config rules.customers.yaml  # Customer data transformation")
	fmt.Println("  go run . -config rules.products.yaml   # Product catalog management")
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

func printData(data map[string]any, indent string) {
	// Print in sorted order for consistency
	keys := make([]string, 0, len(data))
	for k := range data {
		// Skip internal fields
		if strings.HasPrefix(k, "_") {
			continue
		}
		keys = append(keys, k)
	}

	for _, key := range keys {
		value := data[key]
		fmt.Printf("%s%s: %v\n", indent, key, value)
	}
}
