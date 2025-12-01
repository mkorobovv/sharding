package sharding

import (
	"fmt"
	"math/rand"
	"strconv"
	"testing"
)

func TestModShardingMigration(t *testing.T) {
	rand.New(rand.NewSource(42))

	keys := generateKeys(100_000)

	mod1 := NewModSharding(1, 2, 3)
	old := make(map[string]int, len(keys))
	for _, k := range keys {
		old[k] = mod1.Shard(k)
	}

	mod2 := NewModSharding(1, 2, 3, 4)
	migrated := 0
	for _, k := range keys {
		if mod2.Shard(k) != old[k] {
			migrated++
		}
	}

	percent := float64(migrated) / float64(len(keys)) * 100

	fmt.Printf("Total keys: %d\n", len(keys))
	fmt.Printf("Migrated keys: %d (%.2f%%)\n", migrated, percent)
}

func BenchmarkModSharding_Shard(b *testing.B) {
	mod := NewModSharding(1, 2, 3, 4, 5)
	keys := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		keys[i] = strconv.Itoa(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = mod.Shard(keys[i])
	}
}
