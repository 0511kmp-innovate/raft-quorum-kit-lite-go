package engine
func AssignShard(key string) int { return JumpConsistentHash(uint64(Crc32cU32([]byte(key))), PartitionCount) }
