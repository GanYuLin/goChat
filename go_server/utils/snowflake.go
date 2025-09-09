package utils

import (
	"sync"
	"time"
)

// Snowflake 结构体
// 适合单机/单节点环境
// 41位时间戳+12位自增+10位机器id

type Snowflake struct {
	lastTimestamp int64
	sequence      int64
	machineID     int64
	lock          sync.Mutex
}

const (
	machineIDBits  = 10
	sequenceBits   = 12
	maxMachineID   = -1 ^ (-1 << machineIDBits)
	maxSequence    = -1 ^ (-1 << sequenceBits)
	timeShift      = sequenceBits + machineIDBits
	machineIDShift = sequenceBits
	customEpoch    = int64(1704067200000) // 2024-01-01 00:00:00
)

func NewSnowflake(machineID int64) *Snowflake {
	if machineID < 0 || machineID > maxMachineID {
		panic("machineID out of range")
	}
	return &Snowflake{machineID: machineID}
}

func (s *Snowflake) NextID() int64 {
	s.lock.Lock()
	defer s.lock.Unlock()
	now := time.Now().UnixNano() / 1e6
	if now == s.lastTimestamp {
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			for now <= s.lastTimestamp {
				now = time.Now().UnixNano() / 1e6
			}
		}
	} else {
		s.sequence = 0
	}
	s.lastTimestamp = now
	id := ((now - customEpoch) << timeShift) | (s.machineID << machineIDShift) | s.sequence
	return id
}

// GenerateSnowflakeID 生成雪花ID
func GenerateSnowflakeID() (uint64, error) {
	sf := NewSnowflake(1) // 使用机器ID 1
	return uint64(sf.NextID()), nil
}
