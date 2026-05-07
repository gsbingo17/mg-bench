package datagen

import "go.mongodb.org/mongo-driver/v2/bson"

type OrderGenerator struct {
	inner *DocumentGenerator
}

func NewOrderGenerator(enums map[string][]string) *OrderGenerator {
	schema := DefaultOrderSchema()

	for field, values := range enums {
		if fs, ok := schema[field]; ok && len(values) > 0 {
			fs.Values = values
			schema[field] = fs
		}
	}

	gen, err := NewDocumentGenerator(schema)
	if err != nil {
		panic("DefaultOrderSchema has invalid refs: " + err.Error())
	}
	return &OrderGenerator{inner: gen}
}

func (g *OrderGenerator) Generate() bson.D {
	return g.inner.Generate()
}

func (g *OrderGenerator) GenerateBatch(count int) []interface{} {
	return g.inner.GenerateBatch(count)
}
