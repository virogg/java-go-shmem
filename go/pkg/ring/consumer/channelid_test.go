package consumer

import (
	"path/filepath"
	"testing"

	"github.com/viroge/go-shmem/pkg/ring"
	"github.com/viroge/go-shmem/pkg/ring/producer"

	"github.com/stretchr/testify/require"
)

// TE01: channel_id is a reserved uint32 lane id stored in the header's free
// zone (offset 96, after the consumer sequence). It defaults to 0 so rings
// that never set it stay bit-identical to before, and round-trips
// producer->consumer over the shared mapping.
func TestChannelIDRoundTrip(t *testing.T) {
	t.Parallel()

	// Offset is frozen and must match the Java side
	// (WaitingRing*.CHANNEL_ID_OFFSET) byte-for-byte.
	require.Equal(t, 96, ring.ChannelIDOffset)

	filename := filepath.Join(t.TempDir(), "chan.mmap")

	p, err := producer.New(filename, 16, 64)
	require.NoError(t, err)

	// Fresh ring defaults to 0.
	require.Equal(t, uint32(0), p.ChannelID())

	c0, err := New(filename, 16, 64)
	require.NoError(t, err)
	require.Equal(t, uint32(0), c0.ChannelID())

	// Producer writes; a consumer mapping the same file reads it back.
	p.SetChannelID(7)
	require.Equal(t, uint32(7), p.ChannelID())

	c, err := New(filename, 16, 64)
	require.NoError(t, err)
	require.Equal(t, uint32(7), c.ChannelID())
}
