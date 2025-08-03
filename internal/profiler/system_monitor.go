package profiler

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// SystemMetrics provides comprehensive system monitoring
type SystemMetrics struct {
	CPU    CPUMetricsDetailed `json:"cpu"`
	Memory MemoryMetricsDetailed `json:"memory"`
	Process ProcessMetrics `json:"process"`
	System SystemInfo `json:"system"`
	Timestamp time.Time `json:"timestamp"`
}

// CPUMetricsDetailed provides detailed CPU monitoring
type CPUMetricsDetailed struct {
	Usage         float64   `json:"usage_percent"`
	UserTime      float64   `json:"user_time_percent"`
	SystemTime    float64   `json:"system_time_percent"`
	IdleTime      float64   `json:"idle_time_percent"`
	IOWaitTime    float64   `json:"iowait_time_percent"`
	IRQTime       float64   `json:"irq_time_percent"`
	SoftIRQTime   float64   `json:"softirq_time_percent"`
	StealTime     float64   `json:"steal_time_percent"`
	GuestTime     float64   `json:"guest_time_percent"`
	Cores         int       `json:"cores"`
	Threads       int       `json:"threads"`
	LoadAverage   LoadAvg   `json:"load_average"`
	Frequency     float64   `json:"frequency_mhz"`
	Temperature   float64   `json:"temperature_celsius"`
	Timestamp     time.Time `json:"timestamp"`
}

// MemoryMetricsDetailed provides detailed memory monitoring
type MemoryMetricsDetailed struct {
	// Physical Memory
	TotalRAM      uint64  `json:"total_ram_bytes"`
	AvailableRAM  uint64  `json:"available_ram_bytes"`
	UsedRAM       uint64  `json:"used_ram_bytes"`
	FreeRAM       uint64  `json:"free_ram_bytes"`
	BuffersRAM    uint64  `json:"buffers_ram_bytes"`
	CachedRAM     uint64  `json:"cached_ram_bytes"`
	SharedRAM     uint64  `json:"shared_ram_bytes"`
	UsagePercent  float64 `json:"usage_percent"`
	
	// Virtual Memory
	TotalSwap     uint64  `json:"total_swap_bytes"`
	UsedSwap      uint64  `json:"used_swap_bytes"`
	FreeSwap      uint64  `json:"free_swap_bytes"`
	SwapPercent   float64 `json:"swap_percent"`
	
	// Process Memory (Go runtime)
	HeapAlloc     uint64  `json:"heap_alloc_bytes"`
	HeapSys       uint64  `json:"heap_sys_bytes"`
	HeapIdle      uint64  `json:"heap_idle_bytes"`
	HeapInuse     uint64  `json:"heap_inuse_bytes"`
	HeapReleased  uint64  `json:"heap_released_bytes"`
	HeapObjects   uint64  `json:"heap_objects"`
	StackInuse    uint64  `json:"stack_inuse_bytes"`
	StackSys      uint64  `json:"stack_sys_bytes"`
	MSpanInuse    uint64  `json:"mspan_inuse_bytes"`
	MSpanSys      uint64  `json:"mspan_sys_bytes"`
	MCacheInuse   uint64  `json:"mcache_inuse_bytes"`
	MCacheSys     uint64  `json:"mcache_sys_bytes"`
	BuckHashSys   uint64  `json:"buckhash_sys_bytes"`
	GCSys         uint64  `json:"gc_sys_bytes"`
	OtherSys      uint64  `json:"other_sys_bytes"`
	NextGC        uint64  `json:"next_gc_bytes"`
	LastGC        time.Time `json:"last_gc_time"`
	NumGC         uint32  `json:"num_gc"`
	NumForcedGC   uint32  `json:"num_forced_gc"`
	GCCPUFraction float64 `json:"gc_cpu_fraction"`
	
	// Memory Pressure Indicators
	PageFaults    uint64  `json:"page_faults"`
	MajorFaults   uint64  `json:"major_faults"`
	MinorFaults   uint64  `json:"minor_faults"`
	
	Timestamp     time.Time `json:"timestamp"`
}

// ProcessMetrics tracks process-specific metrics
type ProcessMetrics struct {
	PID           int     `json:"pid"`
	PPID          int     `json:"ppid"`
	Threads       int     `json:"threads"`
	FDs           int     `json:"file_descriptors"`
	VirtualMemory uint64  `json:"virtual_memory_bytes"`
	ResidentMemory uint64 `json:"resident_memory_bytes"`
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryPercent float64 `json:"memory_percent"`
	StartTime     time.Time `json:"start_time"`
	Uptime        time.Duration `json:"uptime"`
}

// LoadAvg represents system load averages
type LoadAvg struct {
	Load1  float64 `json:"load_1min"`
	Load5  float64 `json:"load_5min"`
	Load15 float64 `json:"load_15min"`
}

// SystemInfo provides system information
type SystemInfo struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	Hostname     string `json:"hostname"`
	KernelVersion string `json:"kernel_version"`
	Uptime       time.Duration `json:"uptime"`
}

// SystemMonitor provides comprehensive system monitoring
type SystemMonitor struct {
	mu              sync.RWMutex
	isRunning       bool
	updateInterval  time.Duration
	history         []SystemMetrics
	maxHistorySize  int
	lastCPUStats    cpuStats
	lastCPUTime     time.Time
	processStartTime time.Time
	onUpdate        func(*SystemMetrics)
}

// cpuStats holds raw CPU statistics
type cpuStats struct {
	user    uint64
	nice    uint64
	system  uint64
	idle    uint64
	iowait  uint64
	irq     uint64
	softirq uint64
	steal   uint64
	guest   uint64
	total   uint64
}

// NewSystemMonitor creates a new system monitor
func NewSystemMonitor() *SystemMonitor {
	return &SystemMonitor{
		updateInterval:   time.Second,
		maxHistorySize:   3600, // 1 hour of data at 1-second intervals
		history:         make([]SystemMetrics, 0),
		processStartTime: time.Now(),
	}
}

// Start begins system monitoring
func (sm *SystemMonitor) Start() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	
	if sm.isRunning {
		return nil
	}
	
	// Initialize CPU stats
	if err := sm.initializeCPUStats(); err != nil {
		return fmt.Errorf("failed to initialize CPU stats: %w", err)
	}
	
	sm.isRunning = true
	go sm.monitoringLoop()
	
	return nil
}

// Stop stops system monitoring
func (sm *SystemMonitor) Stop() {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.isRunning = false
}

// GetCurrentMetrics returns current system metrics
func (sm *SystemMonitor) GetCurrentMetrics() (*SystemMetrics, error) {
	cpuMetrics, err := sm.getCPUMetrics()
	if err != nil {
		return nil, fmt.Errorf("failed to get CPU metrics: %w", err)
	}
	
	memMetrics, err := sm.getMemoryMetrics()
	if err != nil {
		return nil, fmt.Errorf("failed to get memory metrics: %w", err)
	}
	
	processMetrics, err := sm.getProcessMetrics()
	if err != nil {
		return nil, fmt.Errorf("failed to get process metrics: %w", err)
	}
	
	systemInfo, err := sm.getSystemInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get system info: %w", err)
	}
	
	return &SystemMetrics{
		CPU:       *cpuMetrics,
		Memory:    *memMetrics,
		Process:   *processMetrics,
		System:    *systemInfo,
		Timestamp: time.Now(),
	}, nil
}

// SetUpdateCallback sets callback for real-time updates
func (sm *SystemMonitor) SetUpdateCallback(callback func(*SystemMetrics)) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.onUpdate = callback
}

// GetHistory returns historical metrics
func (sm *SystemMonitor) GetHistory() []SystemMetrics {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	
	// Return a copy to prevent race conditions
	history := make([]SystemMetrics, len(sm.history))
	copy(history, sm.history)
	return history
}

// monitoringLoop runs the continuous monitoring
func (sm *SystemMonitor) monitoringLoop() {
	ticker := time.NewTicker(sm.updateInterval)
	defer ticker.Stop()
	
	for {
		sm.mu.RLock()
		running := sm.isRunning
		sm.mu.RUnlock()
		
		if !running {
			break
		}
		
		select {
		case <-ticker.C:
			if metrics, err := sm.GetCurrentMetrics(); err == nil {
				sm.mu.Lock()
				sm.history = append(sm.history, *metrics)
				
				// Trim history if too large
				if len(sm.history) > sm.maxHistorySize {
					sm.history = sm.history[1:]
				}
				
				callback := sm.onUpdate
				sm.mu.Unlock()
				
				// Call callback without holding lock
				if callback != nil {
					go callback(metrics)
				}
			}
		}
	}
}

// initializeCPUStats initializes CPU statistics
func (sm *SystemMonitor) initializeCPUStats() error {
	stats, err := sm.readCPUStats()
	if err != nil {
		return err
	}
	
	sm.lastCPUStats = stats
	sm.lastCPUTime = time.Now()
	return nil
}

// readCPUStats reads CPU statistics from /proc/stat
func (sm *SystemMonitor) readCPUStats() (cpuStats, error) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return cpuStats{}, err
	}
	defer file.Close()
	
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return cpuStats{}, fmt.Errorf("failed to read CPU stats")
	}
	
	line := scanner.Text()
	fields := strings.Fields(line)
	if len(fields) < 8 || fields[0] != "cpu" {
		return cpuStats{}, fmt.Errorf("invalid CPU stats format")
	}
	
	var stats cpuStats
	var err2 error
	
	if stats.user, err2 = strconv.ParseUint(fields[1], 10, 64); err2 != nil {
		return cpuStats{}, err2
	}
	if stats.nice, err2 = strconv.ParseUint(fields[2], 10, 64); err2 != nil {
		return cpuStats{}, err2
	}
	if stats.system, err2 = strconv.ParseUint(fields[3], 10, 64); err2 != nil {
		return cpuStats{}, err2
	}
	if stats.idle, err2 = strconv.ParseUint(fields[4], 10, 64); err2 != nil {
		return cpuStats{}, err2
	}
	if len(fields) > 5 {
		if stats.iowait, err2 = strconv.ParseUint(fields[5], 10, 64); err2 != nil {
			return cpuStats{}, err2
		}
	}
	if len(fields) > 6 {
		if stats.irq, err2 = strconv.ParseUint(fields[6], 10, 64); err2 != nil {
			return cpuStats{}, err2
		}
	}
	if len(fields) > 7 {
		if stats.softirq, err2 = strconv.ParseUint(fields[7], 10, 64); err2 != nil {
			return cpuStats{}, err2
		}
	}
	if len(fields) > 8 {
		if stats.steal, err2 = strconv.ParseUint(fields[8], 10, 64); err2 != nil {
			return cpuStats{}, err2
		}
	}
	if len(fields) > 9 {
		if stats.guest, err2 = strconv.ParseUint(fields[9], 10, 64); err2 != nil {
			return cpuStats{}, err2
		}
	}
	
	stats.total = stats.user + stats.nice + stats.system + stats.idle + 
	              stats.iowait + stats.irq + stats.softirq + stats.steal + stats.guest
	
	return stats, nil
}
