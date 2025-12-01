package sharding

import (
	"fmt"
	"math/rand"
	"strconv"
	"testing"
)

func generateKeys(n int) []string {
	keys := make([]string, n)
	for i := 0; i < n; i++ {
		keys[i] = strconv.Itoa(rand.Intn(1_000_000))
	}
	return keys
}

func mapKeysToShards(ch *ConsistentHashSharding, keys []string) map[string]string {
	mapping := make(map[string]string, len(keys))

	for _, key := range keys {
		mapping[key] = ch.Shard(key)
	}

	return mapping
}

func countMigrations(old, new map[string]string) (int, float64) {
	total := len(old)

	migrated := 0

	for key, oldShard := range old {
		if newShard, ok := new[key]; ok && newShard != oldShard {
			migrated++
		}
	}

	percent := float64(migrated) / float64(total) * 100

	return migrated, percent
}

func TestConsistentHashMigration(t *testing.T) {
	rand.New(rand.NewSource(42))

	keys := generateKeys(100_000)
	replicationFactor := 200

	ch1 := NewConsistentHashSharding(replicationFactor)
	ch1.AddShard("shard-A")
	ch1.AddShard("shard-B")
	ch1.AddShard("shard-C")

	oldMapping := mapKeysToShards(ch1, keys)

	ch2 := NewConsistentHashSharding(replicationFactor)
	ch2.AddShard("shard-A")
	ch2.AddShard("shard-B")
	ch2.AddShard("shard-C")
	ch2.AddShard("shard-D")

	newMapping := mapKeysToShards(ch2, keys)

	migrated, percent := countMigrations(oldMapping, newMapping)

	fmt.Printf("Total keys: %d\n", len(keys))
	fmt.Printf("Migrated keys: %d (%.2f%%)\n", migrated, percent)
}

func BenchmarkConsistentHashSharding_Shard(b *testing.B) {
	replicationFactor := 200

	ch := NewConsistentHashSharding(replicationFactor)
	ch.AddShard("shard-1")
	ch.AddShard("shard-2")
	ch.AddShard("shard-3")

	keys := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		keys[i] = strconv.Itoa(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ch.Shard(keys[i])
	}
}
