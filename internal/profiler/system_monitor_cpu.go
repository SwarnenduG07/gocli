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

// getCPUMetrics calculates detailed CPU metrics
func (sm *SystemMonitor) getCPUMetrics() (*CPUMetricsDetailed, error) {
	currentStats, err := sm.readCPUStats()
	if err != nil {
		return nil, err
	}
	
	currentTime := time.Now()
	
	// Calculate differences
	timeDelta := currentTime.Sub(sm.lastCPUTime).Seconds()
	if timeDelta == 0 {
		timeDelta = 1 // Prevent division by zero
	}
	
	userDelta := float64(currentStats.user - sm.lastCPUStats.user)
	niceDelta := float64(currentStats.nice - sm.lastCPUStats.nice)
	systemDelta := float64(currentStats.system - sm.lastCPUStats.system)
	idleDelta := float64(currentStats.idle - sm.lastCPUStats.idle)
	iowaitDelta := float64(currentStats.iowait - sm.lastCPUStats.iowait)
	irqDelta := float64(currentStats.irq - sm.lastCPUStats.irq)
	softirqDelta := float64(currentStats.softirq - sm.lastCPUStats.softirq)
	stealDelta := float64(currentStats.steal - sm.lastCPUStats.steal)
	guestDelta := float64(currentStats.guest - sm.lastCPUStats.guest)
	totalDelta := float64(currentStats.total - sm.lastCPUStats.total)
	
	// Calculate percentages
	var cpuMetrics CPUMetricsDetailed
	if totalDelta > 0 {
		cpuMetrics.UserTime = (userDelta + niceDelta) / totalDelta * 100
		cpuMetrics.SystemTime = systemDelta / totalDelta * 100
		cpuMetrics.IdleTime = idleDelta / totalDelta * 100
		cpuMetrics.IOWaitTime = iowaitDelta / totalDelta * 100
		cpuMetrics.IRQTime = irqDelta / totalDelta * 100
		cpuMetrics.SoftIRQTime = softirqDelta / totalDelta * 100
		cpuMetrics.StealTime = stealDelta / totalDelta * 100
		cpuMetrics.GuestTime = guestDelta / totalDelta * 100
		cpuMetrics.Usage = 100 - cpuMetrics.IdleTime
	}
	
	// Get additional CPU info
	cpuMetrics.Cores = runtime.NumCPU()
	cpuMetrics.Threads = runtime.GOMAXPROCS(0)
	cpuMetrics.Timestamp = currentTime
	
	// Get load average
	loadAvg, err := sm.getLoadAverage()
	if err == nil {
		cpuMetrics.LoadAverage = loadAvg
	}
	
	// Get CPU frequency (if available)
	frequency, err := sm.getCPUFrequency()
	if err == nil {
		cpuMetrics.Frequency = frequency
	}
	
	// Get CPU temperature (if available)
	temperature, err := sm.getCPUTemperature()
	if err == nil {
		cpuMetrics.Temperature = temperature
	}
	
	// Update last stats
	sm.lastCPUStats = currentStats
	sm.lastCPUTime = currentTime
	
	return &cpuMetrics, nil
}

// getLoadAverage reads system load average
func (sm *SystemMonitor) getLoadAverage() (LoadAvg, error) {
	file, err := os.Open("/proc/loadavg")
	if err != nil {
		return LoadAvg{}, err
	}
	defer file.Close()
	
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return LoadAvg{}, fmt.Errorf("failed to read load average")
	}
	
	fields := strings.Fields(scanner.Text())
	if len(fields) < 3 {
		return LoadAvg{}, fmt.Errorf("invalid load average format")
	}
	
	var loadAvg LoadAvg
	var err2 error
	
	if loadAvg.Load1, err2 = strconv.ParseFloat(fields[0], 64); err2 != nil {
		return LoadAvg{}, err2
	}
	if loadAvg.Load5, err2 = strconv.ParseFloat(fields[1], 64); err2 != nil {
		return LoadAvg{}, err2
	}
	if loadAvg.Load15, err2 = strconv.ParseFloat(fields[2], 64); err2 != nil {
		return LoadAvg{}, err2
	}
	
	return loadAvg, nil
}

// getCPUFrequency attempts to read CPU frequency
func (sm *SystemMonitor) getCPUFrequency() (float64, error) {
	// Try to read from /proc/cpuinfo
	file, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return 0, err
	}
	defer file.Close()
	
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "cpu MHz") {
			parts := strings.Split(line, ":")
			if len(parts) == 2 {
				freq, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
				if err == nil {
					return freq, nil
				}
			}
		}
	}
	
	// Try scaling frequency
	freqFile := "/sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq"
	if data, err := os.ReadFile(freqFile); err == nil {
		if freq, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64); err == nil {
			return freq / 1000, nil // Convert from kHz to MHz
		}
	}
	
	return 0, fmt.Errorf("CPU frequency not available")
}

// getCPUTemperature attempts to read CPU temperature
func (sm *SystemMonitor) getCPUTemperature() (float64, error) {
	// Common thermal zone paths
	thermalPaths := []string{
		"/sys/class/thermal/thermal_zone0/temp",
		"/sys/class/thermal/thermal_zone1/temp",
		"/sys/devices/platform/coretemp.0/hwmon/hwmon0/temp1_input",
		"/sys/devices/platform/coretemp.0/hwmon/hwmon1/temp1_input",
	}
	
	for _, path := range thermalPaths {
		if data, err := os.ReadFile(path); err == nil {
			if temp, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64); err == nil {
				// Temperature is usually in millidegrees Celsius
				return temp / 1000, nil
			}
		}
	}
	
	return 0, fmt.Errorf("CPU temperature not available")
}

// GetCPUUsageHistory returns CPU usage history
func (sm *SystemMonitor) GetCPUUsageHistory(duration time.Duration) []CPUMetricsDetailed {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	
	cutoff := time.Now().Add(-duration)
	var result []CPUMetricsDetailed
	
	for _, metrics := range sm.history {
		if metrics.Timestamp.After(cutoff) {
			result = append(result, metrics.CPU)
		}
	}
	
	return result
}

// GetAverageCPUUsage calculates average CPU usage over a duration
func (sm *SystemMonitor) GetAverageCPUUsage(duration time.Duration) float64 {
	history := sm.GetCPUUsageHistory(duration)
	if len(history) == 0 {
		return 0
	}
	
	var total float64
	for _, cpu := range history {
		total += cpu.Usage
	}
	
	return total / float64(len(history))
}

// GetPeakCPUUsage returns peak CPU usage over a duration
func (sm *SystemMonitor) GetPeakCPUUsage(duration time.Duration) float64 {
	history := sm.GetCPUUsageHistory(duration)
	if len(history) == 0 {
		return 0
	}
	
	var peak float64
	for _, cpu := range history {
		if cpu.Usage > peak {
			peak = cpu.Usage
		}
	}
	
	return peak
}

// GetCPUTrend analyzes CPU usage trend
func (sm *SystemMonitor) GetCPUTrend(duration time.Duration) string {
	history := sm.GetCPUUsageHistory(duration)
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
		firstQuarterAvg += history[i].Usage
	}
	firstQuarterAvg /= float64(quarterSize)
	
	// Calculate last quarter average
	start := len(history) - quarterSize
	for i := start; i < len(history); i++ {
		lastQuarterAvg += history[i].Usage
	}
	lastQuarterAvg /= float64(quarterSize)
	
	diff := lastQuarterAvg - firstQuarterAvg
	
	if diff > 5 {
		return "increasing"
	} else if diff < -5 {
		return "decreasing"
	} else {
		return "stable"
	}
}
