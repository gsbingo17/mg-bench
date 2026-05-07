package workload

import (
	"context"
	"fmt"
	"sort"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/test-mars/mars-bench/internal/config"
)

type IndexSpec struct {
	Keys bson.D
	Name string
}

func DeriveIndexes(operations []config.OperationConfig) []IndexSpec {
	seen := map[string]bool{}
	var indexes []IndexSpec

	for _, oc := range operations {
		switch oc.Type {
		case "point_read", "batch_read", "batch_delete":
			field := getStringParam(oc.Params, "key_field", "_id")
			if field == "_id" {
				continue
			}
			key := fmt.Sprintf("%s_1", field)
			if seen[key] {
				continue
			}
			seen[key] = true
			indexes = append(indexes, IndexSpec{
				Keys: bson.D{{Key: field, Value: 1}},
				Name: fmt.Sprintf("bench_%s_1", field),
			})

		case "query", "query_count":
			keys := bson.D{}
			filter := parseFilterParams(oc.Params)
			filterFields := make([]string, 0, len(filter))
			for field := range filter {
				filterFields = append(filterFields, field)
			}
			sort.Strings(filterFields)
			for _, field := range filterFields {
				keys = append(keys, bson.E{Key: field, Value: 1})
			}
			sort := parseSortParams(oc.Params)
			for _, e := range sort {
				dup := false
				for _, k := range keys {
					if k.Key == e.Key {
						dup = true
						break
					}
				}
				if !dup {
					keys = append(keys, e)
				}
			}
			if len(keys) == 0 {
				continue
			}
			name := "bench"
			for _, k := range keys {
				name += fmt.Sprintf("_%s_%v", k.Key, k.Value)
			}
			if seen[name] {
				continue
			}
			seen[name] = true
			indexes = append(indexes, IndexSpec{Keys: keys, Name: name})

		case "multi_query":
			field := getStringParam(oc.Params, "hash_key", "")
			if field == "" || field == "_id" {
				continue
			}
			key := fmt.Sprintf("%s_1", field)
			if seen[key] {
				continue
			}
			seen[key] = true
			indexes = append(indexes, IndexSpec{
				Keys: bson.D{{Key: field, Value: 1}},
				Name: fmt.Sprintf("bench_%s_1", field),
			})
		}
	}

	return indexes
}

func CreateIndexes(ctx context.Context, coll *mongo.Collection, indexes []IndexSpec) error {
	for _, idx := range indexes {
		model := mongo.IndexModel{
			Keys: idx.Keys,
		}
		name, err := coll.Indexes().CreateOne(ctx, model)
		if err != nil {
			return fmt.Errorf("creating index %s: %w", idx.Name, err)
		}
		fmt.Printf("  Created index: %s\n", name)
	}
	return nil
}

func EnsureIndexes(ctx context.Context, coll *mongo.Collection, indexes []IndexSpec) (int, error) {
	existing, err := listExistingIndexes(ctx, coll)
	if err != nil {
		return 0, fmt.Errorf("listing indexes: %w", err)
	}

	var created int
	for _, idx := range indexes {
		if ei, ok := existing[sortedKeyString(idx.Keys)]; ok {
			fmt.Printf("  Index already exists: %s (keys: %s), skipping.\n", ei.Name, ei.Keys)
			continue
		}
		model := mongo.IndexModel{Keys: idx.Keys}
		name, err := coll.Indexes().CreateOne(ctx, model)
		if err != nil {
			return created, fmt.Errorf("creating index %s: %w", idx.Name, err)
		}
		fmt.Printf("  Created index: %s\n", name)
		created++
	}
	return created, nil
}

type existingIndex struct {
	Name string
	Keys string
}

type indexListEntry struct {
	Key  bson.D `bson:"key"`
	Name string `bson:"name"`
}

func listExistingIndexes(ctx context.Context, coll *mongo.Collection) (map[string]existingIndex, error) {
	cursor, err := coll.Indexes().List(ctx)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	result := make(map[string]existingIndex)
	for cursor.Next(ctx) {
		var entry indexListEntry
		if err := cursor.Decode(&entry); err != nil {
			return nil, err
		}
		keyStr := indexKeyString(entry.Key)
		result[sortedKeyString(entry.Key)] = existingIndex{Name: entry.Name, Keys: keyStr}
	}
	return result, cursor.Err()
}

func indexKeyString(keys bson.D) string {
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s_%v", k.Key, k.Value)
	}
	s := ""
	for i, p := range parts {
		if i > 0 {
			s += ","
		}
		s += p
	}
	return s
}

func sortedKeyString(keys bson.D) string {
	fields := make([]string, len(keys))
	for i, k := range keys {
		fields[i] = k.Key
	}
	sort.Strings(fields)
	s := ""
	for i, f := range fields {
		if i > 0 {
			s += ","
		}
		s += f
	}
	return s
}
