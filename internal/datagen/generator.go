package datagen

import (
	"fmt"
	"sort"

	"github.com/brianvoe/gofakeit/v7"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/test-mars/mars-bench/internal/config"
)

// Generator is the interface for document generation
type Generator interface {
	Generate() bson.D
	GenerateBatch(count int) []interface{}
}

// DocumentGenerator generates BSON documents based on a schema with ref resolution
type DocumentGenerator struct {
	schema       map[string]config.FieldSchema
	primaryOrder []string
	refOrder     []string
	generators   map[string]FieldGenerator
}

// NewDocumentGenerator creates a new document generator from a schema map.
// Returns an error if the schema contains circular field references.
func NewDocumentGenerator(schema map[string]config.FieldSchema) (*DocumentGenerator, error) {
	primary := make([]string, 0)
	refs := make(map[string]string)

	for name, fs := range schema {
		if fs.Ref != "" {
			refs[name] = fs.Ref
		} else {
			primary = append(primary, name)
		}
	}
	sort.Strings(primary)

	refOrder, err := topoSortRefs(refs)
	if err != nil {
		return nil, err
	}

	generators := make(map[string]FieldGenerator, len(primary))
	for _, name := range primary {
		fs := schema[name]
		if fs.Value != nil {
			generators[name] = &constantGenerator{value: fs.Value}
		} else {
			generators[name] = NewFieldGenerator(fs)
		}
	}

	return &DocumentGenerator{
		schema:       schema,
		primaryOrder: primary,
		refOrder:     refOrder,
		generators:   generators,
	}, nil
}

// Generate produces a single BSON document
func (g *DocumentGenerator) Generate() bson.D {
	values := make(map[string]interface{}, len(g.schema))

	for _, name := range g.primaryOrder {
		values[name] = g.generators[name].Generate()
	}

	for _, name := range g.refOrder {
		fs := g.schema[name]
		refVal := values[fs.Ref]
		if fs.OffsetMin != 0 || fs.OffsetMax != 0 {
			if base, ok := toInt64(refVal); ok {
				refVal = base + int64(gofakeit.Number(fs.OffsetMin, fs.OffsetMax))
			}
		}
		values[name] = refVal
	}

	allFields := make([]string, 0, len(g.schema))
	allFields = append(allFields, g.primaryOrder...)
	allFields = append(allFields, g.refOrder...)
	sort.Strings(allFields)

	doc := make(bson.D, 0, len(allFields))
	for _, name := range allFields {
		doc = append(doc, bson.E{Key: name, Value: values[name]})
	}
	return doc
}

// GenerateBatch produces multiple documents as a slice of interfaces
func (g *DocumentGenerator) GenerateBatch(count int) []interface{} {
	docs := make([]interface{}, count)
	for i := range docs {
		docs[i] = g.Generate()
	}
	return docs
}

func toInt64(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case int32:
		return int64(n), true
	case float64:
		return int64(n), true
	default:
		return 0, false
	}
}

func topoSortRefs(refs map[string]string) ([]string, error) {
	if len(refs) == 0 {
		return nil, nil
	}

	// Build adjacency: ref target -> fields that depend on it
	inDegree := make(map[string]int, len(refs))
	dependents := make(map[string][]string)
	for name, target := range refs {
		inDegree[name] = 1
		dependents[target] = append(dependents[target], name)
	}

	// Seeds: ref fields whose target is a primary field (not in refs map)
	var queue []string
	for name := range refs {
		target := refs[name]
		if _, isRef := refs[target]; !isRef {
			queue = append(queue, name)
			inDegree[name] = 0
		}
	}
	sort.Strings(queue)

	var order []string
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)

		for _, dep := range dependents[cur] {
			inDegree[dep]--
			if inDegree[dep] == 0 {
				queue = append(queue, dep)
				sort.Strings(queue)
			}
		}
	}

	if len(order) != len(refs) {
		return nil, fmt.Errorf("circular field reference detected among: %v", unresolvedFields(refs, order))
	}
	return order, nil
}

func unresolvedFields(refs map[string]string, resolved []string) []string {
	done := make(map[string]bool, len(resolved))
	for _, name := range resolved {
		done[name] = true
	}
	var unresolved []string
	for name := range refs {
		if !done[name] {
			unresolved = append(unresolved, name)
		}
	}
	sort.Strings(unresolved)
	return unresolved
}
