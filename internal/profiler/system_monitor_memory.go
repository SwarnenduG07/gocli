package profiler

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// getMemoryMetrics collects comprehensive memory metrics
func (sm *SystemMonitor) getMemoryMetrics() (*MemoryMetricsDetailed, error) {
	// Get system memory info
	systemMem, err := sm.getSystemMemoryInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get system memory: %w", err)
	}
	
	// Get Go runtime memory stats
	var runtimeStats runtime.MemStats
	runtime.ReadMemStats(&runtimeStats)
	
	// Get process memory info
	processMem, err := sm.getProcessMemoryInfo()
	if err != nil {
		// Don't fail completely if process memory is unavailable
		processMem = &processMemoryInfo{}
	}
	
	metrics := &MemoryMetricsDetailed{
		// System Memory
		TotalRAM:     systemMem.TotalRAM,
		AvailableRAM: systemMem.AvailableRAM,
		UsedRAM:      systemMem.UsedRAM,
		FreeRAM:      systemMem.FreeRAM,
		BuffersRAM:   systemMem.BuffersRAM,
		CachedRAM:    systemMem.CachedRAM,
		SharedRAM:    systemMem.SharedRAM,
		UsagePercent: float64(systemMem.UsedRAM) / float64(systemMem.TotalRAM) * 100,
		
		// Swap Memory
		TotalSwap:   systemMem.TotalSwap,
		UsedSwap:    systemMem.UsedSwap,
		FreeSwap:    systemMem.FreeSwap,
		SwapPercent: func() float64 {
			if systemMem.TotalSwap > 0 {
				return float64(systemMem.UsedSwap) / float64(systemMem.TotalSwap) * 100
			}
			return 0
		}(),
		
		// Go Runtime Memory
		HeapAlloc:     runtimeStats.HeapAlloc,
		HeapSys:       runtimeStats.HeapSys,
		HeapIdle:      runtimeStats.HeapIdle,
		HeapInuse:     runtimeStats.HeapInuse,
		HeapReleased:  runtimeStats.HeapReleased,
		HeapObjects:   runtimeStats.HeapObjects,
		StackInuse:    runtimeStats.StackInuse,
		StackSys:      runtimeStats.StackSys,
		MSpanInuse:    runtimeStats.MSpanInuse,
		MSpanSys:      runtimeStats.MSpanSys,
		MCacheInuse:   runtimeStats.MCacheInuse,
		MCacheSys:     runtimeStats.MCacheSys,
		BuckHashSys:   runtimeStats.BuckHashSys,
		GCSys:         runtimeStats.GCSys,
		OtherSys:      runtimeStats.OtherSys,
		NextGC:        runtimeStats.NextGC,
		LastGC:        time.Unix(0, int64(runtimeStats.LastGC)),
		NumGC:         runtimeStats.NumGC,
		NumForcedGC:   runtimeStats.NumForcedGC,
		GCCPUFraction: runtimeStats.GCCPUFraction,
		
		// Process Memory Pressure
		PageFaults:  processMem.PageFaults,
		MajorFaults: processMem.MajorFaults,
		MinorFaults: processMem.MinorFaults,
		
		Timestamp: time.Now(),
	}
	
	return metrics, nil
}

// systemMemoryInfo holds system memory information
type systemMemoryInfo struct {
	TotalRAM     uint64
	AvailableRAM uint64
	UsedRAM      uint64
	FreeRAM      uint64
	BuffersRAM   uint64
	CachedRAM    uint64
	SharedRAM    uint64
	TotalSwap    uint64
	UsedSwap     uint64
	FreeSwap     uint64
}

// processMemoryInfo holds process memory information
type processMemoryInfo struct {
	PageFaults  uint64
	MajorFaults uint64
	MinorFaults uint64
}

// getSystemMemoryInfo reads system memory information from /proc/meminfo
func (sm *SystemMonitor) getSystemMemoryInfo() (*systemMemoryInfo, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	memInfo := &systemMemoryInfo{}
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		
		key := strings.TrimSuffix(fields[0], ":")
		valueStr := fields[1]
		value, err := strconv.ParseUint(valueStr, 10, 64)
		if err != nil {
			continue
		}
		
		// Convert from kB to bytes
		value *= 1024
		
		switch key {
		case "MemTotal":
			memInfo.TotalRAM = value
		case "MemAvailable":
			memInfo.AvailableRAM = value
		case "MemFree":
			memInfo.FreeRAM = value
		case "Buffers":
			memInfo.BuffersRAM = value
		case "Cached":
			memInfo.CachedRAM = value
		case "Shmem":
			memInfo.SharedRAM = value
		case "SwapTotal":
			memInfo.TotalSwap = value
		case "SwapFree":
			memInfo.FreeSwap = value
		}
	}
	
	// Calculate used memory
	memInfo.UsedRAM = memInfo.TotalRAM - memInfo.AvailableRAM
	memInfo.UsedSwap = memInfo.TotalSwap - memInfo.FreeSwap
	
	return memInfo, scanner.Err()
}

// getProcessMemoryInfo reads process memory information from /proc/self/stat
func (sm *SystemMonitor) getProcessMemoryInfo() (*processMemoryInfo, error) {
	file, err := os.Open("/proc/self/stat")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return nil, fmt.Errorf("failed to read process stats")
	}
	
	fields := strings.Fields(scanner.Text())
	if len(fields) < 15 {
		return nil, fmt.Errorf("insufficient process stat fields")
	}
	
	processInfo := &processMemoryInfo{}
	
	// Minor faults (field 10)
	if minorFaults, err := strconv.ParseUint(fields[9], 10, 64); err == nil {
		processInfo.MinorFaults = minorFaults
	}
	
	// Major faults (field 12)
	if majorFaults, err := strconv.ParseUint(fields[11], 10, 64); err == nil {
		processInfo.MajorFaults = majorFaults
	}
	
	processInfo.PageFaults = processInfo.MinorFaults + processInfo.MajorFaults
	
	return processInfo, nil
}

// GetMemoryUsageHistory returns memory usage history
func (sm *SystemMonitor) GetMemoryUsageHistory(duration time.Duration) []MemoryMetricsDetailed {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	
	cutoff := time.Now().Add(-duration)
	var result []MemoryMetricsDetailed
	
	for _, metrics := range sm.history {
		if metrics.Timestamp.After(cutoff) {
			result = append(result, metrics.Memory)
		}
	}
	
	return result
}

// GetAverageMemoryUsage calculates average memory usage over a duration
func (sm *SystemMonitor) GetAverageMemoryUsage(duration time.Duration) float64 {
	history := sm.GetMemoryUsageHistory(duration)
	if len(history) == 0 {
		return 0
	}
	
	var total float64
	for _, mem := range history {
		total += mem.UsagePercent
	}
	
	return total / float64(len(history))
}

// GetPeakMemoryUsage returns peak memory usage over a duration
func (sm *SystemMonitor) GetPeakMemoryUsage(duration time.Duration) (float64, uint64) {
	history := sm.GetMemoryUsageHistory(duration)
	if len(history) == 0 {
		return 0, 0
	}
	
	var peakPercent float64
	var peakBytes uint64
	
	for _, mem := range history {
		if mem.UsagePercent > peakPercent {
			peakPercent = mem.UsagePercent
		}
		if mem.UsedRAM > peakBytes {
			peakBytes = mem.UsedRAM
		}
	}
	
	return peakPercent, peakBytes
}

// GetMemoryTrend analyzes memory usage trend
func (sm *SystemMonitor) GetMemoryTrend(duration time.Duration) string {
	history := sm.GetMemoryUsageHistory(duration)
	if len(history) < 2 {
		return "insufficient_data"
	}
	
	// Simple trend analysis: compare first and last quarters
	quarterSize := len(history) / 4
	if quarterSize == 0 {
		quarterSize = 1
	}
	
	var firstQuarterAvg, lastQuarterAvg float64
	
	// Calculate first quarter average
	for i := 0; i < quarterSize; i++ {
		firstQuarterAvg += history[i].UsagePercent
	}
	firstQuarterAvg /= float64(quarterSize)
	
	// Calculate last quarter average
	start := len(history) - quarterSize
	for i := start; i < len(history); i++ {
		lastQuarterAvg += history[i].UsagePercent
	}
	lastQuarterAvg /= float64(quarterSize)
	
	diff := lastQuarterAvg - firstQuarterAvg
	
	if diff > 2 {
		return "increasing"
	} else if diff < -2 {
		return "decreasing"
	} else {
		return "stable"
	}
}

// GetGCPressure analyzes garbage collection pressure
func (sm *SystemMonitor) GetGCPressure() string {
	current, err := sm.GetCurrentMetrics()
	if err != nil {
		return "unknown"
	}
	
	gcFraction := current.Memory.GCCPUFraction
	
	if gcFraction > 0.25 {
		return "very_high"
	} else if gcFraction > 0.15 {
		return "high"
	} else if gcFraction > 0.05 {
		return "moderate"
	} else {
		return "low"
	}
}

// GetMemoryEfficiency calculates memory efficiency metrics
func (sm *SystemMonitor) GetMemoryEfficiency() map[string]float64 {
	current, err := sm.GetCurrentMetrics()
	if err != nil {
		return nil
	}
	
	mem := current.Memory
	
	efficiency := make(map[string]float64)
	
	// Heap efficiency (allocated vs system)
	if mem.HeapSys > 0 {
		efficiency["heap_efficiency"] = float64(mem.HeapInuse) / float64(mem.HeapSys) * 100
	}
	
	// Stack efficiency
	if mem.StackSys > 0 {
		efficiency["stack_efficiency"] = float64(mem.StackInuse) / float64(mem.StackSys) * 100
	}
	
	// Overall Go memory efficiency
	totalGoSys := mem.HeapSys + mem.StackSys + mem.MSpanSys + mem.MCacheSys + mem.BuckHashSys + mem.GCSys + mem.OtherSys
	totalGoInuse := mem.HeapInuse + mem.StackInuse + mem.MSpanInuse + mem.MCacheInuse
	
	if totalGoSys > 0 {
		efficiency["go_memory_efficiency"] = float64(totalGoInuse) / float64(totalGoSys) * 100
	}
	
	// System memory utilization
	efficiency["system_memory_utilization"] = mem.UsagePercent
	
	return efficiency
}

// DetectMemoryLeaks performs basic memory leak detection
func (sm *SystemMonitor) DetectMemoryLeaks(duration time.Duration) []string {
	history := sm.GetMemoryUsageHistory(duration)
	if len(history) < 10 {
		return []string{"insufficient_data_for_leak_detection"}
	}
	
	var warnings []string
	
	// Check for consistent memory growth
	trend := sm.GetMemoryTrend(duration)
	if trend == "increasing" {
		// Check if growth is significant
		first := history[0]
		last := history[len(history)-1]
		
		growthPercent := (float64(last.HeapAlloc) - float64(first.HeapAlloc)) / float64(first.HeapAlloc) * 100
		
		if growthPercent > 50 {
			warnings = append(warnings, fmt.Sprintf("significant_heap_growth_detected: %.1f%% increase", growthPercent))
		}
		
		// Check system memory growth
		sysGrowthPercent := (last.UsagePercent - first.UsagePercent)
		if sysGrowthPercent > 10 {
			warnings = append(warnings, fmt.Sprintf("system_memory_growth_detected: %.1f%% increase", sysGrowthPercent))
		}
	}
	
	// Check GC frequency
	current := history[len(history)-1]
	if len(history) > 1 {
		previous := history[0]
		gcIncrease := current.NumGC - previous.NumGC
		timeSpan := current.Timestamp.Sub(previous.Timestamp).Minutes()
		
		if timeSpan > 0 {
			gcRate := float64(gcIncrease) / timeSpan
			if gcRate > 10 { // More than 10 GCs per minute
				warnings = append(warnings, fmt.Sprintf("high_gc_frequency: %.1f GCs/minute", gcRate))
			}
		}
	}
	
	// Check for high GC CPU usage
	if current.GCCPUFraction > 0.2 {
		warnings = append(warnings, fmt.Sprintf("high_gc_cpu_usage: %.1f%%", current.GCCPUFraction*100))
	}
	
	return warnings
}
