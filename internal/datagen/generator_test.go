package datagen

import (
	"testing"

	"github.com/test-mars/mars-bench/internal/config"
)

func TestDocumentGenerator(t *testing.T) {
	schema := map[string]config.FieldSchema{
		"order_id": {Type: "string", Generator: "numeric_id", Length: 20},
		"amount":   {Type: "float", Min: 0.0, Max: 100.0},
		"currency": {Type: "enum", Values: []string{"USD", "EUR"}},
		"active":   {Type: "bool"},
	}

	gen, err := NewDocumentGenerator(schema)
	if err != nil {
		t.Fatalf("NewDocumentGenerator: %v", err)
	}
	doc := gen.Generate()

	if len(doc) != 4 {
		t.Errorf("doc field count = %d, want 4", len(doc))
	}

	found := map[string]bool{}
	for _, elem := range doc {
		found[elem.Key] = true
	}
	for _, key := range []string{"order_id", "amount", "currency", "active"} {
		if !found[key] {
			t.Errorf("missing field %q in document", key)
		}
	}
}

func TestDocumentGeneratorBatch(t *testing.T) {
	schema := map[string]config.FieldSchema{
		"id": {Type: "string", Generator: "uuid"},
	}
	gen, err := NewDocumentGenerator(schema)
	if err != nil {
		t.Fatalf("NewDocumentGenerator: %v", err)
	}
	docs := gen.GenerateBatch(10)
	if len(docs) != 10 {
		t.Errorf("batch len = %d, want 10", len(docs))
	}
}

func TestDocumentGeneratorRefField(t *testing.T) {
	schema := map[string]config.FieldSchema{
		"amount":    {Type: "int", Min: 100, Max: 100},
		"amount_cp": {Ref: "amount"},
	}
	gen, err := NewDocumentGenerator(schema)
	if err != nil {
		t.Fatalf("NewDocumentGenerator: %v", err)
	}
	doc := gen.Generate()

	vals := map[string]interface{}{}
	for _, e := range doc {
		vals[e.Key] = e.Value
	}

	if vals["amount"] != vals["amount_cp"] {
		t.Errorf("ref field mismatch: amount=%v, amount_cp=%v", vals["amount"], vals["amount_cp"])
	}
}

func TestDocumentGeneratorRefWithOffset(t *testing.T) {
	schema := map[string]config.FieldSchema{
		"base":    {Type: "int", Min: 1000, Max: 1000},
		"derived": {Ref: "base", OffsetMin: 10, OffsetMax: 10},
	}
	gen, err := NewDocumentGenerator(schema)
	if err != nil {
		t.Fatalf("NewDocumentGenerator: %v", err)
	}
	doc := gen.Generate()

	vals := map[string]interface{}{}
	for _, e := range doc {
		vals[e.Key] = e.Value
	}

	base, _ := toInt64(vals["base"])
	derived, _ := toInt64(vals["derived"])
	if derived != base+10 {
		t.Errorf("expected derived=%d, got %d", base+10, derived)
	}
}

func TestDocumentGeneratorCircularRef(t *testing.T) {
	schema := map[string]config.FieldSchema{
		"a": {Ref: "b"},
		"b": {Ref: "a"},
	}
	_, err := NewDocumentGenerator(schema)
	if err == nil {
		t.Fatal("expected circular reference error, got nil")
	}
}

func TestDocumentGeneratorConstantValue(t *testing.T) {
	schema := map[string]config.FieldSchema{
		"version": {Value: "v1.0"},
		"count":   {Value: 42},
	}
	gen, err := NewDocumentGenerator(schema)
	if err != nil {
		t.Fatalf("NewDocumentGenerator: %v", err)
	}
	doc := gen.Generate()

	vals := map[string]interface{}{}
	for _, e := range doc {
		vals[e.Key] = e.Value
	}

	if vals["version"] != "v1.0" {
		t.Errorf("expected version=v1.0, got %v", vals["version"])
	}
	if vals["count"] != 42 {
		t.Errorf("expected count=42, got %v", vals["count"])
	}
}

func TestDocumentGeneratorChainedRefs(t *testing.T) {
	schema := map[string]config.FieldSchema{
		"origin": {Type: "int", Min: 500, Max: 500},
		"copy1":  {Ref: "origin"},
		"copy2":  {Ref: "copy1"},
	}
	gen, err := NewDocumentGenerator(schema)
	if err != nil {
		t.Fatalf("NewDocumentGenerator: %v", err)
	}
	doc := gen.Generate()

	vals := map[string]interface{}{}
	for _, e := range doc {
		vals[e.Key] = e.Value
	}

	if vals["origin"] != vals["copy1"] || vals["copy1"] != vals["copy2"] {
		t.Errorf("chained refs mismatch: origin=%v, copy1=%v, copy2=%v",
			vals["origin"], vals["copy1"], vals["copy2"])
	}
}

func TestDefaultOrderSchema(t *testing.T) {
	schema := DefaultOrderSchema()
	gen, err := NewDocumentGenerator(schema)
	if err != nil {
		t.Fatalf("NewDocumentGenerator with DefaultOrderSchema: %v", err)
	}

	doc := gen.Generate()
	if len(doc) != len(schema) {
		t.Errorf("doc field count = %d, want %d", len(doc), len(schema))
	}

	vals := map[string]interface{}{}
	for _, e := range doc {
		vals[e.Key] = e.Value
	}

	if vals["amount_cp"] != vals["amount"] {
		t.Errorf("amount_cp=%v should equal amount=%v", vals["amount_cp"], vals["amount"])
	}
	if vals["currency_cp"] != vals["currency"] {
		t.Errorf("currency_cp=%v should equal currency=%v", vals["currency_cp"], vals["currency"])
	}
	if vals["final_amount"] != vals["amount"] {
		t.Errorf("final_amount=%v should equal amount=%v", vals["final_amount"], vals["amount"])
	}

	placedTime, _ := toInt64(vals["placed_time"])
	channelPayTime, _ := toInt64(vals["channel_pay_time"])
	if channelPayTime < placedTime+1 || channelPayTime > placedTime+30 {
		t.Errorf("channel_pay_time=%d out of expected range [%d, %d]",
			channelPayTime, placedTime+1, placedTime+30)
	}

	callbackTime, _ := toInt64(vals["callback_time"])
	if callbackTime < channelPayTime+1 || callbackTime > channelPayTime+15 {
		t.Errorf("callback_time=%d out of expected range [%d, %d]",
			callbackTime, channelPayTime+1, channelPayTime+15)
	}
}

func TestDefaultOrderSchemaBatch(t *testing.T) {
	schema := DefaultOrderSchema()
	gen, err := NewDocumentGenerator(schema)
	if err != nil {
		t.Fatalf("NewDocumentGenerator: %v", err)
	}
	docs := gen.GenerateBatch(5)
	if len(docs) != 5 {
		t.Errorf("batch len = %d, want 5", len(docs))
	}
}
