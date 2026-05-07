package config

// FieldSchema defines the structure for field generation configuration
type FieldSchema struct {
	Type      string                 `yaml:"type"`                // "string", "int", "float", "bool", "enum", "timestamp", "null", "object", "array"
	Generator string                 `yaml:"generator,omitempty"` // For string type: "numeric_id", "uuid", "pattern", "random", "ipv4", "country_abbr", "username", "email", "phone", "regex"
	Length    int                    `yaml:"length,omitempty"`    // Length for string generation
	Min       interface{}            `yaml:"min,omitempty"`       // Minimum value (int, float, or string for timestamp)
	Max       interface{}            `yaml:"max,omitempty"`       // Maximum value (int, float, or string for timestamp)
	Values    []string               `yaml:"values,omitempty"`    // For enum type
	Pattern   string                 `yaml:"pattern,omitempty"`   // For pattern or regex generator
	Fields    map[string]FieldSchema `yaml:"fields,omitempty"`    // For object type
	MinItems  int                    `yaml:"min_items,omitempty"` // For array type
	MaxItems  int                    `yaml:"max_items,omitempty"` // For array type
	Element   *FieldSchema           `yaml:"element,omitempty"`   // For array type
	Ref       string                 `yaml:"ref,omitempty"`       // Copy value from another field
	Value     interface{}            `yaml:"value,omitempty"`     // Static constant value
	Format    string                 `yaml:"format,omitempty"`    // "unix" for timestamps as epoch seconds
	Precision int                    `yaml:"precision,omitempty"` // Decimal places for float rounding
	OffsetMin int                    `yaml:"offset_min,omitempty"` // Min random offset added to ref value
	OffsetMax int                    `yaml:"offset_max,omitempty"` // Max random offset added to ref value
}

// MinInt converts Min to int
func (f *FieldSchema) MinInt() int {
	return int(f.MinFloat())
}

// MaxInt converts Max to int
func (f *FieldSchema) MaxInt() int {
	return int(f.MaxFloat())
}

// MinFloat converts Min to float64
func (f *FieldSchema) MinFloat() float64 {
	if f.Min == nil {
		return 0.0
	}
	switch v := f.Min.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case int32:
		return float64(v)
	default:
		return 0.0
	}
}

// MaxFloat converts Max to float64
func (f *FieldSchema) MaxFloat() float64 {
	if f.Max == nil {
		return 100.0
	}
	switch v := f.Max.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case int32:
		return float64(v)
	default:
		return 100.0
	}
}

// MinString converts Min to string
func (f *FieldSchema) MinString() string {
	if f.Min == nil {
		return ""
	}
	if s, ok := f.Min.(string); ok {
		return s
	}
	return ""
}

// MaxString converts Max to string
func (f *FieldSchema) MaxString() string {
	if f.Max == nil {
		return ""
	}
	if s, ok := f.Max.(string); ok {
		return s
	}
	return ""
}
