package profiler

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// FunctionMetrics tracks performance metrics for individual functions
type FunctionMetrics struct {
	Name          string        `json:"name"`
	ExecutionTime time.Duration `json:"execution_time"`
	CPUUsage      float64       `json:"cpu_usage"`
	CallCount     int64         `json:"call_count"`
	MemoryDelta   int64         `json:"memory_delta"`
	LastCalled    time.Time     `json:"last_called"`
	AverageTime   time.Duration `json:"average_time"`
	MinTime       time.Duration `json:"min_time"`
	MaxTime       time.Duration `json:"max_time"`
}

// MemoryMetrics tracks detailed memory usage
type MemoryMetrics struct {
	HeapAlloc     uint64  `json:"heap_alloc"`
	HeapSys       uint64  `json:"heap_sys"`
	HeapIdle      uint64  `json:"heap_idle"`
	HeapInuse     uint64  `json:"heap_inuse"`
	HeapReleased  uint64  `json:"heap_released"`
	HeapObjects   uint64  `json:"heap_objects"`
	StackInuse    uint64  `json:"stack_inuse"`
	StackSys      uint64  `json:"stack_sys"`
	MSpanInuse    uint64  `json:"mspan_inuse"`
	MSpanSys      uint64  `json:"mspan_sys"`
	MCacheInuse   uint64  `json:"mcache_inuse"`
	MCacheSys     uint64  `json:"mcache_sys"`
	NumGC         uint32  `json:"num_gc"`
	GCCPUFraction float64 `json:"gc_cpu_fraction"`
	Timestamp     time.Time `json:"timestamp"`
}

// LoopMetrics tracks loop performance
type LoopMetrics struct {
	Identifier       string        `json:"identifier"`
	TotalIterations  int64         `json:"total_iterations"`
	AverageIterTime  time.Duration `json:"average_iter_time"`
	TotalTime        time.Duration `json:"total_time"`
	MaxIterTime      time.Duration `json:"max_iter_time"`
	MinIterTime      time.Duration `json:"min_iter_time"`
	MemoryPerIter    int64         `json:"memory_per_iter"`
	LastUpdated      time.Time     `json:"last_updated"`
}

// CPUMetrics tracks CPU usage over time
type CPUMetrics struct {
	Usage     float64   `json:"usage"`
	UserTime  float64   `json:"user_time"`
	SysTime   float64   `json:"sys_time"`
	IdleTime  float64   `json:"idle_time"`
	Timestamp time.Time `json:"timestamp"`
}

// PerformanceProfiler is the main profiler struct
type PerformanceProfiler struct {
	functions       map[string]*FunctionMetrics
	memoryHistory   []MemoryMetrics
	loops           map[string]*LoopMetrics
	cpuHistory      []CPUMetrics
	leakDetector    *MemoryLeakDetector
	startTime       time.Time
	isRunning       bool
	ctx             context.Context
	cancel          context.CancelFunc
	mu              sync.RWMutex
	updateInterval  time.Duration
	maxHistorySize  int
	onUpdate        func(*PerformanceSnapshot)
}

// PerformanceSnapshot represents a point-in-time performance snapshot
type PerformanceSnapshot struct {
	Timestamp     time.Time                  `json:"timestamp"`
	Functions     map[string]*FunctionMetrics `json:"functions"`
	Memory        MemoryMetrics              `json:"memory"`
	Loops         map[string]*LoopMetrics    `json:"loops"`
	CPU           CPUMetrics                 `json:"cpu"`
	TotalRuntime  time.Duration              `json:"total_runtime"`
	ActiveThreads int                        `json:"active_threads"`
}

// NewPerformanceProfiler creates a new performance profiler
func NewPerformanceProfiler() *PerformanceProfiler {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &PerformanceProfiler{
		functions:      make(map[string]*FunctionMetrics),
		loops:          make(map[string]*LoopMetrics),
		memoryHistory:  make([]MemoryMetrics, 0),
		cpuHistory:     make([]CPUMetrics, 0),
		leakDetector:   NewMemoryLeakDetector(),
		startTime:      time.Now(),
		ctx:            ctx,
		cancel:         cancel,
		updateInterval: 100 * time.Millisecond,
		maxHistorySize: 1000,
	}
}

// Start begins the profiling process
func (p *PerformanceProfiler) Start() {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if p.isRunning {
		return
	}
	
	p.isRunning = true
	p.startTime = time.Now()
	
	// Start memory leak detection
	p.leakDetector.Start()
	
	// Start background monitoring
	go p.backgroundMonitoring()
}

// Stop stops the profiling process
func (p *PerformanceProfiler) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if !p.isRunning {
		return
	}
	
	p.isRunning = false
	p.leakDetector.Stop()
	p.cancel()
}

// ProfileFunction wraps a function call with performance monitoring
func (p *PerformanceProfiler) ProfileFunction(name string, fn func()) {
	start := time.Now()
	var memBefore runtime.MemStats
	runtime.ReadMemStats(&memBefore)
	
	// Execute the function
	fn()
	
	duration := time.Since(start)
	var memAfter runtime.MemStats
	runtime.ReadMemStats(&memAfter)
	
	memoryDelta := int64(memAfter.HeapAlloc) - int64(memBefore.HeapAlloc)
	
	p.recordFunctionMetrics(name, duration, memoryDelta)
}

// ProfileFunctionWithReturn wraps a function call that returns a value
func (p *PerformanceProfiler) ProfileFunctionWithReturn(name string, fn func() interface{}) interface{} {
	start := time.Now()
	var memBefore runtime.MemStats
	runtime.ReadMemStats(&memBefore)
	
	// Execute the function
	result := fn()
	
	duration := time.Since(start)
	var memAfter runtime.MemStats
	runtime.ReadMemStats(&memAfter)
	
	memoryDelta := int64(memAfter.HeapAlloc) - int64(memBefore.HeapAlloc)
	
	p.recordFunctionMetrics(name, duration, memoryDelta)
	
	return result
}

// StartLoopProfiling begins profiling a loop
func (p *PerformanceProfiler) StartLoopProfiling(identifier string) *LoopProfiler {
	return &LoopProfiler{
		profiler:   p,
		identifier: identifier,
		startTime:  time.Now(),
	}
}

// recordFunctionMetrics records metrics for a function call
func (p *PerformanceProfiler) recordFunctionMetrics(name string, duration time.Duration, memoryDelta int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	metrics, exists := p.functions[name]
	if !exists {
		metrics = &FunctionMetrics{
			Name:        name,
			MinTime:     duration,
			MaxTime:     duration,
			LastCalled:  time.Now(),
		}
		p.functions[name] = metrics
	}
	
	// Update metrics
	metrics.CallCount++
	metrics.ExecutionTime += duration
	metrics.MemoryDelta += memoryDelta
	metrics.LastCalled = time.Now()
	metrics.AverageTime = time.Duration(int64(metrics.ExecutionTime) / metrics.CallCount)
	
	if duration < metrics.MinTime {
		metrics.MinTime = duration
	}
	if duration > metrics.MaxTime {
		metrics.MaxTime = duration
	}
}

// GetCurrentMemoryMetrics returns current memory usage
func (p *PerformanceProfiler) GetCurrentMemoryMetrics() MemoryMetrics {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	return MemoryMetrics{
		HeapAlloc:     m.HeapAlloc,
		HeapSys:       m.HeapSys,
		HeapIdle:      m.HeapIdle,
		HeapInuse:     m.HeapInuse,
		HeapReleased:  m.HeapReleased,
		HeapObjects:   m.HeapObjects,
		StackInuse:    m.StackInuse,
		StackSys:      m.StackSys,
		MSpanInuse:    m.MSpanInuse,
		MSpanSys:      m.MSpanSys,
		MCacheInuse:   m.MCacheInuse,
		MCacheSys:     m.MCacheSys,
		NumGC:         m.NumGC,
		GCCPUFraction: m.GCCPUFraction,
		Timestamp:     time.Now(),
	}
}

// GetCurrentSnapshot returns a current performance snapshot
func (p *PerformanceProfiler) GetCurrentSnapshot() *PerformanceSnapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	// Copy functions map
	functions := make(map[string]*FunctionMetrics)
	for k, v := range p.functions {
		funcCopy := *v
		functions[k] = &funcCopy
	}
	
	// Copy loops map
	loops := make(map[string]*LoopMetrics)
	for k, v := range p.loops {
		loopCopy := *v
		loops[k] = &loopCopy
	}
	
	return &PerformanceSnapshot{
		Timestamp:     time.Now(),
		Functions:     functions,
		Memory:        p.GetCurrentMemoryMetrics(),
		Loops:         loops,
		CPU:           p.getCurrentCPUMetrics(),
		TotalRuntime:  time.Since(p.startTime),
		ActiveThreads: runtime.NumGoroutine(),
	}
}

// backgroundMonitoring runs continuous monitoring in the background
func (p *PerformanceProfiler) backgroundMonitoring() {
	ticker := time.NewTicker(p.updateInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			p.collectMetrics()
		}
	}
}

// collectMetrics collects current metrics
func (p *PerformanceProfiler) collectMetrics() {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	// Collect memory metrics
	memMetrics := p.GetCurrentMemoryMetrics()
	p.memoryHistory = append(p.memoryHistory, memMetrics)
	
	// Collect CPU metrics
	cpuMetrics := p.getCurrentCPUMetrics()
	p.cpuHistory = append(p.cpuHistory, cpuMetrics)
	
	// Trim history if too large
	if len(p.memoryHistory) > p.maxHistorySize {
		p.memoryHistory = p.memoryHistory[1:]
	}
	if len(p.cpuHistory) > p.maxHistorySize {
		p.cpuHistory = p.cpuHistory[1:]
	}
	
	// Call update callback if set
	if p.onUpdate != nil {
		snapshot := p.GetCurrentSnapshot()
		go p.onUpdate(snapshot)
	}
}

// getCurrentCPUMetrics returns current CPU metrics (simplified)
func (p *PerformanceProfiler) getCurrentCPUMetrics() CPUMetrics {
	// This is a simplified implementation
	// In a real implementation, you'd want to use system calls or libraries
	// to get actual CPU usage
	return CPUMetrics{
		Usage:     0.0, // TODO: Implement actual CPU usage calculation
		UserTime:  0.0,
		SysTime:   0.0,
		IdleTime:  0.0,
		Timestamp: time.Now(),
	}
}

// SetUpdateCallback sets a callback function for real-time updates
func (p *PerformanceProfiler) SetUpdateCallback(callback func(*PerformanceSnapshot)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.onUpdate = callback
}

// GenerateReport generates a comprehensive performance report
func (p *PerformanceProfiler) GenerateReport() *PerformanceReport {
	snapshot := p.GetCurrentSnapshot()
	
	return &PerformanceReport{
		Summary: p.generateSummary(snapshot),
		Functions: snapshot.Functions,
		Memory: MemoryReport{
			Current: snapshot.Memory,
			History: p.memoryHistory,
			Peak: p.getPeakMemory(),
		},
		Loops: snapshot.Loops,
		CPU: CPUReport{
			Current: snapshot.CPU,
			History: p.cpuHistory,
			Average: p.getAverageCPU(),
		},
		MemoryLeaks: p.GetMemoryLeaks(),
		GCStats: p.GetGCStats(),
		MemoryTrend: p.GetMemoryTrend(),
		Runtime: snapshot.TotalRuntime,
		Recommendations: p.generateRecommendations(snapshot),
	}
}

// PerformanceReport represents a comprehensive performance report
type PerformanceReport struct {
	Summary         string                     `json:"summary"`
	Functions       map[string]*FunctionMetrics `json:"functions"`
	Memory          MemoryReport               `json:"memory"`
	Loops           map[string]*LoopMetrics    `json:"loops"`
	CPU             CPUReport                  `json:"cpu"`
	MemoryLeaks     []MemoryLeak               `json:"memory_leaks"`
	GCStats         []GCStats                  `json:"gc_stats"`
	MemoryTrend     string                     `json:"memory_trend"`
	Runtime         time.Duration              `json:"runtime"`
	Recommendations []string                   `json:"recommendations"`
}

type MemoryReport struct {
	Current MemoryMetrics   `json:"current"`
	History []MemoryMetrics `json:"history"`
	Peak    MemoryMetrics   `json:"peak"`
}

type CPUReport struct {
	Current CPUMetrics   `json:"current"`
	History []CPUMetrics `json:"history"`
	Average CPUMetrics   `json:"average"`
}

// Helper methods for report generation
func (p *PerformanceProfiler) generateSummary(snapshot *PerformanceSnapshot) string {
	return fmt.Sprintf("Performance analysis completed. Runtime: %v, Functions tracked: %d, Memory usage: %s",
		snapshot.TotalRuntime,
		len(snapshot.Functions),
		formatBytes(snapshot.Memory.HeapAlloc))
}

func (p *PerformanceProfiler) getPeakMemory() MemoryMetrics {
	var peak MemoryMetrics
	for _, mem := range p.memoryHistory {
		if mem.HeapAlloc > peak.HeapAlloc {
			peak = mem
		}
	}
	return peak
}

func (p *PerformanceProfiler) getAverageCPU() CPUMetrics {
	if len(p.cpuHistory) == 0 {
		return CPUMetrics{}
	}
	
	var total CPUMetrics
	for _, cpu := range p.cpuHistory {
		total.Usage += cpu.Usage
		total.UserTime += cpu.UserTime
		total.SysTime += cpu.SysTime
		total.IdleTime += cpu.IdleTime
	}
	
	count := float64(len(p.cpuHistory))
	return CPUMetrics{
		Usage:    total.Usage / count,
		UserTime: total.UserTime / count,
		SysTime:  total.SysTime / count,
		IdleTime: total.IdleTime / count,
	}
}

func (p *PerformanceProfiler) generateRecommendations(snapshot *PerformanceSnapshot) []string {
	var recommendations []string
	
	// Analyze function performance
	for name, metrics := range snapshot.Functions {
		if metrics.AverageTime > 100*time.Millisecond {
			recommendations = append(recommendations, 
				fmt.Sprintf("Function '%s' has high average execution time (%v). Consider optimization.", 
					name, metrics.AverageTime))
		}
		
		if metrics.MemoryDelta > 1024*1024 { // 1MB
			recommendations = append(recommendations, 
				fmt.Sprintf("Function '%s' allocates significant memory (%s). Check for memory leaks.", 
					name, formatBytes(uint64(metrics.MemoryDelta))))
		}
	}
	
	// Analyze memory usage
	if snapshot.Memory.HeapAlloc > 100*1024*1024 { // 100MB
		recommendations = append(recommendations, 
			"High memory usage detected. Consider memory optimization strategies.")
	}
	
	if snapshot.Memory.GCCPUFraction > 0.1 {
		recommendations = append(recommendations, 
			"High GC CPU usage. Consider reducing allocation rate.")
	}
	
	return recommendations
}

// GetMemoryLeaks returns detected memory leaks
func (p *PerformanceProfiler) GetMemoryLeaks() []MemoryLeak {
	return p.leakDetector.GetLeaks()
}

// GetMemoryTrend returns current memory trend
func (p *PerformanceProfiler) GetMemoryTrend() string {
	return p.leakDetector.GetMemoryTrend()
}

// GetGCStats returns garbage collection statistics
func (p *PerformanceProfiler) GetGCStats() []GCStats {
	return p.leakDetector.GetGCStats()
}

// ForceGC forces garbage collection and measures impact
func (p *PerformanceProfiler) ForceGC() (uint64, time.Duration) {
	return p.leakDetector.ForceGC()
}

// Utility function to format bytes
func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// ToJSON converts the report to JSON
func (r *PerformanceReport) ToJSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}
