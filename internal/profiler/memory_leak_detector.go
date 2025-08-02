package profiler

import (
	"runtime"
	"sync"
	"time"
)

// MemoryLeakDetector detects memory leaks and monitors GC
type MemoryLeakDetector struct {
	snapshots       []MemorySnapshot
	gcStats         []GCStats
	leaks           []MemoryLeak
	mu              sync.RWMutex
	isRunning       bool
	checkInterval   time.Duration
	leakThreshold   uint64 // bytes
	maxSnapshots    int
}

// MemorySnapshot represents a point-in-time memory snapshot
type MemorySnapshot struct {
	Timestamp    time.Time `json:"timestamp"`
	HeapAlloc    uint64    `json:"heap_alloc"`
	HeapSys      uint64    `json:"heap_sys"`
	HeapIdle     uint64    `json:"heap_idle"`
	HeapInuse    uint64    `json:"heap_inuse"`
	HeapReleased uint64    `json:"heap_released"`
	HeapObjects  uint64    `json:"heap_objects"`
	StackInuse   uint64    `json:"stack_inuse"`
	StackSys     uint64    `json:"stack_sys"`
	NumGC        uint32    `json:"num_gc"`
	NumForcedGC  uint32    `json:"num_forced_gc"`
	GCCPUFraction float64  `json:"gc_cpu_fraction"`
	PauseTotalNs uint64    `json:"pause_total_ns"`
	LastGC       uint64    `json:"last_gc"`
}

// GCStats represents garbage collection statistics
type GCStats struct {
	Timestamp     time.Time     `json:"timestamp"`
	NumGC         uint32        `json:"num_gc"`
	PauseTotal    time.Duration `json:"pause_total"`
	PauseNs       []uint64      `json:"pause_ns"`
	PauseEnd      []uint64      `json:"pause_end"`
	LastGC        time.Time     `json:"last_gc"`
	GCCPUFraction float64       `json:"gc_cpu_fraction"`
	MemoryFreed   uint64        `json:"memory_freed"`
	Collections   uint32        `json:"collections_since_last"`
}

// MemoryLeak represents a detected memory leak
type MemoryLeak struct {
	DetectedAt    time.Time `json:"detected_at"`
	Type          string    `json:"type"`
	Description   string    `json:"description"`
	Severity      string    `json:"severity"`
	MemoryGrowth  uint64    `json:"memory_growth"`
	Duration      time.Duration `json:"duration"`
	Recommendation string   `json:"recommendation"`
}

// NewMemoryLeakDetector creates a new memory leak detector
func NewMemoryLeakDetector() *MemoryLeakDetector {
	return &MemoryLeakDetector{
		snapshots:     make([]MemorySnapshot, 0),
		gcStats:       make([]GCStats, 0),
		leaks:         make([]MemoryLeak, 0),
		checkInterval: 2 * time.Second,
		leakThreshold: 10 * 1024 * 1024, // 10MB
		maxSnapshots:  500,
	}
}

// Start begins memory leak detection
func (mld *MemoryLeakDetector) Start() {
	mld.mu.Lock()
	defer mld.mu.Unlock()
	
	if mld.isRunning {
		return
	}
	
	mld.isRunning = true
	go mld.monitorMemory()
}

// Stop stops memory leak detection
func (mld *MemoryLeakDetector) Stop() {
	mld.mu.Lock()
	defer mld.mu.Unlock()
	mld.isRunning = false
}

// monitorMemory continuously monitors memory usage
func (mld *MemoryLeakDetector) monitorMemory() {
	ticker := time.NewTicker(mld.checkInterval)
	defer ticker.Stop()
	
	for mld.isRunning {
		select {
		case <-ticker.C:
			mld.takeSnapshot()
			mld.analyzeForLeaks()
		}
	}
}

// takeSnapshot captures current memory state
func (mld *MemoryLeakDetector) takeSnapshot() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	snapshot := MemorySnapshot{
		Timestamp:     time.Now(),
		HeapAlloc:     m.HeapAlloc,
		HeapSys:       m.HeapSys,
		HeapIdle:      m.HeapIdle,
		HeapInuse:     m.HeapInuse,
		HeapReleased:  m.HeapReleased,
		HeapObjects:   m.HeapObjects,
		StackInuse:    m.StackInuse,
		StackSys:      m.StackSys,
		NumGC:         m.NumGC,
		NumForcedGC:   m.NumForcedGC,
		GCCPUFraction: m.GCCPUFraction,
		PauseTotalNs:  m.PauseTotalNs,
		LastGC:        m.LastGC,
	}
	
	mld.mu.Lock()
	defer mld.mu.Unlock()
	
	mld.snapshots = append(mld.snapshots, snapshot)
	
	// Keep only recent snapshots
	if len(mld.snapshots) > mld.maxSnapshots {
		mld.snapshots = mld.snapshots[1:]
	}
	
	// Update GC stats
	mld.updateGCStats(snapshot)
}

// updateGCStats updates garbage collection statistics
func (mld *MemoryLeakDetector) updateGCStats(snapshot MemorySnapshot) {
	var prevGCCount uint32
	
	if len(mld.gcStats) > 0 {
		last := mld.gcStats[len(mld.gcStats)-1]
		prevGCCount = last.NumGC
	}
	
	gcStat := GCStats{
		Timestamp:     snapshot.Timestamp,
		NumGC:         snapshot.NumGC,
		PauseTotal:    time.Duration(snapshot.PauseTotalNs),
		LastGC:        time.Unix(0, int64(snapshot.LastGC)),
		GCCPUFraction: snapshot.GCCPUFraction,
		Collections:   snapshot.NumGC - prevGCCount,
	}
	
	// Calculate memory freed by GC
	if len(mld.snapshots) > 1 {
		prev := mld.snapshots[len(mld.snapshots)-2]
		if snapshot.NumGC > prev.NumGC {
			// GC occurred, calculate freed memory
			gcStat.MemoryFreed = prev.HeapAlloc - snapshot.HeapAlloc
		}
	}
	
	mld.gcStats = append(mld.gcStats, gcStat)
	
	// Keep only recent GC stats
	if len(mld.gcStats) > mld.maxSnapshots {
		mld.gcStats = mld.gcStats[1:]
	}
}

// analyzeForLeaks analyzes memory patterns for potential leaks
func (mld *MemoryLeakDetector) analyzeForLeaks() {
	mld.mu.RLock()
	defer mld.mu.RUnlock()
	
	if len(mld.snapshots) < 10 {
		return // Need more data
	}
	
	// Check for continuous memory growth
	mld.checkContinuousGrowth()
	
	// Check for high GC pressure
	mld.checkGCPressure()
	
	// Check for memory not being freed
	mld.checkMemoryNotFreed()
	
	// Check for object accumulation
	mld.checkObjectAccumulation()
}

// checkContinuousGrowth detects continuous memory growth
func (mld *MemoryLeakDetector) checkContinuousGrowth() {
	recent := mld.snapshots[len(mld.snapshots)-10:]
	
	growthCount := 0
	totalGrowth := uint64(0)
	
	for i := 1; i < len(recent); i++ {
		if recent[i].HeapAlloc > recent[i-1].HeapAlloc {
			growthCount++
			totalGrowth += recent[i].HeapAlloc - recent[i-1].HeapAlloc
		}
	}
	
	// If memory grew in 80% of samples and total growth > threshold
	if growthCount >= 8 && totalGrowth > mld.leakThreshold {
		leak := MemoryLeak{
			DetectedAt:     time.Now(),
			Type:           "continuous_growth",
			Description:    "Memory continuously growing without being freed",
			Severity:       "high",
			MemoryGrowth:   totalGrowth,
			Duration:       recent[len(recent)-1].Timestamp.Sub(recent[0].Timestamp),
			Recommendation: "Check for objects not being garbage collected, circular references, or global variable accumulation",
		}
		
		mld.leaks = append(mld.leaks, leak)
	}
}

// checkGCPressure detects high garbage collection pressure
func (mld *MemoryLeakDetector) checkGCPressure() {
	if len(mld.gcStats) < 5 {
		return
	}
	
	recent := mld.gcStats[len(mld.gcStats)-5:]
	avgGCFraction := 0.0
	totalCollections := uint32(0)
	
	for _, stat := range recent {
		avgGCFraction += stat.GCCPUFraction
		totalCollections += stat.Collections
	}
	
	avgGCFraction /= float64(len(recent))
	
	// High GC pressure if >5% CPU time or >10 collections in recent period
	if avgGCFraction > 0.05 || totalCollections > 10 {
		severity := "medium"
		if avgGCFraction > 0.1 {
			severity = "high"
		}
		
		leak := MemoryLeak{
			DetectedAt:     time.Now(),
			Type:           "gc_pressure",
			Description:    "High garbage collection pressure detected",
			Severity:       severity,
			MemoryGrowth:   0,
			Duration:       recent[len(recent)-1].Timestamp.Sub(recent[0].Timestamp),
			Recommendation: "Reduce allocation rate, reuse objects, or optimize data structures",
		}
		
		mld.leaks = append(mld.leaks, leak)
	}
}

// checkMemoryNotFreed detects memory that's not being freed by GC
func (mld *MemoryLeakDetector) checkMemoryNotFreed() {
	if len(mld.snapshots) < 20 {
		return
	}
	
	recent := mld.snapshots[len(mld.snapshots)-20:]
	
	// Check if heap size keeps growing despite GC
	minHeap := recent[0].HeapAlloc
	maxHeap := recent[0].HeapAlloc
	gcCount := recent[0].NumGC
	
	for _, snapshot := range recent {
		if snapshot.HeapAlloc < minHeap {
			minHeap = snapshot.HeapAlloc
		}
		if snapshot.HeapAlloc > maxHeap {
			maxHeap = snapshot.HeapAlloc
		}
		if snapshot.NumGC > gcCount {
			gcCount = snapshot.NumGC
		}
	}
	
	// If GC occurred but minimum heap size is still high
	if gcCount > recent[0].NumGC && (maxHeap-minHeap) > mld.leakThreshold {
		leak := MemoryLeak{
			DetectedAt:     time.Now(),
			Type:           "memory_not_freed",
			Description:    "Memory not being freed despite garbage collection",
			Severity:       "high",
			MemoryGrowth:   maxHeap - minHeap,
			Duration:       recent[len(recent)-1].Timestamp.Sub(recent[0].Timestamp),
			Recommendation: "Check for memory leaks, strong references preventing GC, or large objects not being released",
		}
		
		mld.leaks = append(mld.leaks, leak)
	}
}

// checkObjectAccumulation detects object accumulation
func (mld *MemoryLeakDetector) checkObjectAccumulation() {
	if len(mld.snapshots) < 10 {
		return
	}
	
	recent := mld.snapshots[len(mld.snapshots)-10:]
	
	objectGrowth := int64(recent[len(recent)-1].HeapObjects) - int64(recent[0].HeapObjects)
	
	// If objects are accumulating rapidly
	if objectGrowth > 10000 {
		leak := MemoryLeak{
			DetectedAt:     time.Now(),
			Type:           "object_accumulation",
			Description:    "Rapid accumulation of heap objects",
			Severity:       "medium",
			MemoryGrowth:   uint64(objectGrowth * 100), // Estimate
			Duration:       recent[len(recent)-1].Timestamp.Sub(recent[0].Timestamp),
			Recommendation: "Check for object creation in loops, event listeners not being removed, or caching without limits",
		}
		
		mld.leaks = append(mld.leaks, leak)
	}
}

// GetLeaks returns detected memory leaks
func (mld *MemoryLeakDetector) GetLeaks() []MemoryLeak {
	mld.mu.RLock()
	defer mld.mu.RUnlock()
	
	// Return copy of leaks
	leaks := make([]MemoryLeak, len(mld.leaks))
	copy(leaks, mld.leaks)
	return leaks
}

// GetMemoryTrend returns memory usage trend
func (mld *MemoryLeakDetector) GetMemoryTrend() string {
	mld.mu.RLock()
	defer mld.mu.RUnlock()
	
	if len(mld.snapshots) < 5 {
		return "insufficient_data"
	}
	
	recent := mld.snapshots[len(mld.snapshots)-5:]
	
	increasing := 0
	decreasing := 0
	
	for i := 1; i < len(recent); i++ {
		if recent[i].HeapAlloc > recent[i-1].HeapAlloc {
			increasing++
		} else if recent[i].HeapAlloc < recent[i-1].HeapAlloc {
			decreasing++
		}
	}
	
	if increasing > decreasing {
		return "increasing"
	} else if decreasing > increasing {
		return "decreasing"
	}
	return "stable"
}

// GetGCStats returns garbage collection statistics
func (mld *MemoryLeakDetector) GetGCStats() []GCStats {
	mld.mu.RLock()
	defer mld.mu.RUnlock()
	
	stats := make([]GCStats, len(mld.gcStats))
	copy(stats, mld.gcStats)
	return stats
}

// ForceGC forces garbage collection and measures impact
func (mld *MemoryLeakDetector) ForceGC() (uint64, time.Duration) {
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	
	start := time.Now()
	runtime.GC()
	duration := time.Since(start)
	
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	
	memoryFreed := before.HeapAlloc - after.HeapAlloc
	
	return memoryFreed, duration
}
