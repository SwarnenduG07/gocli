package profiler

import (
	"runtime"
	"sync"
	"time"
)

// LoopProfiler handles profiling of individual loops
type LoopProfiler struct {
	profiler      *PerformanceProfiler
	identifier    string
	startTime     time.Time
	iterations    int64
	totalTime     time.Duration
	minIterTime   time.Duration
	maxIterTime   time.Duration
	memoryStart   uint64
	memoryTotal   int64
	mu            sync.Mutex
	isActive      bool
}

// IterationProfiler handles profiling of individual loop iterations
type IterationProfiler struct {
	loopProfiler *LoopProfiler
	startTime    time.Time
	memoryStart  uint64
}

// StartIteration begins profiling a single loop iteration
func (lp *LoopProfiler) StartIteration() *IterationProfiler {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	
	return &IterationProfiler{
		loopProfiler: lp,
		startTime:    time.Now(),
		memoryStart:  memStats.HeapAlloc,
	}
}

// EndIteration completes profiling of a single loop iteration
func (ip *IterationProfiler) EndIteration() {
	duration := time.Since(ip.startTime)
	
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	memoryDelta := int64(memStats.HeapAlloc) - int64(ip.memoryStart)
	
	ip.loopProfiler.recordIteration(duration, memoryDelta)
}

// recordIteration records metrics for a single iteration
func (lp *LoopProfiler) recordIteration(duration time.Duration, memoryDelta int64) {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	
	lp.iterations++
	lp.totalTime += duration
	lp.memoryTotal += memoryDelta
	
	// Update min/max times
	if lp.iterations == 1 || duration < lp.minIterTime {
		lp.minIterTime = duration
	}
	if duration > lp.maxIterTime {
		lp.maxIterTime = duration
	}
	
	// Update the main profiler's loop metrics
	lp.updateMainProfiler()
}

// updateMainProfiler updates the main profiler with current loop metrics
func (lp *LoopProfiler) updateMainProfiler() {
	lp.profiler.mu.Lock()
	defer lp.profiler.mu.Unlock()
	
	avgIterTime := time.Duration(int64(lp.totalTime) / lp.iterations)
	avgMemoryPerIter := lp.memoryTotal / lp.iterations
	
	lp.profiler.loops[lp.identifier] = &LoopMetrics{
		Identifier:      lp.identifier,
		TotalIterations: lp.iterations,
		AverageIterTime: avgIterTime,
		TotalTime:       lp.totalTime,
		MaxIterTime:     lp.maxIterTime,
		MinIterTime:     lp.minIterTime,
		MemoryPerIter:   avgMemoryPerIter,
		LastUpdated:     time.Now(),
	}
}

// Complete finalizes the loop profiling
func (lp *LoopProfiler) Complete() *LoopMetrics {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	
	if !lp.isActive {
		return nil
	}
	
	lp.isActive = false
	lp.updateMainProfiler()
	
	// Return final metrics
	avgIterTime := time.Duration(0)
	avgMemoryPerIter := int64(0)
	
	if lp.iterations > 0 {
		avgIterTime = time.Duration(int64(lp.totalTime) / lp.iterations)
		avgMemoryPerIter = lp.memoryTotal / lp.iterations
	}
	
	return &LoopMetrics{
		Identifier:      lp.identifier,
		TotalIterations: lp.iterations,
		AverageIterTime: avgIterTime,
		TotalTime:       lp.totalTime,
		MaxIterTime:     lp.maxIterTime,
		MinIterTime:     lp.minIterTime,
		MemoryPerIter:   avgMemoryPerIter,
		LastUpdated:     time.Now(),
	}
}

// GetCurrentMetrics returns current loop metrics without finalizing
func (lp *LoopProfiler) GetCurrentMetrics() *LoopMetrics {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	
	avgIterTime := time.Duration(0)
	avgMemoryPerIter := int64(0)
	
	if lp.iterations > 0 {
		avgIterTime = time.Duration(int64(lp.totalTime) / lp.iterations)
		avgMemoryPerIter = lp.memoryTotal / lp.iterations
	}
	
	return &LoopMetrics{
		Identifier:      lp.identifier,
		TotalIterations: lp.iterations,
		AverageIterTime: avgIterTime,
		TotalTime:       lp.totalTime,
		MaxIterTime:     lp.maxIterTime,
		MinIterTime:     lp.minIterTime,
		MemoryPerIter:   avgMemoryPerIter,
		LastUpdated:     time.Now(),
	}
}

// ProfileLoop is a convenience function to profile an entire loop
func (p *PerformanceProfiler) ProfileLoop(identifier string, loopFunc func(iteration int64) bool) *LoopMetrics {
	loopProfiler := p.StartLoopProfiling(identifier)
	loopProfiler.isActive = true
	
	var iteration int64 = 0
	for {
		iterProfiler := loopProfiler.StartIteration()
		
		// Execute the loop body
		shouldContinue := loopFunc(iteration)
		
		iterProfiler.EndIteration()
		iteration++
		
		if !shouldContinue {
			break
		}
	}
	
	return loopProfiler.Complete()
}

// ProfileLoopWithCondition profiles a loop with a custom condition function
func (p *PerformanceProfiler) ProfileLoopWithCondition(identifier string, condition func() bool, body func()) *LoopMetrics {
	loopProfiler := p.StartLoopProfiling(identifier)
	loopProfiler.isActive = true
	
	for condition() {
		iterProfiler := loopProfiler.StartIteration()
		body()
		iterProfiler.EndIteration()
	}
	
	return loopProfiler.Complete()
}

// ProfileForLoop profiles a traditional for loop
func (p *PerformanceProfiler) ProfileForLoop(identifier string, start, end int, step int, body func(i int)) *LoopMetrics {
	loopProfiler := p.StartLoopProfiling(identifier)
	loopProfiler.isActive = true
	
	for i := start; i < end; i += step {
		iterProfiler := loopProfiler.StartIteration()
		body(i)
		iterProfiler.EndIteration()
	}
	
	return loopProfiler.Complete()
}

// ProfileSliceIteration profiles iteration over a slice
func (p *PerformanceProfiler) ProfileSliceIteration(identifier string, slice []interface{}, body func(index int, item interface{})) *LoopMetrics {
	loopProfiler := p.StartLoopProfiling(identifier)
	loopProfiler.isActive = true
	
	for i, item := range slice {
		iterProfiler := loopProfiler.StartIteration()
		body(i, item)
		iterProfiler.EndIteration()
	}
	
	return loopProfiler.Complete()
}

// ProfileMapIteration profiles iteration over a map
func (p *PerformanceProfiler) ProfileMapIteration(identifier string, m map[interface{}]interface{}, body func(key, value interface{})) *LoopMetrics {
	loopProfiler := p.StartLoopProfiling(identifier)
	loopProfiler.isActive = true
	
	for key, value := range m {
		iterProfiler := loopProfiler.StartIteration()
		body(key, value)
		iterProfiler.EndIteration()
	}
	
	return loopProfiler.Complete()
}
