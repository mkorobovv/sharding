package sharding

import "hash/crc32"

type ModSharding struct {
	numShards int
}

func NewModSharding(numShards int) *ModSharding {
	return &ModSharding{
		numShards: numShards,
	}
}

func (s *ModSharding) Shard(key string) (shardID int) {
	crc := crc32.ChecksumIEEE([]byte(key))

	return int(crc) % s.numShards
}
