package datagen

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/test-mars/mars-bench/internal/config"
)

// FieldGenerator defines the interface for generating field values
type FieldGenerator interface {
	Generate() interface{}
}

// NewFieldGenerator creates a field generator based on the schema type
func NewFieldGenerator(schema config.FieldSchema) FieldGenerator {
	if schema.Value != nil {
		return &constantGenerator{value: schema.Value}
	}

	switch schema.Type {
	case "string":
		return newStringGenerator(schema)
	case "float":
		return &floatGenerator{
			min:       schema.MinFloat(),
			max:       schema.MaxFloat(),
			precision: schema.Precision,
		}
	case "int":
		return &intGenerator{
			min: schema.MinInt(),
			max: schema.MaxInt(),
		}
	case "enum":
		return &enumGenerator{
			values: schema.Values,
		}
	case "timestamp":
		return newTimestampGenerator(schema)
	case "bool":
		return &boolGenerator{}
	case "null":
		return &nullGenerator{}
	case "object":
		return newObjectGenerator(schema)
	case "array":
		return newArrayGenerator(schema)
	default:
		return &randomStringGenerator{length: 10}
	}
}

// newStringGenerator creates the appropriate string generator based on the Generator field
func newStringGenerator(schema config.FieldSchema) FieldGenerator {
	switch schema.Generator {
	case "numeric_id":
		return &numericIDGenerator{length: schema.Length}
	case "uuid":
		return &uuidGenerator{}
	case "pattern":
		return &patternGenerator{pattern: schema.Pattern}
	case "random":
		return &randomStringGenerator{length: schema.Length}
	case "ipv4":
		return &ipv4Generator{}
	case "country_abbr":
		return &countryAbbrGenerator{}
	case "username":
		return &usernameGenerator{}
	case "email":
		return &emailGenerator{}
	case "phone":
		return &phoneGenerator{}
	case "regex":
		return &regexPatternGenerator{pattern: schema.Pattern}
	default:
		return &randomStringGenerator{length: schema.Length}
	}
}

// numericIDGenerator generates numeric ID strings
type numericIDGenerator struct {
	length int
}

func (g *numericIDGenerator) Generate() interface{} {
	return gofakeit.DigitN(uint(g.length))
}

// uuidGenerator generates UUID strings
type uuidGenerator struct{}

func (g *uuidGenerator) Generate() interface{} {
	return gofakeit.UUID()
}

// randomStringGenerator generates random letter strings
type randomStringGenerator struct {
	length int
}

func (g *randomStringGenerator) Generate() interface{} {
	return gofakeit.LetterN(uint(g.length))
}

// constantGenerator returns a static value
type constantGenerator struct {
	value interface{}
}

func (g *constantGenerator) Generate() interface{} { return g.value }

// ipv4Generator generates IPv4 addresses
type ipv4Generator struct{}

func (g *ipv4Generator) Generate() interface{} { return gofakeit.IPv4Address() }

// countryAbbrGenerator generates 2-letter country codes
type countryAbbrGenerator struct{}

func (g *countryAbbrGenerator) Generate() interface{} { return gofakeit.CountryAbr() }

// usernameGenerator generates usernames
type usernameGenerator struct{}

func (g *usernameGenerator) Generate() interface{} { return gofakeit.Username() }

// emailGenerator generates email addresses
type emailGenerator struct{}

func (g *emailGenerator) Generate() interface{} { return gofakeit.Email() }

// phoneGenerator generates phone numbers
type phoneGenerator struct{}

func (g *phoneGenerator) Generate() interface{} { return gofakeit.Phone() }

// regexPatternGenerator generates strings matching a regex pattern
type regexPatternGenerator struct {
	pattern string
}

func (g *regexPatternGenerator) Generate() interface{} { return gofakeit.Regex(g.pattern) }

// patternGenerator generates strings based on a pattern with placeholder replacements
type patternGenerator struct {
	pattern string
}

var (
	enumRegex   = regexp.MustCompile(`\{enum:([^}]+)\}`)
	digitRegex  = regexp.MustCompile(`\{digit:(\d+)\}`)
	letterRegex = regexp.MustCompile(`\{letter:(\d+)\}`)
	intRegex    = regexp.MustCompile(`\{int:(-?\d+):(-?\d+)\}`)
)

func (g *patternGenerator) Generate() interface{} {
	result := g.pattern

	result = enumRegex.ReplaceAllStringFunc(result, func(match string) string {
		content := strings.TrimPrefix(match, "{enum:")
		content = strings.TrimSuffix(content, "}")
		values := strings.Split(content, ",")
		for i := range values {
			values[i] = strings.TrimSpace(values[i])
		}
		if len(values) > 0 {
			return gofakeit.RandomString(values)
		}
		return match
	})

	result = digitRegex.ReplaceAllStringFunc(result, func(match string) string {
		content := strings.TrimPrefix(match, "{digit:")
		content = strings.TrimSuffix(content, "}")
		n, _ := strconv.Atoi(content)
		if n <= 0 {
			n = 1
		}
		return gofakeit.DigitN(uint(n))
	})

	result = letterRegex.ReplaceAllStringFunc(result, func(match string) string {
		content := strings.TrimPrefix(match, "{letter:")
		content = strings.TrimSuffix(content, "}")
		n, _ := strconv.Atoi(content)
		if n <= 0 {
			n = 1
		}
		return gofakeit.LetterN(uint(n))
	})

	result = intRegex.ReplaceAllStringFunc(result, func(match string) string {
		content := strings.TrimPrefix(match, "{int:")
		content = strings.TrimSuffix(content, "}")
		parts := strings.SplitN(content, ":", 2)
		if len(parts) != 2 {
			return match
		}
		lo, _ := strconv.Atoi(parts[0])
		hi, _ := strconv.Atoi(parts[1])
		return fmt.Sprintf("%d", gofakeit.Number(lo, hi))
	})

	return result
}

// floatGenerator generates float64 values within a range
type floatGenerator struct {
	min       float64
	max       float64
	precision int
}

func (g *floatGenerator) Generate() interface{} {
	v := gofakeit.Float64Range(g.min, g.max)
	if g.precision > 0 {
		factor := math.Pow(10, float64(g.precision))
		v = math.Round(v*factor) / factor
	}
	return v
}

// intGenerator generates integer values within a range
type intGenerator struct {
	min int
	max int
}

func (g *intGenerator) Generate() interface{} {
	return gofakeit.Number(g.min, g.max)
}

// enumGenerator generates values from a predefined set
type enumGenerator struct {
	values []string
}

func (g *enumGenerator) Generate() interface{} {
	return gofakeit.RandomString(g.values)
}

// boolGenerator generates boolean values
type boolGenerator struct{}

func (g *boolGenerator) Generate() interface{} {
	return gofakeit.Bool()
}

// nullGenerator generates nil values
type nullGenerator struct{}

func (g *nullGenerator) Generate() interface{} {
	return nil
}

// timestampGenerator generates time.Time values within a date range
type timestampGenerator struct {
	min time.Time
	max time.Time
}

func (g *timestampGenerator) Generate() interface{} {
	return gofakeit.DateRange(g.min, g.max)
}

// unixTimestampGenerator generates Unix epoch seconds (int64)
type unixTimestampGenerator struct {
	min time.Time
	max time.Time
}

func (g *unixTimestampGenerator) Generate() interface{} {
	return gofakeit.DateRange(g.min, g.max).Unix()
}

func parseTimeOrDefault(s string, fallback time.Time) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return fallback
	}
	return t
}

// NewTimestampGenerator creates a timestamp generator from RFC3339 strings (kept for backward compat)
func NewTimestampGenerator(minStr, maxStr string) FieldGenerator {
	return &timestampGenerator{
		min: parseTimeOrDefault(minStr, time.Now().AddDate(-1, 0, 0)),
		max: parseTimeOrDefault(maxStr, time.Now()),
	}
}

func newTimestampGenerator(schema config.FieldSchema) FieldGenerator {
	minTime := parseTimeOrDefault(schema.MinString(), time.Now().AddDate(-1, 0, 0))
	maxTime := parseTimeOrDefault(schema.MaxString(), time.Now())
	if schema.Format == "unix" {
		return &unixTimestampGenerator{min: minTime, max: maxTime}
	}
	return &timestampGenerator{min: minTime, max: maxTime}
}

// objectGenerator generates nested objects with multiple fields
type objectGenerator struct {
	fieldGenerators map[string]FieldGenerator
}

func newObjectGenerator(schema config.FieldSchema) FieldGenerator {
	generators := make(map[string]FieldGenerator)
	for fieldName, fieldSchema := range schema.Fields {
		generators[fieldName] = NewFieldGenerator(fieldSchema)
	}
	return &objectGenerator{
		fieldGenerators: generators,
	}
}

func (g *objectGenerator) Generate() interface{} {
	doc := make(bson.D, 0, len(g.fieldGenerators))
	for fieldName, generator := range g.fieldGenerators {
		doc = append(doc, bson.E{Key: fieldName, Value: generator.Generate()})
	}
	sort.Slice(doc, func(i, j int) bool { return doc[i].Key < doc[j].Key })
	return doc
}

// arrayGenerator generates arrays of elements
type arrayGenerator struct {
	elementGenerator FieldGenerator
	minItems         int
	maxItems         int
}

func newArrayGenerator(schema config.FieldSchema) FieldGenerator {
	var elementGen FieldGenerator
	if schema.Element != nil {
		elementGen = NewFieldGenerator(*schema.Element)
	} else {
		// Default element generator
		elementGen = &nullGenerator{}
	}

	return &arrayGenerator{
		elementGenerator: elementGen,
		minItems:         schema.MinItems,
		maxItems:         schema.MaxItems,
	}
}

func (g *arrayGenerator) Generate() interface{} {
	// Generate array length
	length := g.minItems
	if g.maxItems > g.minItems {
		length = gofakeit.Number(g.minItems, g.maxItems)
	}

	// Generate elements
	result := make([]interface{}, length)
	for i := 0; i < length; i++ {
		result[i] = g.elementGenerator.Generate()
	}
	return result
}
