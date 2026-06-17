package ring

import (
	"errors"
	"fmt"

	"github.com/viroge/go-shmem/pkg/config"
	"github.com/viroge/go-shmem/pkg/memory"
)

const (
	CacheLine = 64
	SeqPrefixPadding = 24

	HeaderSize = CacheLine + CacheLine

	ProducerSeqOffset = SeqPrefixPadding
	ConsumerSeqOffset = CacheLine + SeqPrefixPadding

	// ChannelIDOffset is a reserved lane id (a uint32 value stored in a 64-bit
	// volatile cell, reusing the seq primitive for cross-language parity) in the
	// header's free zone after the consumer sequence. Defaults to 0, so rings
	// that never set it stay bit-identical to before. Frozen; must match the
	// Java side (WaitingRing*.CHANNEL_ID_OFFSET = 96).
	ChannelIDOffset = ConsumerSeqOffset + 8
)

var (
	ErrRingFull = errors.New("ring full")
	ErrNoData = errors.New("no data")
)

func Init(r config.Ring) error {
	backend := backend(r)
	name, err := Name(r)
	if err != nil {
		return err
	}
	totalSize := HeaderSize + r.Capacity*r.MaxObjectSize
	region, err := memory.OpenRegion(backend, name, totalSize)
	if err != nil {
		return err
	}
	return region.Close()
}


func Reset(r config.Ring) error {
	backend := backend(r)
	name, err := Name(r)
	if err != nil {
		return err
	}
	return memory.DeleteRegion(backend, name)
}

func Name(r config.Ring) (string, error) {
	backend := backend(r)
	switch backend {
	case memory.BackendMmap:
		return r.Filename, nil
	case memory.BackendPosixShm:
		return r.ShmName, nil
	default:
		return "", fmt.Errorf("unknown backend: %q", backend)
	}
}

func backend(r config.Ring) string {
	backend := r.Backend
	if backend == "" {
		backend = memory.BackendMmap
	}
	return backend
}