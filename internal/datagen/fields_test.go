package datagen

import (
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/test-mars/mars-bench/internal/config"
)

// TestStringNumericIDGenerator tests numeric ID string generation
func TestStringNumericIDGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type:      "string",
		Generator: "numeric_id",
		Length:    10,
	}
	gen := NewFieldGenerator(schema)
	value := gen.Generate()

	str, ok := value.(string)
	if !ok {
		t.Fatalf("expected string, got %T", value)
	}

	if len(str) != 10 {
		t.Errorf("expected length 10, got %d", len(str))
	}

	// Verify all characters are digits
	for _, c := range str {
		if c < '0' || c > '9' {
			t.Errorf("expected all digits, found non-digit character: %c", c)
		}
	}
}

// TestStringUUIDGenerator tests UUID string generation
func TestStringUUIDGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type:      "string",
		Generator: "uuid",
	}
	gen := NewFieldGenerator(schema)
	value := gen.Generate()

	str, ok := value.(string)
	if !ok {
		t.Fatalf("expected string, got %T", value)
	}

	// UUID format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx (36 chars)
	if len(str) != 36 {
		t.Errorf("expected UUID length 36, got %d", len(str))
	}

	// Check for hyphens at correct positions
	if str[8] != '-' || str[13] != '-' || str[18] != '-' || str[23] != '-' {
		t.Errorf("UUID format incorrect: %s", str)
	}
}

// TestFloatGenerator tests float generation within range
func TestFloatGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type: "float",
		Min:  10.5,
		Max:  20.5,
	}
	gen := NewFieldGenerator(schema)

	for i := 0; i < 100; i++ {
		value := gen.Generate()
		f, ok := value.(float64)
		if !ok {
			t.Fatalf("expected float64, got %T", value)
		}

		if f < 10.5 || f > 20.5 {
			t.Errorf("value %f out of range [10.5, 20.5]", f)
		}
	}
}

// TestEnumGenerator tests enum generation with all values appearing
func TestEnumGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type:   "enum",
		Values: []string{"alpha", "beta", "gamma"},
	}
	gen := NewFieldGenerator(schema)

	counts := make(map[string]int)
	for i := 0; i < 100; i++ {
		value := gen.Generate()
		str, ok := value.(string)
		if !ok {
			t.Fatalf("expected string, got %T", value)
		}

		// Verify value is one of the enum values
		found := false
		for _, v := range schema.Values {
			if str == v {
				found = true
				counts[str]++
				break
			}
		}
		if !found {
			t.Errorf("unexpected enum value: %s", str)
		}
	}

	// Verify all enum values appeared at least once
	for _, v := range schema.Values {
		if counts[v] == 0 {
			t.Errorf("enum value %s never appeared", v)
		}
	}
}

// TestTimestampGenerator tests timestamp generation within range
func TestTimestampGenerator(t *testing.T) {
	minTime := "2024-01-01T00:00:00Z"
	maxTime := "2024-12-31T23:59:59Z"

	schema := config.FieldSchema{
		Type: "timestamp",
		Min:  minTime,
		Max:  maxTime,
	}
	gen := NewFieldGenerator(schema)

	minT, _ := time.Parse(time.RFC3339, minTime)
	maxT, _ := time.Parse(time.RFC3339, maxTime)

	for i := 0; i < 10; i++ {
		value := gen.Generate()
		ts, ok := value.(time.Time)
		if !ok {
			t.Fatalf("expected time.Time, got %T", value)
		}

		if ts.Before(minT) || ts.After(maxT) {
			t.Errorf("timestamp %v out of range [%v, %v]", ts, minT, maxT)
		}
	}
}

// TestBoolGenerator tests bool generation with both values appearing
func TestBoolGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type: "bool",
	}
	gen := NewFieldGenerator(schema)

	trueCount := 0
	falseCount := 0

	for i := 0; i < 100; i++ {
		value := gen.Generate()
		b, ok := value.(bool)
		if !ok {
			t.Fatalf("expected bool, got %T", value)
		}

		if b {
			trueCount++
		} else {
			falseCount++
		}
	}

	// Verify both true and false appeared
	if trueCount == 0 {
		t.Error("true never appeared")
	}
	if falseCount == 0 {
		t.Error("false never appeared")
	}
}

// TestNullGenerator tests null value generation
func TestNullGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type: "null",
	}
	gen := NewFieldGenerator(schema)
	value := gen.Generate()

	if value != nil {
		t.Errorf("expected nil, got %v", value)
	}
}

// TestObjectGenerator tests object generation with nested fields
func TestObjectGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type: "object",
		Fields: map[string]config.FieldSchema{
			"name": {
				Type:      "string",
				Generator: "random",
				Length:    5,
			},
			"age": {
				Type: "int",
				Min:  18,
				Max:  65,
			},
			"active": {
				Type: "bool",
			},
		},
	}
	gen := NewFieldGenerator(schema)
	value := gen.Generate()

	doc, ok := value.(bson.D)
	if !ok {
		t.Fatalf("expected bson.D, got %T", value)
	}

	lookup := make(map[string]interface{}, len(doc))
	for _, e := range doc {
		lookup[e.Key] = e.Value
	}

	expectedKeys := []string{"name", "age", "active"}
	for _, key := range expectedKeys {
		if _, exists := lookup[key]; !exists {
			t.Errorf("expected key %s not found in object", key)
		}
	}

	if _, ok := lookup["name"].(string); !ok {
		t.Errorf("expected name to be string, got %T", lookup["name"])
	}
	if _, ok := lookup["age"].(int); !ok {
		t.Errorf("expected age to be int, got %T", lookup["age"])
	}
	if _, ok := lookup["active"].(bool); !ok {
		t.Errorf("expected active to be bool, got %T", lookup["active"])
	}
}

// TestPatternGenerator tests pattern-based string generation with enums
func TestPatternGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type:      "string",
		Generator: "pattern",
		Pattern:   "com.alpha.{enum:mpsen,game1,game2}.android",
	}
	gen := NewFieldGenerator(schema)

	validValues := map[string]bool{
		"com.alpha.mpsen.android": true,
		"com.alpha.game1.android": true,
		"com.alpha.game2.android": true,
	}

	counts := make(map[string]int)
	for i := 0; i < 100; i++ {
		value := gen.Generate()
		str, ok := value.(string)
		if !ok {
			t.Fatalf("expected string, got %T", value)
		}

		if !validValues[str] {
			t.Errorf("unexpected pattern result: %s", str)
		}
		counts[str]++
	}

	// Verify all variations appeared at least once
	for key := range validValues {
		if counts[key] == 0 {
			t.Errorf("pattern variation %s never appeared", key)
		}
	}
}

// TestIntGenerator tests integer generation within range
func TestIntGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type: "int",
		Min:  10,
		Max:  20,
	}
	gen := NewFieldGenerator(schema)

	for i := 0; i < 100; i++ {
		value := gen.Generate()
		n, ok := value.(int)
		if !ok {
			t.Fatalf("expected int, got %T", value)
		}

		if n < 10 || n > 20 {
			t.Errorf("value %d out of range [10, 20]", n)
		}
	}
}

// TestArrayGenerator tests array generation with variable length
func TestArrayGenerator(t *testing.T) {
	elementSchema := config.FieldSchema{
		Type: "int",
		Min:  1,
		Max:  100,
	}

	schema := config.FieldSchema{
		Type:     "array",
		MinItems: 2,
		MaxItems: 5,
		Element:  &elementSchema,
	}
	gen := NewFieldGenerator(schema)

	for i := 0; i < 20; i++ {
		value := gen.Generate()
		arr, ok := value.([]interface{})
		if !ok {
			t.Fatalf("expected []interface{}, got %T", value)
		}

		if len(arr) < 2 || len(arr) > 5 {
			t.Errorf("array length %d out of range [2, 5]", len(arr))
		}

		// Verify all elements are integers
		for j, elem := range arr {
			if _, ok := elem.(int); !ok {
				t.Errorf("element %d is not int, got %T", j, elem)
			}
		}
	}
}

// TestStringRandomGenerator tests default/random string generation
func TestStringRandomGenerator(t *testing.T) {
	schema := config.FieldSchema{
		Type:      "string",
		Generator: "random",
		Length:    8,
	}
	gen := NewFieldGenerator(schema)
	value := gen.Generate()

	str, ok := value.(string)
	if !ok {
		t.Fatalf("expected string, got %T", value)
	}

	if len(str) != 8 {
		t.Errorf("expected length 8, got %d", len(str))
	}

	// Verify all characters are letters
	for _, c := range str {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			t.Errorf("expected all letters, found non-letter character: %c", c)
		}
	}
}

// TestMultiplePatternEnums tests pattern with multiple enum replacements
func TestMultiplePatternEnums(t *testing.T) {
	schema := config.FieldSchema{
		Type:      "string",
		Generator: "pattern",
		Pattern:   "{enum:v1,v2}.{enum:prod,dev}.example.com",
	}
	gen := NewFieldGenerator(schema)

	results := make(map[string]bool)
	for i := 0; i < 200; i++ {
		value := gen.Generate()
		str, ok := value.(string)
		if !ok {
			t.Fatalf("expected string, got %T", value)
		}

		// Verify format
		parts := strings.Split(str, ".")
		if len(parts) != 4 {
			t.Errorf("unexpected pattern format: %s", str)
			continue
		}

		if parts[2] != "example" || parts[3] != "com" {
			t.Errorf("unexpected pattern format: %s", str)
			continue
		}

		if parts[0] != "v1" && parts[0] != "v2" {
			t.Errorf("unexpected first enum value: %s", parts[0])
		}

		if parts[1] != "prod" && parts[1] != "dev" {
			t.Errorf("unexpected second enum value: %s", parts[1])
		}

		results[str] = true
	}

	// Should have 4 possible combinations: v1.prod, v1.dev, v2.prod, v2.dev
	expectedCombinations := []string{
		"v1.prod.example.com",
		"v1.dev.example.com",
		"v2.prod.example.com",
		"v2.dev.example.com",
	}

	for _, expected := range expectedCombinations {
		if !results[expected] {
			t.Errorf("expected combination %s never appeared", expected)
		}
	}
}
