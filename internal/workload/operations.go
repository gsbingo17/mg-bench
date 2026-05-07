package workload

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/test-mars/mars-bench/internal/datagen"
)

type Operation interface {
	Name() string
	Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error
}

type ParamSource struct {
	Source string
	Values []string
	Min    string
	Max    string
}

func (p ParamSource) Resolve(sampler *Sampler, field string) interface{} {
	switch p.Source {
	case "sample":
		return sampler.Pick(field)
	case "values":
		if len(p.Values) > 0 {
			return p.Values[rand.Intn(len(p.Values))]
		}
		return nil
	default:
		return sampler.Pick(field)
	}
}

// --- PointRead ---

type PointRead struct {
	KeyField        string
	ProjectedFields []string
}

func (o *PointRead) Name() string { return "point_read" }

func (o *PointRead) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	key := sampler.Pick(o.KeyField)
	filter := bson.D{{Key: o.KeyField, Value: key}}

	opts := options.FindOne()
	var proj bson.D
	if len(o.ProjectedFields) > 0 {
		proj = bson.D{}
		for _, f := range o.ProjectedFields {
			proj = append(proj, bson.E{Key: f, Value: 1})
		}
		opts.SetProjection(proj)
	}

	if log {
		args := []interface{}{"filter", filter}
		if proj != nil {
			args = append(args, "projection", proj)
		}
		logQuery("point_read", args...)
	}

	var result bson.M
	err := coll.FindOne(ctx, filter, opts).Decode(&result)
	if err == mongo.ErrNoDocuments {
		return nil
	}
	return err
}

// --- SingleWrite ---

type SingleWrite struct {
	Mode string
}

func (o *SingleWrite) Name() string { return "single_write" }

func (o *SingleWrite) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	doc := docGen.Generate()
	if o.Mode == "upsert" {
		filter := bson.D{{Key: doc[0].Key, Value: doc[0].Value}}
		update := bson.D{{Key: "$set", Value: doc}}
		if log {
			logQuery("single_write", "mode", "upsert", "filter", filter)
		}
		opts := options.UpdateOne().SetUpsert(true)
		_, err := coll.UpdateOne(ctx, filter, update, opts)
		return err
	}
	if log {
		logQuery("single_write", "mode", "insert", "doc_key", doc[0].Value)
	}
	_, err := coll.InsertOne(ctx, doc)
	return err
}

// --- BatchRead ---

type BatchRead struct {
	KeyField  string
	BatchSize int
}

func (o *BatchRead) Name() string { return "batch_read" }

func (o *BatchRead) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	keys := sampler.PickN(o.KeyField, o.BatchSize)
	filter := bson.D{{Key: o.KeyField, Value: bson.D{{Key: "$in", Value: keys}}}}
	if log {
		logQuery("batch_read", "filter", filter)
	}
	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	var results []bson.M
	return cursor.All(ctx, &results)
}

// --- BatchWrite ---

type BatchWrite struct{}

func (o *BatchWrite) Name() string { return "batch_write" }

func (o *BatchWrite) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	docs := docGen.GenerateBatch(25)
	if log {
		logQuery("batch_write", "count", 25)
	}
	_, err := coll.InsertMany(ctx, docs)
	return err
}

// --- BatchDelete ---

type BatchDelete struct {
	KeyField  string
	BatchSize int
}

func (o *BatchDelete) Name() string { return "batch_delete" }

func (o *BatchDelete) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	keys := sampler.PickN(o.KeyField, o.BatchSize)
	filter := bson.D{{Key: o.KeyField, Value: bson.D{{Key: "$in", Value: keys}}}}
	if log {
		logQuery("batch_delete", "filter", filter)
	}
	_, err := coll.DeleteMany(ctx, filter)
	return err
}

// --- Query ---

type Query struct {
	Filter map[string]ParamSource
	Sort   bson.D
	Limit  int64
}

func (o *Query) Name() string { return "query" }

func (o *Query) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	filter := bson.D{}
	for field, src := range o.Filter {
		val := src.Resolve(sampler, field)
		if val != nil {
			filter = append(filter, bson.E{Key: field, Value: val})
		}
	}

	opts := options.Find()
	if len(o.Sort) > 0 {
		opts.SetSort(o.Sort)
	}
	if o.Limit > 0 {
		opts.SetLimit(o.Limit)
	}

	if log {
		args := []interface{}{"filter", filter}
		if len(o.Sort) > 0 {
			args = append(args, "sort", o.Sort)
		}
		if o.Limit > 0 {
			args = append(args, "limit", o.Limit)
		}
		logQuery("query", args...)
	}

	cursor, err := coll.Find(ctx, filter, opts)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	var results []bson.M
	return cursor.All(ctx, &results)
}

// --- QueryCount ---

type QueryCount struct {
	Filter map[string]ParamSource
}

func (o *QueryCount) Name() string { return "query_count" }

func (o *QueryCount) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	filter := bson.D{}
	for field, src := range o.Filter {
		val := src.Resolve(sampler, field)
		if val != nil {
			filter = append(filter, bson.E{Key: field, Value: val})
		}
	}
	if log {
		logQuery("query_count", "filter", filter)
	}
	_, err := coll.CountDocuments(ctx, filter)
	return err
}

// --- Scan ---

type Scan struct {
	Limit int64
}

func (o *Scan) Name() string { return "scan" }

func (o *Scan) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	opts := options.Find()
	if o.Limit > 0 {
		opts.SetLimit(o.Limit)
	}
	if log {
		logQuery("scan", "filter", bson.D{}, "limit", o.Limit)
	}
	cursor, err := coll.Find(ctx, bson.D{}, opts)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	var results []bson.M
	return cursor.All(ctx, &results)
}

// --- ScanCount ---

type ScanCount struct{}

func (o *ScanCount) Name() string { return "scan_count" }

func (o *ScanCount) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	if log {
		logQuery("scan_count", "filter", bson.D{})
	}
	_, err := coll.CountDocuments(ctx, bson.D{})
	return err
}

// --- MultiQuery ---

type MultiQuery struct {
	HashKey      string
	HashKeyCount int
	Concurrency  int
	Limit        int64
}

func (o *MultiQuery) Name() string { return "multi_query" }

func (o *MultiQuery) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	keys := sampler.PickN(o.HashKey, o.HashKeyCount)
	if log {
		logQuery("multi_query", "hash_key", o.HashKey, "keys", keys, "limit", o.Limit)
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, o.Concurrency)
	var firstErr error
	var errOnce sync.Once

	for _, key := range keys {
		wg.Add(1)
		sem <- struct{}{}
		go func(k interface{}) {
			defer wg.Done()
			defer func() { <-sem }()

			filter := bson.D{{Key: o.HashKey, Value: k}}
			opts := options.Find()
			if o.Limit > 0 {
				opts.SetLimit(o.Limit)
			}
			cursor, err := coll.Find(ctx, filter, opts)
			if err != nil {
				errOnce.Do(func() { firstErr = err })
				return
			}
			defer cursor.Close(ctx)
			var results []bson.M
			if err := cursor.All(ctx, &results); err != nil {
				errOnce.Do(func() { firstErr = err })
			}
		}(key)
	}
	wg.Wait()
	return firstErr
}

// --- ParallelScan ---

type ParallelScan struct {
	Segments int
	Limit    int64
}

func (o *ParallelScan) Name() string { return "parallel_scan" }

func (o *ParallelScan) Execute(ctx context.Context, coll *mongo.Collection, sampler *Sampler, docGen datagen.Generator, log bool) error {
	if log {
		logQuery("parallel_scan", "segments", o.Segments, "limit", o.Limit)
	}
	var wg sync.WaitGroup
	var firstErr error
	var errOnce sync.Once

	for i := 0; i < o.Segments; i++ {
		wg.Add(1)
		go func(seg int) {
			defer wg.Done()
			opts := options.Find()
			if o.Limit > 0 {
				opts.SetLimit(o.Limit)
				opts.SetSkip(int64(seg) * o.Limit)
			}
			cursor, err := coll.Find(ctx, bson.D{}, opts)
			if err != nil {
				errOnce.Do(func() { firstErr = err })
				return
			}
			defer cursor.Close(ctx)
			var results []bson.M
			if err := cursor.All(ctx, &results); err != nil {
				errOnce.Do(func() { firstErr = err })
			}
		}(i)
	}
	wg.Wait()
	return firstErr
}

// --- helpers ---

func logQuery(op string, parts ...interface{}) {
	var s string
	for i := 0; i+1 < len(parts); i += 2 {
		label := parts[i].(string)
		val := formatVal(parts[i+1])
		s += fmt.Sprintf(" %s=%s", label, val)
	}
	fmt.Printf("  [%s]%s\n", op, s)
}

func formatVal(v interface{}) string {
	switch d := v.(type) {
	case bson.D:
		m := make(map[string]interface{}, len(d))
		for _, e := range d {
			m[e.Key] = e.Value
		}
		b, _ := json.Marshal(m)
		return string(b)
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}
