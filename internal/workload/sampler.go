package workload

import (
	"context"
	"fmt"
	"math/rand"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Sampler struct {
	pools map[string][]interface{}
}

func NewSampler() *Sampler {
	return &Sampler{
		pools: make(map[string][]interface{}),
	}
}

func (s *Sampler) Load(ctx context.Context, coll *mongo.Collection, fields []string, sampleSize int) error {
	pipeline := mongo.Pipeline{
		{{Key: "$sample", Value: bson.D{{Key: "size", Value: sampleSize}}}},
	}

	projection := bson.D{}
	for _, f := range fields {
		projection = append(projection, bson.E{Key: f, Value: 1})
	}
	if len(projection) > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$project", Value: projection}})
	}

	cursor, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return fmt.Errorf("sampling collection: %w", err)
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var doc bson.M
		if err := cursor.Decode(&doc); err != nil {
			return fmt.Errorf("decoding sample: %w", err)
		}
		for _, field := range fields {
			if val, ok := doc[field]; ok {
				s.pools[field] = append(s.pools[field], val)
			}
		}
	}

	for _, field := range fields {
		if len(s.pools[field]) == 0 {
			return fmt.Errorf("no samples found for field %q", field)
		}
	}

	return cursor.Err()
}

func (s *Sampler) Pick(field string) interface{} {
	pool := s.pools[field]
	if len(pool) == 0 {
		return nil
	}
	return pool[rand.Intn(len(pool))]
}

func (s *Sampler) PickN(field string, n int) []interface{} {
	pool := s.pools[field]
	if len(pool) == 0 {
		return nil
	}
	result := make([]interface{}, n)
	for i := range result {
		result[i] = pool[rand.Intn(len(pool))]
	}
	return result
}
