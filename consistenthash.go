package sharding

import (
	"fmt"
	"hash/crc32"
	"sort"
	"sync"
)

type ConsistentHashSharding struct {
	mu sync.RWMutex

	sortedHashKeys    []uint32
	ring              map[uint32]string
	replicationFactor int
}

func NewConsistentHashSharding(replicationFactor int) *ConsistentHashSharding {
	return &ConsistentHashSharding{
		ring:              make(map[uint32]string),
		sortedHashKeys:    make([]uint32, 0),
		replicationFactor: replicationFactor,
	}
}

func (c *ConsistentHashSharding) hash(key string) uint32 {
	return crc32.ChecksumIEEE([]byte(key))
}

func (c *ConsistentHashSharding) AddShard(shardID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i := 0; i < c.replicationFactor; i++ {
		virtualNode := fmt.Sprintf("%s_%d", shardID, i)

		hashKey := c.hash(virtualNode)

		if _, exists := c.ring[hashKey]; !exists {
			c.ring[hashKey] = shardID

			c.sortedHashKeys = append(c.sortedHashKeys, hashKey)
		}
	}

	sort.Slice(c.sortedHashKeys, func(i, j int) bool {
		return c.sortedHashKeys[i] < c.sortedHashKeys[j]
	})
}

func (c *ConsistentHashSharding) Shard(key string) (shardID string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	hash := c.hash(key)

	idx := sort.Search(len(c.sortedHashKeys), func(i int) bool {
		return c.sortedHashKeys[i] >= hash
	})

	if idx == len(c.sortedHashKeys) {
		idx = 0
	}

	return c.ring[c.sortedHashKeys[idx]]
}
