package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConnectionConfig(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Connection.URI != "mongodb://localhost:27017" {
		t.Errorf("Expected URI 'mongodb://localhost:27017', got '%s'", cfg.Connection.URI)
	}
	if cfg.Connection.Database != "testdb" {
		t.Errorf("Expected Database 'testdb', got '%s'", cfg.Connection.Database)
	}
}

func TestLoadGenerateConfig(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

generate:
  collection: "orders"
  count: 10000
  batch_size: 500
  concurrency: 10
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Generate.Collection != "orders" {
		t.Errorf("Expected Collection 'orders', got '%s'", cfg.Generate.Collection)
	}
	if cfg.Generate.Count != 10000 {
		t.Errorf("Expected Count 10000, got %d", cfg.Generate.Count)
	}
	if cfg.Generate.BatchSize != 500 {
		t.Errorf("Expected BatchSize 500, got %d", cfg.Generate.BatchSize)
	}
	if cfg.Generate.Concurrency != 10 {
		t.Errorf("Expected Concurrency 10, got %d", cfg.Generate.Concurrency)
	}
}

func TestLoadBenchConfig(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

bench:
  collection: "users"
  concurrency: 20
  duration: "30s"
  rate_limit: 1000
  warmup: "5s"
  sample_size: 5000
  operations:
    - type: "find"
      weight: 50
      params:
        filter: {"status": "active"}
    - type: "insert"
      weight: 30
      params:
        document: {"name": "test"}
    - type: "update"
      weight: 20
      params:
        filter: {"status": "pending"}
        update: {"$set": {"status": "active"}}
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Bench.Collection != "users" {
		t.Errorf("Expected Collection 'users', got '%s'", cfg.Bench.Collection)
	}
	if cfg.Bench.Concurrency != 20 {
		t.Errorf("Expected Concurrency 20, got %d", cfg.Bench.Concurrency)
	}
	if cfg.Bench.Duration != "30s" {
		t.Errorf("Expected Duration '30s', got '%s'", cfg.Bench.Duration)
	}
	if cfg.Bench.RateLimit != 1000 {
		t.Errorf("Expected RateLimit 1000, got %d", cfg.Bench.RateLimit)
	}
	if cfg.Bench.Warmup != "5s" {
		t.Errorf("Expected Warmup '5s', got '%s'", cfg.Bench.Warmup)
	}
	if cfg.Bench.SampleSize != 5000 {
		t.Errorf("Expected SampleSize 5000, got %d", cfg.Bench.SampleSize)
	}
	if len(cfg.Bench.Operations) != 3 {
		t.Fatalf("Expected 3 operations, got %d", len(cfg.Bench.Operations))
	}

	findOp := cfg.Bench.Operations[0]
	if findOp.Type != "find" {
		t.Errorf("Expected operation type 'find', got '%s'", findOp.Type)
	}
	if findOp.Weight != 50 {
		t.Errorf("Expected operation weight 50, got %d", findOp.Weight)
	}
}

func TestValidateMissingConnection(t *testing.T) {
	yamlContent := `
generate:
  collection: "users"
  count: 1000
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	_, err := Load(tmpFile)
	if err == nil {
		t.Fatal("Expected error for missing connection config")
	}
	if err.Error() != "connection.uri is required" {
		t.Errorf("Expected error 'connection.uri is required', got '%s'", err.Error())
	}
}

func TestValidateZeroCount(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

generate:
  collection: "users"
  count: 0
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	_, err := Load(tmpFile)
	if err == nil {
		t.Fatal("Expected error for zero count")
	}
	if err.Error() != "generate.count must be greater than 0" {
		t.Errorf("Expected error 'generate.count must be greater than 0', got '%s'", err.Error())
	}
}

func TestValidateMissingDatabase(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"

generate:
  collection: "users"
  count: 1000
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	_, err := Load(tmpFile)
	if err == nil {
		t.Fatal("Expected error for missing database")
	}
	if err.Error() != "connection.database is required" {
		t.Errorf("Expected error 'connection.database is required', got '%s'", err.Error())
	}
}

func TestValidateBenchMissingDuration(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

bench:
  collection: "users"
  operations:
    - type: "find"
      weight: 50
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	_, err := Load(tmpFile)
	if err == nil {
		t.Fatal("Expected error for missing duration and operation_count")
	}
	if err.Error() != "bench.duration or bench.operation_count is required" {
		t.Errorf("Expected error 'bench.duration or bench.operation_count is required', got '%s'", err.Error())
	}
}

func TestValidateBenchEmptyOperations(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

bench:
  collection: "users"
  duration: "30s"
  operations: []
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	_, err := Load(tmpFile)
	if err == nil {
		t.Fatal("Expected error for empty operations")
	}
	if err.Error() != "bench.operations cannot be empty" {
		t.Errorf("Expected error 'bench.operations cannot be empty', got '%s'", err.Error())
	}
}

func TestValidateBenchMissingOperationType(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

bench:
  collection: "users"
  duration: "30s"
  operations:
    - weight: 50
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	_, err := Load(tmpFile)
	if err == nil {
		t.Fatal("Expected error for missing operation type")
	}
	if err.Error() != "operation[0].type is required" {
		t.Errorf("Expected error 'operation[0].type is required', got '%s'", err.Error())
	}
}

func TestValidateBenchZeroWeight(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

bench:
  collection: "users"
  duration: "30s"
  operations:
    - type: "find"
      weight: 0
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	_, err := Load(tmpFile)
	if err == nil {
		t.Fatal("Expected error for zero weight")
	}
	if err.Error() != "operation[0].weight must be greater than 0" {
		t.Errorf("Expected error 'operation[0].weight must be greater than 0', got '%s'", err.Error())
	}
}

func TestDefaults(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

generate:
  collection: "users"
  count: 1000

bench:
  collection: "users"
  duration: "30s"
  operations:
    - type: "find"
      weight: 50
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Generate.BatchSize != 500 {
		t.Errorf("Expected default BatchSize 500, got %d", cfg.Generate.BatchSize)
	}
	if cfg.Generate.Concurrency != 10 {
		t.Errorf("Expected default Concurrency 10, got %d", cfg.Generate.Concurrency)
	}
	if cfg.Bench.Concurrency != 10 {
		t.Errorf("Expected default Concurrency 10, got %d", cfg.Bench.Concurrency)
	}
	if cfg.Bench.SampleSize != 10000 {
		t.Errorf("Expected default SampleSize 10000, got %d", cfg.Bench.SampleSize)
	}
}

func TestBenchWithOperationCount(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

bench:
  collection: "users"
  operation_count: 50000
  operations:
    - type: "find"
      weight: 50
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Bench.OpCount != 50000 {
		t.Errorf("Expected OpCount 50000, got %d", cfg.Bench.OpCount)
	}
}

func TestGenerateEnums(t *testing.T) {
	yamlContent := `
connection:
  uri: "mongodb://localhost:27017"
  database: "testdb"

generate:
  collection: "orders"
  count: 1000
  schema:
    currency:
      type: "enum"
      values: ["USD", "EUR"]
    pay_status:
      type: "enum"
      values: ["2000", "3000"]
    amount:
      type: "float"
      min: 0.0
      max: 100.0
`
	tmpFile := createTempYAML(t, yamlContent)
	defer os.Remove(tmpFile)

	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	enums := cfg.Generate.Enums()
	if len(enums) != 2 {
		t.Fatalf("expected 2 enum fields, got %d", len(enums))
	}
	if len(enums["currency"]) != 2 || enums["currency"][0] != "USD" {
		t.Errorf("unexpected currency enums: %v", enums["currency"])
	}
	if len(enums["pay_status"]) != 2 || enums["pay_status"][0] != "2000" {
		t.Errorf("unexpected pay_status enums: %v", enums["pay_status"])
	}
	if _, ok := enums["amount"]; ok {
		t.Error("amount should not be in enums (type is float, not enum)")
	}
}

func createTempYAML(t *testing.T, content string) string {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	return tmpFile
}
