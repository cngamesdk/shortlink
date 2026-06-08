package service

import (
	"fmt"
	"sync"
	"time"
)

const (
	epoch          = int64(1700000000000) // 自定义起始时间 2023-11-14
	machineBits    = 10
	sequenceBits   = 12
	maxMachineID   = -1 ^ (-1 << machineBits)
	maxSequence    = -1 ^ (-1 << sequenceBits)
	machineShift   = sequenceBits
	timestampShift = machineBits + sequenceBits
)

type Snowflake struct {
	mu        sync.Mutex
	timestamp int64
	machineID int64
	sequence  int64
}

func NewSnowflake(machineID int64) (*Snowflake, error) {
	if machineID < 0 || machineID > maxMachineID {
		return nil, fmt.Errorf("machine ID must be between 0 and %d", maxMachineID)
	}
	return &Snowflake{machineID: machineID}, nil
}

func (s *Snowflake) Generate() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli() - epoch

	if now == s.timestamp {
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			for now <= s.timestamp {
				now = time.Now().UnixMilli() - epoch
			}
		}
	} else {
		s.sequence = 0
	}

	s.timestamp = now
	return now<<timestampShift | s.machineID<<machineShift | s.sequence
}

// Base62编码
const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func Base62Encode(num int64) string {
	if num == 0 {
		return "0"
	}
	var result []byte
	for num > 0 {
		result = append([]byte{base62Chars[num%62]}, result...)
		num /= 62
	}
	return string(result)
}
