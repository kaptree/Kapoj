package systeminfo

import (
	"context"
	"os"
	"runtime"
	"sync"
	"time"
)

// Snapshot 是一次系统状态采集结果；不可用的指标保持 nil。
type Snapshot struct {
	Hostname      string         `json:"hostname"`
	OS            string         `json:"os"`
	Arch          string         `json:"arch"`
	CPU           CPUSnapshot    `json:"cpu"`
	Memory        MemorySnapshot `json:"memory"`
	Disk          DiskSnapshot   `json:"disk"`
	UptimeSeconds *int64         `json:"uptimeSeconds"`
	CollectedAt   time.Time      `json:"collectedAt"`
}

type CPUSnapshot struct {
	Cores        int      `json:"cores"`
	UsagePercent *float64 `json:"usagePercent"`
	Load1        *float64 `json:"load1"`
	Load5        *float64 `json:"load5"`
	Load15       *float64 `json:"load15"`
}

type MemorySnapshot struct {
	TotalBytes   *int64   `json:"totalBytes"`
	UsedBytes    *int64   `json:"usedBytes"`
	UsagePercent *float64 `json:"usagePercent"`
}

type DiskSnapshot struct {
	Path         string   `json:"path"`
	TotalBytes   *int64   `json:"totalBytes"`
	UsedBytes    *int64   `json:"usedBytes"`
	UsagePercent *float64 `json:"usagePercent"`
}

// Options 允许测试注入 /proc、cgroup 与磁盘路径；零值使用生产默认值。
type Options struct {
	ProcRoot       string
	CgroupRoot     string
	DiskPath       string
	SampleInterval time.Duration
	CacheTTL       time.Duration
	Now            func() time.Time
}

// Collector 采集宿主机（或容器 cgroup 限制下）的系统指标，并做短时缓存。
type Collector struct {
	procRoot       string
	cgroupRoot     string
	diskPath       string
	sampleInterval time.Duration
	cacheTTL       time.Duration
	now            func() time.Time

	mu       sync.Mutex
	cached   Snapshot
	cachedAt time.Time
	hasCache bool
}

func New(opts Options) *Collector {
	c := &Collector{
		procRoot:       opts.ProcRoot,
		cgroupRoot:     opts.CgroupRoot,
		diskPath:       opts.DiskPath,
		sampleInterval: opts.SampleInterval,
		cacheTTL:       opts.CacheTTL,
		now:            opts.Now,
	}
	if c.procRoot == "" {
		c.procRoot = "/proc"
	}
	if c.cgroupRoot == "" {
		c.cgroupRoot = "/sys/fs/cgroup"
	}
	if c.diskPath == "" {
		c.diskPath = "/"
	}
	if c.sampleInterval <= 0 {
		c.sampleInterval = 200 * time.Millisecond
	}
	if c.cacheTTL <= 0 {
		c.cacheTTL = 5 * time.Second
	}
	if c.now == nil {
		c.now = time.Now
	}
	return c
}

// Collect 返回当前系统快照；缓存有效时直接返回上次结果。
func (c *Collector) Collect(ctx context.Context) Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now().UTC()
	if c.hasCache && now.Sub(c.cachedAt) < c.cacheTTL {
		return c.cached
	}

	snap := c.collect(ctx, now)
	if ctx.Err() != nil {
		// A canceled sample can be degraded (for example CPU unavailable);
		// do not serve that snapshot to other callers for the cache TTL.
		return snap
	}
	c.cached = snap
	c.cachedAt = now
	c.hasCache = true
	return snap
}

func (c *Collector) collect(ctx context.Context, now time.Time) Snapshot {
	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		hostname = "unknown"
	}
	snap := Snapshot{
		Hostname:    hostname,
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		CPU:         CPUSnapshot{Cores: runtime.NumCPU()},
		Disk:        DiskSnapshot{Path: c.diskPath},
		CollectedAt: now,
	}
	snap.CPU.UsagePercent = c.readCPUUsage(ctx)
	snap.CPU.Load1, snap.CPU.Load5, snap.CPU.Load15 = c.readLoad()
	snap.Memory = c.readMemory()
	snap.Disk = c.readDisk()
	snap.UptimeSeconds = c.readUptime()
	return snap
}

func (c *Collector) readCPUUsage(ctx context.Context) *float64 {
	first, ok := readCPUFile(c.procRoot)
	if !ok {
		return nil
	}
	timer := time.NewTimer(c.sampleInterval)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil
	case <-timer.C:
	}
	second, ok := readCPUFile(c.procRoot)
	if !ok {
		return nil
	}
	return cpuUsage(first, second)
}

func (c *Collector) readLoad() (one, five, fifteen *float64) {
	data, err := os.ReadFile(c.procRoot + "/loadavg")
	if err != nil {
		return nil, nil, nil
	}
	a, b, d, ok := parseLoadavg(data)
	if !ok {
		return nil, nil, nil
	}
	return &a, &b, &d
}

func (c *Collector) readMemory() MemorySnapshot {
	hostTotal, hostAvailable, hostOK := int64(0), int64(0), false
	if data, err := os.ReadFile(c.procRoot + "/meminfo"); err == nil {
		hostTotal, hostAvailable, hostOK = parseMeminfo(data)
	}

	if total, used, ok := readCgroupMemory(c.cgroupRoot); ok {
		return MemorySnapshot{
			TotalBytes:   &total,
			UsedBytes:    &used,
			UsagePercent: percentOf(used, total),
		}
	}
	if !hostOK {
		return MemorySnapshot{}
	}
	used := hostTotal - hostAvailable
	if used < 0 {
		used = 0
	}
	return MemorySnapshot{
		TotalBytes:   &hostTotal,
		UsedBytes:    &used,
		UsagePercent: percentOf(used, hostTotal),
	}
}

func (c *Collector) readDisk() DiskSnapshot {
	out := DiskSnapshot{Path: c.diskPath}
	usage, ok := statDisk(c.diskPath)
	if !ok {
		return out
	}
	total := int64(usage.total)
	used := int64(usage.used)
	out.TotalBytes = &total
	out.UsedBytes = &used
	out.UsagePercent = percentOf(used, int64(usage.used+usage.available))
	return out
}

func (c *Collector) readUptime() *int64 {
	data, err := os.ReadFile(c.procRoot + "/uptime")
	if err != nil {
		return nil
	}
	seconds, ok := parseUptime(data)
	if !ok {
		return nil
	}
	return &seconds
}
