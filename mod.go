package sharding

import (
	"hash/crc32"
	"sync"
)

type ModSharding struct {
	mu sync.RWMutex

	numShards int
	shards    []int
}

func NewModSharding(shards ...int) *ModSharding {
	return &ModSharding{
		numShards: len(shards),
		shards:    shards,
	}
}

func (s *ModSharding) Shard(key string) (shardID int) {
	crc := crc32.ChecksumIEEE([]byte(key))

	idx := int(crc) % len(s.shards)

	return s.shards[idx]
}

func (s *ModSharding) AddShard(shardID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.shards = append(s.shards, shardID)
	s.numShards++
}
