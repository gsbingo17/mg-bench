package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the complete configuration
type Config struct {
	Connection ConnectionConfig `yaml:"connection"`
	Generate   GenerateConfig   `yaml:"generate"`
	Bench      BenchConfig      `yaml:"bench"`
}

// ConnectionConfig holds MongoDB connection settings
type ConnectionConfig struct {
	URI             string `yaml:"uri"`
	Database        string `yaml:"database"`
	ConnectTimeout  string `yaml:"connect_timeout,omitempty"`
	SocketTimeout   string `yaml:"socket_timeout,omitempty"`
	MaxConnIdleTime string `yaml:"max_conn_idle_time,omitempty"`
	MinPoolSize     int    `yaml:"min_pool_size,omitempty"`
	MaxPoolSize     int    `yaml:"max_pool_size,omitempty"`
}

// GenerateConfig holds data generation settings
type GenerateConfig struct {
	Collection  string                 `yaml:"collection"`
	Count       int                    `yaml:"count"`
	BatchSize   int                    `yaml:"batch_size"`
	Concurrency int                    `yaml:"concurrency"`
	Schema      map[string]FieldSchema `yaml:"schema,omitempty"`
}

// Enums extracts enum field values from the schema.
func (g *GenerateConfig) Enums() map[string][]string {
	enums := make(map[string][]string)
	for name, field := range g.Schema {
		if field.Type == "enum" && len(field.Values) > 0 {
			enums[name] = field.Values
		}
	}
	return enums
}

// ResolvedSchema returns the full schema for document generation.
// If no schema is configured, returns nil (caller should use default).
// If schema contains only enum-type fields, returns nil (backward compat: caller merges with default).
// Otherwise returns the schema as-is (full custom schema).
func (g *GenerateConfig) ResolvedSchema() map[string]FieldSchema {
	if len(g.Schema) == 0 {
		return nil
	}
	for _, field := range g.Schema {
		if field.Type != "enum" {
			return g.Schema
		}
	}
	return nil
}

// BenchConfig holds benchmark settings
type BenchConfig struct {
	Collection string            `yaml:"collection"`
	Concurrency int               `yaml:"concurrency"`
	Duration    string            `yaml:"duration"`
	OpCount     int               `yaml:"operation_count,omitempty"`
	RateLimit   int               `yaml:"rate_limit"`
	Warmup      string            `yaml:"warmup"`
	SampleSize  int               `yaml:"sample_size"`
	OpTimeout   string            `yaml:"op_timeout,omitempty"`
	Operations  []OperationConfig `yaml:"operations"`
}

// OperationConfig defines a benchmark operation
type OperationConfig struct {
	Type   string                 `yaml:"type"`
	Weight int                    `yaml:"weight"`
	Params map[string]interface{} `yaml:"params"`
}

// Load reads and validates a configuration file
func Load(path string) (*Config, error) {
	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Unmarshal YAML
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Apply defaults
	applyDefaults(&cfg)

	// Validate
	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// applyDefaults sets default values for optional fields
func applyDefaults(cfg *Config) {
	// Generate defaults
	if cfg.Generate.Count > 0 {
		if cfg.Generate.BatchSize == 0 {
			cfg.Generate.BatchSize = 500
		}
		if cfg.Generate.Concurrency == 0 {
			cfg.Generate.Concurrency = 10
		}
	}

	// Bench defaults
	if len(cfg.Bench.Operations) > 0 {
		if cfg.Bench.Concurrency == 0 {
			cfg.Bench.Concurrency = 10
		}
		if cfg.Bench.SampleSize == 0 {
			cfg.Bench.SampleSize = 10000
		}
	}
}

// validate ensures required fields are present and valid
func validate(cfg *Config) error {
	// Connection is always required
	if cfg.Connection.URI == "" {
		return fmt.Errorf("connection.uri is required")
	}
	if cfg.Connection.Database == "" {
		return fmt.Errorf("connection.database is required")
	}

	// Validate generate config if present
	if cfg.Generate.Count > 0 || cfg.Generate.Collection != "" {
		if err := validateGenerate(&cfg.Generate); err != nil {
			return err
		}
	}

	// Validate bench config if present
	if len(cfg.Bench.Operations) > 0 || cfg.Bench.Duration != "" || cfg.Bench.OpCount > 0 || cfg.Bench.Collection != "" {
		if err := validateBench(&cfg.Bench); err != nil {
			return err
		}
	}

	return nil
}

// validateGenerate validates the generate configuration
func validateGenerate(gen *GenerateConfig) error {
	if gen.Count <= 0 {
		return fmt.Errorf("generate.count must be greater than 0")
	}
	return nil
}

// validateBench validates the benchmark configuration
func validateBench(bench *BenchConfig) error {
	// Either duration or operation_count is required
	if bench.Duration == "" && bench.OpCount == 0 {
		return fmt.Errorf("bench.duration or bench.operation_count is required")
	}

	// Operations must be non-empty
	if len(bench.Operations) == 0 {
		return fmt.Errorf("bench.operations cannot be empty")
	}

	// Validate each operation
	for i, op := range bench.Operations {
		if op.Type == "" {
			return fmt.Errorf("operation[%d].type is required", i)
		}
		if op.Weight <= 0 {
			return fmt.Errorf("operation[%d].weight must be greater than 0", i)
		}
	}

	return nil
}
