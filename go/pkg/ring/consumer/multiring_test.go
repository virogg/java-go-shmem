package consumer

import (
	"os"
	"path/filepath"
	"testing"

	ipcatomic "github.com/viroge/go-shmem/pkg/atomic"
	"github.com/viroge/go-shmem/pkg/ring"
	"github.com/viroge/go-shmem/pkg/ring/producer"

	"github.com/stretchr/testify/require"
)

// TE02: two logical rings opened in one process are physically independent
// (each its own backing file) and are addressed in-band by the TE01
// channel_id. Verifies no header aliasing, no cross-talk, and that the
// channel_id field added no bytes to the capacity/slot size math.
func TestMultiRingPerProcessNoCrossTalk(t *testing.T) {
	t.Parallel()

	const capacity, maxObj = 4, 64
	dir := t.TempDir()
	fileA := filepath.Join(dir, "lane-a.mmap")
	fileB := filepath.Join(dir, "lane-b.mmap")

	pA, err := producer.New(fileA, capacity, maxObj)
	require.NoError(t, err)
	defer func() { _ = pA.Close(true) }()
	pB, err := producer.New(fileB, capacity, maxObj)
	require.NoError(t, err)
	defer func() { _ = pB.Close(true) }()

	// Tag each lane with a distinct channel id (TE01 addressing).
	pA.SetChannelID(100)
	pB.SetChannelID(200)

	// Publish a distinct marker on each lane.
	writeMarker(t, pA, 0xAAAA)
	writeMarker(t, pB, 0xBBBB)

	// capacity/slot math is unchanged by the channel_id field: file size is
	// still exactly header + capacity*slot.
	wantSize := int64(ring.HeaderSize + capacity*maxObj)
	requireFileSize(t, fileA, wantSize)
	requireFileSize(t, fileB, wantSize)

	// Each consumer reads only its own lane's channel id and marker: no
	// aliasing, no cross-talk between the two headers/data regions.
	cA, err := New(fileA, capacity, maxObj)
	require.NoError(t, err)
	defer func() { _ = cA.Close(false) }()
	cB, err := New(fileB, capacity, maxObj)
	require.NoError(t, err)
	defer func() { _ = cB.Close(false) }()

	require.Equal(t, uint32(100), cA.ChannelID())
	require.Equal(t, uint32(200), cB.ChannelID())

	require.Equal(t, uint64(0xAAAA), readMarker(t, cA))
	require.Equal(t, uint64(0xBBBB), readMarker(t, cB))
}

func writeMarker(t *testing.T, p *producer.Producer, v uint64) {
	t.Helper()
	addr, err := p.NextToDispatch()
	require.NoError(t, err)
	ipcatomic.StoreVolatileLong(addr, v)
	p.Flush()
}

func readMarker(t *testing.T, c *Consumer) uint64 {
	t.Helper()
	require.Equal(t, int64(1), c.AvailableToFetch())
	addr, err := c.FetchNext()
	require.NoError(t, err)
	return ipcatomic.LoadVolatileLong(addr)
}

func requireFileSize(t *testing.T, path string, want int64) {
	t.Helper()
	st, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, want, st.Size())
}
