package systeminfo

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCPUUsage(t *testing.T) {
	got := cpuUsage(cpuTimes{total: 100, idle: 80}, cpuTimes{total: 200, idle: 120})
	require.NotNil(t, got)
	assert.InDelta(t, 60, *got, 0.01)
	assert.Nil(t, cpuUsage(cpuTimes{total: 100}, cpuTimes{total: 100}))
}

func TestParseMeminfo(t *testing.T) {
	total, available, ok := parseMeminfo([]byte("MemTotal: 16000000 kB\nMemAvailable: 8000000 kB\n"))
	require.True(t, ok)
	assert.EqualValues(t, 16_384_000_000, total)
	assert.EqualValues(t, 8_192_000_000, available)
}

func TestParseMeminfoFallsBack(t *testing.T) {
	data := []byte("MemTotal: 1000 kB\nMemFree: 100 kB\nBuffers: 50 kB\nCached: 250 kB\n")
	total, available, ok := parseMeminfo(data)
	require.True(t, ok)
	assert.EqualValues(t, 1_024_000, total)
	assert.EqualValues(t, 409_600, available)
}

func TestCgroupMemoryV2(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "memory.max"), []byte("1000\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "memory.current"), []byte("600\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "memory.stat"), []byte("inactive_file 100\n"), 0o644))

	total, used, ok := readCgroupMemory(dir)
	require.True(t, ok)
	assert.EqualValues(t, 1000, total)
	assert.EqualValues(t, 500, used)
}

func TestCgroupMemoryUnlimitedFallsBack(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "memory.max"), []byte("max\n"), 0o644))
	_, _, ok := readCgroupMemory(dir)
	assert.False(t, ok)
}

func TestParseCPUStat(t *testing.T) {
	times, ok := parseCPUStat([]byte("cpu  10 20 30 40 50 60 70 80 90 100\ncpu0 1 2 3 4 5 6 7 8\n"))
	require.True(t, ok)
	assert.EqualValues(t, 360, times.total)
	assert.EqualValues(t, 90, times.idle)
}

func TestCgroupMemoryV1(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "memory"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "memory", "memory.limit_in_bytes"), []byte("1000\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "memory", "memory.usage_in_bytes"), []byte("400\n"), 0o644))

	total, used, ok := readCgroupMemoryV1(dir)
	require.True(t, ok)
	assert.EqualValues(t, 1000, total)
	assert.EqualValues(t, 400, used)
}

func TestCgroupMemoryV1Unlimited(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "memory"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "memory", "memory.limit_in_bytes"), []byte("9223372036854771712\n"), 0o644))
	_, _, ok := readCgroupMemoryV1(dir)
	assert.False(t, ok)
}

func TestStatDisk(t *testing.T) {
	usage, ok := statDisk(t.TempDir())
	if !ok {
		t.Skip("statfs unavailable on this platform")
	}
	assert.Greater(t, usage.total, uint64(0))
	assert.LessOrEqual(t, usage.used, usage.total)
}

func TestParseLoadavg(t *testing.T) {
	one, five, fifteen, ok := parseLoadavg([]byte("0.41 0.33 0.28 1/234 5678\n"))
	require.True(t, ok)
	assert.InDelta(t, 0.41, one, 0.001)
	assert.InDelta(t, 0.33, five, 0.001)
	assert.InDelta(t, 0.28, fifteen, 0.001)
}

func TestParseUptime(t *testing.T) {
	seconds, ok := parseUptime([]byte("864000.12 12345.67\n"))
	require.True(t, ok)
	assert.EqualValues(t, 864000, seconds)
}

func TestCollectorUnavailableProc(t *testing.T) {
	dir := t.TempDir()
	c := New(Options{
		ProcRoot: dir, CgroupRoot: dir,
		DiskPath:       filepath.Join(dir, "missing"),
		SampleInterval: time.Millisecond, CacheTTL: 0,
	})
	snap := c.Collect(context.Background())
	assert.NotEmpty(t, snap.Hostname)
	assert.Nil(t, snap.CPU.UsagePercent)
	assert.Nil(t, snap.Memory.TotalBytes)
	assert.Nil(t, snap.Disk.TotalBytes)
	assert.Nil(t, snap.UptimeSeconds)
}

func TestCollectorDoesNotCacheCanceledContext(t *testing.T) {
	first := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	second := first.Add(time.Minute)
	dir := t.TempDir()
	times := []time.Time{first, second}
	calls := 0
	c := New(Options{
		ProcRoot: dir, CgroupRoot: dir, DiskPath: dir,
		SampleInterval: time.Millisecond, CacheTTL: time.Hour,
		Now: func() time.Time {
			t := times[min(calls, len(times)-1)]
			calls++
			return t
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assert.Equal(t, first, c.Collect(ctx).CollectedAt)
	assert.Equal(t, second, c.Collect(context.Background()).CollectedAt)
}

func TestCollectorCache(t *testing.T) {
	first := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	second := first.Add(time.Minute)
	dir := t.TempDir()
	times := []time.Time{first, second}
	calls := 0
	c := New(Options{
		ProcRoot: dir, CgroupRoot: dir, DiskPath: dir,
		SampleInterval: time.Millisecond, CacheTTL: time.Hour,
		Now: func() time.Time {
			t := times[min(calls, len(times)-1)]
			calls++
			return t
		},
	})
	assert.Equal(t, first, c.Collect(context.Background()).CollectedAt)
	assert.Equal(t, first, c.Collect(context.Background()).CollectedAt)
}
