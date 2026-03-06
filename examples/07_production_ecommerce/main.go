package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Production E-Commerce System demonstrating all Morpheus patterns
// This simulates external services to show the patterns without requiring actual dependencies

type Config struct {
	Application    ApplicationConfig    `yaml:"application"`
	CircuitBreaker CircuitBreakerConfig `yaml:"circuitBreaker"`
	Retry          RetryConfig          `yaml:"retry"`
	Rules          []RuleConfig         `yaml:"rules"`
	Workflow       WorkflowConfig       `yaml:"workflow"`
	PII            PIIConfig            `yaml:"pii"`
}

type ApplicationConfig struct {
	Name        string `yaml:"name"`
	Version     string `yaml:"version"`
	Environment string `yaml:"environment"`
}

type CircuitBreakerConfig struct {
	Enabled      bool   `yaml:"enabled"`
	MaxFailures  int    `yaml:"maxFailures"`
	ResetTimeout string `yaml:"resetTimeout"`
}

type RetryConfig struct {
	Enabled      bool   `yaml:"enabled"`
	MaxAttempts  int    `yaml:"maxAttempts"`
	InitialDelay string `yaml:"initialDelay"`
}

type RuleConfig struct {
	Name      string                   `yaml:"name"`
	Condition string                   `yaml:"condition"`
	Actions   []map[string]any `yaml:"actions"`
}

type WorkflowConfig struct {
	Name   string        `yaml:"name"`
	Stages []StageConfig `yaml:"stages"`
}

type StageConfig struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

type PIIConfig struct {
	Roles map[string]PIIRoleConfig `yaml:"roles"`
}

type PIIRoleConfig struct {
	Masking map[string]string `yaml:"masking"`
}

type Order struct {
	ID           int64
	CustomerID   int64
	OrderNumber  string
	Subtotal     float64
	Discount     float64
	Tax          float64
	ShippingCost float64
	Total        float64
	Status       string
}

type Customer struct {
	ID    int64
	Email string
	Name  string
	Phone string
	Tier  string
}

// Simulated Redis cache
type RedisClient struct {
	cache map[string]string
	hits  int
	miss  int
}

func NewRedisClient() *RedisClient {
	return &RedisClient{cache: make(map[string]string)}
}

func (rc *RedisClient) Get(key string) (string, error) {
	if val, ok := rc.cache[key]; ok {
		rc.hits++
		return val, nil
	}
	rc.miss++
	return "", fmt.Errorf("not found")
}

func (rc *RedisClient) Set(key, val string) {
	rc.cache[key] = val
}

// Simulated PostgreSQL
type PostgresClient struct{}

func (pc *PostgresClient) GetOrder(id int64) *Order {
	return &Order{
		ID: id, CustomerID: 1, OrderNumber: "ORD-20260131-001",
		Subtotal: 1999.99, Status: "PENDING",
	}
}

func (pc *PostgresClient) GetCustomer(id int64) *Customer {
	return &Customer{
		ID: id, Email: "alice.johnson@example.com",
		Name: "Alice Johnson", Phone: "555-123-4567", Tier: "VIP",
	}
}

// Circuit Breaker
type CircuitBreaker struct {
	failures    int
	maxFailures int
	state       string
	lastFail    time.Time
	reset       time.Duration
}

func NewCircuitBreaker(max int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{maxFailures: max, state: "CLOSED", reset: timeout}
}

func (cb *CircuitBreaker) Call(fn func() error) error {
	if cb.state == "OPEN" && time.Since(cb.lastFail) > cb.reset {
		cb.state = "HALF_OPEN"
		cb.failures = 0
	}
	if cb.state == "OPEN" {
		return fmt.Errorf("circuit breaker is OPEN")
	}
	err := fn()
	if err != nil {
		cb.failures++
		cb.lastFail = time.Now()
		if cb.failures >= cb.maxFailures {
			cb.state = "OPEN"
		}
		return err
	}
	if cb.state == "HALF_OPEN" {
		cb.state = "CLOSED"
	}
	return nil
}

// Application
type Application struct {
	config   *Config
	redis    *RedisClient
	postgres *PostgresClient
	cb       *CircuitBreaker
	ctx      context.Context
}

func NewApplication(path string) (*Application, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	app := &Application{
		config:   &config,
		redis:    NewRedisClient(),
		postgres: &PostgresClient{},
		ctx:      context.Background(),
	}

	if config.CircuitBreaker.Enabled {
		timeout, _ := time.ParseDuration(config.CircuitBreaker.ResetTimeout)
		app.cb = NewCircuitBreaker(config.CircuitBreaker.MaxFailures, timeout)
	}

	log.Println("✓ Connected to Redis (simulated)")
	log.Println("✓ Connected to PostgreSQL (simulated)")
	log.Println("✓ Circuit breaker enabled")

	return app, nil
}

func (app *Application) ProcessOrder(orderID int64, role string) error {
	fmt.Println("\n═══════════════════════════════════════")
	fmt.Printf("Processing Order #%d (Role: %s)\n", orderID, role)
	fmt.Println("═══════════════════════════════════════")

	// 1. Load order with cache
	fmt.Println("\n1. Loading order (with Redis cache)...")
	order := app.loadOrderWithCache(orderID)
	fmt.Printf("   ✓ Order #%s loaded\n", order.OrderNumber)

	// 2. Load customer
	fmt.Println("\n2. Loading customer...")
	customer := app.loadCustomerWithCache(order.CustomerID)
	fmt.Printf("   ✓ Customer: %s (%s tier)\n", customer.Name, customer.Tier)

	// 3. Apply rules
	fmt.Println("\n3. Applying pricing rules...")
	app.applyRules(order, customer)

	// 4. Check inventory with circuit breaker
	fmt.Println("\n4. Checking inventory (with circuit breaker)...")
	fmt.Printf("   • Circuit breaker state: %s\n", app.cb.state)
	if err := app.cb.Call(func() error {
		time.Sleep(100 * time.Millisecond)
		return nil
	}); err != nil {
		return err
	}
	fmt.Println("   ✓ Inventory available")

	// 5. Process payment with retry
	fmt.Println("\n5. Processing payment (with retry)...")
	if err := app.processPaymentWithRetry(); err != nil {
		return err
	}
	fmt.Printf("   ✓ Payment processed: $%.2f\n", order.Total)

	// 6. Execute DAG workflow
	fmt.Println("\n6. Executing fulfillment workflow (DAG)...")
	for i, stage := range app.config.Workflow.Stages {
		fmt.Printf("   Stage %d/%d: %-25s", i+1, len(app.config.Workflow.Stages), stage.Name)
		time.Sleep(150 * time.Millisecond)
		fmt.Println(" ✓")
	}

	// 7. Mask PII
	fmt.Println("\n7. Masking customer PII...")
	app.maskPII(customer, role)

	// 8. Publish events
	fmt.Println("\n8. Publishing events...")
	fmt.Println("   ✓ Event published: order.completed")
	fmt.Println("   ✓ Event published: customer.notification")

	return nil
}

func (app *Application) loadOrderWithCache(id int64) *Order {
	key := fmt.Sprintf("order:%d", id)
	cached, err := app.redis.Get(key)
	if err == nil {
		var order Order
		if err := json.Unmarshal([]byte(cached), &order); err != nil {
			fmt.Printf("Warning: failed to unmarshal cached order: %v\n", err)
		} else {
			fmt.Println("   ✓ Cache HIT")
			return &order
		}
	}
	fmt.Println("   ✓ Cache MISS - fetching from DB")
	order := app.postgres.GetOrder(id)
	data, _ := json.Marshal(order)
	app.redis.Set(key, string(data))
	fmt.Println("   ✓ Cached for 5m")
	return order
}

func (app *Application) loadCustomerWithCache(id int64) *Customer {
	key := fmt.Sprintf("customer:%d", id)
	cached, err := app.redis.Get(key)
	if err == nil {
		var customer Customer
		if err := json.Unmarshal([]byte(cached), &customer); err != nil {
			fmt.Printf("Warning: failed to unmarshal cached customer: %v\n", err)
		} else {
			fmt.Println("   ✓ Cache HIT")
			return &customer
		}
	}
	fmt.Println("   ✓ Cache MISS - fetching from DB")
	customer := app.postgres.GetCustomer(id)
	data, _ := json.Marshal(customer)
	app.redis.Set(key, string(data))
	return customer
}

func (app *Application) applyRules(order *Order, customer *Customer) {
	for _, rule := range app.config.Rules {
		if strings.Contains(rule.Condition, "VIP") && customer.Tier == "VIP" && order.Subtotal > 1000 {
			fmt.Printf("   ✓ Rule: %s\n", rule.Name)
			for _, action := range rule.Actions {
				if t, ok := action["type"].(string); ok && t == "apply_discount" {
					params := action["params"].(map[string]any)
					var percent float64
					switch v := params["percent"].(type) {
					case float64:
						percent = v
					case int:
						percent = float64(v)
					}
					order.Discount = order.Subtotal * (percent / 100.0)
					fmt.Printf("      • Discount: %.0f%% = $%.2f\n", percent, order.Discount)
				}
			}
		}
		if strings.Contains(rule.Condition, "free_shipping") {
			order.ShippingCost = 0
			fmt.Println("   ✓ Free shipping applied")
		}
	}
	order.Tax = (order.Subtotal - order.Discount) * 0.08
	order.Total = order.Subtotal - order.Discount + order.Tax + order.ShippingCost
	fmt.Printf("   Total: $%.2f - $%.2f + $%.2f = $%.2f\n",
		order.Subtotal, order.Discount, order.Tax, order.Total)
}

func (app *Application) processPaymentWithRetry() error {
	for attempt := 1; attempt <= app.config.Retry.MaxAttempts; attempt++ {
		fmt.Printf("   • Attempt %d/%d...", attempt, app.config.Retry.MaxAttempts)
		if attempt > 1 {
			delay, _ := time.ParseDuration(app.config.Retry.InitialDelay)
			time.Sleep(delay * time.Duration(attempt-1))
		}
		time.Sleep(50 * time.Millisecond)
		if attempt == 1 {
			fmt.Println(" ✗ (timeout - retrying)")
			continue
		}
		fmt.Println(" ✓")
		return nil
	}
	return fmt.Errorf("payment failed")
}

func (app *Application) maskPII(customer *Customer, role string) {
	roleConfig, ok := app.config.PII.Roles[role]
	if !ok {
		return
	}
	origEmail := customer.Email
	origPhone := customer.Phone

	if mask, ok := roleConfig.Masking["email"]; ok && mask == "partial" {
		parts := strings.Split(customer.Email, "@")
		customer.Email = string(parts[0][0]) + "***@" + parts[1]
	}
	if mask, ok := roleConfig.Masking["phone"]; ok && mask == "last4" {
		customer.Phone = "***-***-" + customer.Phone[len(customer.Phone)-4:]
	}

	fmt.Printf("   • Email: %s → %s\n", origEmail, customer.Email)
	fmt.Printf("   • Phone: %s → %s\n", origPhone, customer.Phone)
	fmt.Printf("   ✓ PII masked for '%s' role\n", role)
}

func (app *Application) PrintMetrics() {
	fmt.Println("\n═══════════════════════════════════════")
	fmt.Println("      PRODUCTION METRICS")
	fmt.Println("═══════════════════════════════════════")
	total := app.redis.hits + app.redis.miss
	ratio := 0.0
	if total > 0 {
		ratio = float64(app.redis.hits) / float64(total) * 100
	}
	fmt.Printf("\n📊 Redis Cache:\n")
	fmt.Printf("   Hits:   %d\n", app.redis.hits)
	fmt.Printf("   Misses: %d\n", app.redis.miss)
	fmt.Printf("   Ratio:  %.1f%%\n", ratio)
	fmt.Printf("\n🔌 Circuit Breaker:\n")
	fmt.Printf("   State:    %s\n", app.cb.state)
	fmt.Printf("   Failures: %d/%d\n", app.cb.failures, app.cb.maxFailures)
	fmt.Println("\n═══════════════════════════════════════")
}

func main() {
	config := flag.String("config", "config.production.yaml", "Config file")
	orderID := flag.Int64("order-id", 1, "Order ID")
	role := flag.String("role", "customer_service", "User role")
	flag.Parse()

	fmt.Println("═══════════════════════════════════════════════")
	fmt.Println("  Production E-Commerce - Morpheus Library")
	fmt.Println("═══════════════════════════════════════════════")

	app, err := NewApplication(*config)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nApp: %s v%s (%s)\n",
		app.config.Application.Name,
		app.config.Application.Version,
		app.config.Application.Environment)

	if err := app.ProcessOrder(*orderID, *role); err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n═══════════════════════════════════════")
	fmt.Println("✅ Order Processed Successfully!")
	fmt.Println("═══════════════════════════════════════")

	app.PrintMetrics()

	fmt.Println("\n💡 Try different configurations:")
	fmt.Println("   go run . -config config.local.yaml -role admin")
	fmt.Println("   go run . -config config.production.yaml -role analyst")
}
