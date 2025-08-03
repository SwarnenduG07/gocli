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

// getProcessMetrics collects process-specific metrics
func (sm *SystemMonitor) getProcessMetrics() (*ProcessMetrics, error) {
	pid := os.Getpid()
	
	// Read process status
	statusInfo, err := sm.readProcessStatus(pid)
	if err != nil {
		return nil, fmt.Errorf("failed to read process status: %w", err)
	}
	
	// Read process stat
	statInfo, err := sm.readProcessStat(pid)
	if err != nil {
		return nil, fmt.Errorf("failed to read process stat: %w", err)
	}
	
	// Calculate uptime
	uptime := time.Since(sm.processStartTime)
	
	metrics := &ProcessMetrics{
		PID:            pid,
		PPID:           statusInfo.PPID,
		Threads:        statusInfo.Threads,
		FDs:            statusInfo.FDs,
		VirtualMemory:  statusInfo.VirtualMemory,
		ResidentMemory: statusInfo.ResidentMemory,
		CPUPercent:     statInfo.CPUPercent,
		MemoryPercent:  statInfo.MemoryPercent,
		StartTime:      sm.processStartTime,
		Uptime:         uptime,
	}
	
	return metrics, nil
}

// processStatusInfo holds information from /proc/pid/status
type processStatusInfo struct {
	PPID           int
	Threads        int
	FDs            int
	VirtualMemory  uint64
	ResidentMemory uint64
}

// processStatInfo holds information from /proc/pid/stat
type processStatInfo struct {
	CPUPercent    float64
	MemoryPercent float64
}

// readProcessStatus reads process information from /proc/pid/status
func (sm *SystemMonitor) readProcessStatus(pid int) (*processStatusInfo, error) {
	filename := fmt.Sprintf("/proc/%d/status", pid)
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	info := &processStatusInfo{}
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		
		key := strings.TrimSuffix(fields[0], ":")
		
		switch key {
		case "PPid":
			if ppid, err := strconv.Atoi(fields[1]); err == nil {
				info.PPID = ppid
			}
		case "Threads":
			if threads, err := strconv.Atoi(fields[1]); err == nil {
				info.Threads = threads
			}
		case "FDSize":
			if fds, err := strconv.Atoi(fields[1]); err == nil {
				info.FDs = fds
			}
		case "VmSize":
			if len(fields) >= 2 {
				if vmSize, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
					info.VirtualMemory = vmSize * 1024 // Convert from kB to bytes
				}
			}
		case "VmRSS":
			if len(fields) >= 2 {
				if vmRSS, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
					info.ResidentMemory = vmRSS * 1024 // Convert from kB to bytes
				}
			}
		}
	}
	
	return info, scanner.Err()
}

// readProcessStat reads process statistics from /proc/pid/stat
func (sm *SystemMonitor) readProcessStat(pid int) (*processStatInfo, error) {
	filename := fmt.Sprintf("/proc/%d/stat", pid)
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return nil, fmt.Errorf("failed to read process stat")
	}
	
	fields := strings.Fields(scanner.Text())
	if len(fields) < 24 {
		return nil, fmt.Errorf("insufficient process stat fields")
	}
	
	info := &processStatInfo{}
	
	// For now, we'll use simplified CPU and memory calculations
	// In a real implementation, you'd want to track these over time
	// and calculate proper percentages
	
	// CPU time fields (user time + system time)
	if utime, err := strconv.ParseUint(fields[13], 10, 64); err == nil {
		if stime, err := strconv.ParseUint(fields[14], 10, 64); err == nil {
			// This is a simplified calculation
			// Real CPU percentage would require tracking over time
			totalTime := utime + stime
			info.CPUPercent = float64(totalTime) / 100.0 // Simplified
		}
	}
	
	// Memory percentage (simplified)
	if rss, err := strconv.ParseUint(fields[23], 10, 64); err == nil {
		// Get total system memory
		if systemMem, err := sm.getSystemMemoryInfo(); err == nil {
			if systemMem.TotalRAM > 0 {
				info.MemoryPercent = float64(rss*4096) / float64(systemMem.TotalRAM) * 100 // RSS is in pages
			}
		}
	}
	
	return info, nil
}

// getSystemInfo collects system information
func (sm *SystemMonitor) getSystemInfo() (*SystemInfo, error) {
	info := &SystemInfo{
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
	}
	
	// Get hostname
	if hostname, err := os.Hostname(); err == nil {
		info.Hostname = hostname
	}
	
	// Get kernel version
	if kernelVersion, err := sm.getKernelVersion(); err == nil {
		info.KernelVersion = kernelVersion
	}
	
	// Get system uptime
	if uptime, err := sm.getSystemUptime(); err == nil {
		info.Uptime = uptime
	}
	
	return info, nil
}

// getKernelVersion reads kernel version from /proc/version
func (sm *SystemMonitor) getKernelVersion() (string, error) {
	data, err := os.ReadFile("/proc/version")
	if err != nil {
		return "", err
	}
	
	version := strings.TrimSpace(string(data))
	// Extract just the version number
	fields := strings.Fields(version)
	if len(fields) >= 3 {
		return fields[2], nil
	}
	
	return version, nil
}

// getSystemUptime reads system uptime from /proc/uptime
func (sm *SystemMonitor) getSystemUptime() (time.Duration, error) {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, err
	}
	
	fields := strings.Fields(strings.TrimSpace(string(data)))
	if len(fields) == 0 {
		return 0, fmt.Errorf("invalid uptime format")
	}
	
	uptimeSeconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, err
	}
	
	return time.Duration(uptimeSeconds * float64(time.Second)), nil
}

// GetProcessHistory returns process metrics history
func (sm *SystemMonitor) GetProcessHistory(duration time.Duration) []ProcessMetrics {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	
	cutoff := time.Now().Add(-duration)
	var result []ProcessMetrics
	
	for _, metrics := range sm.history {
		if metrics.Timestamp.After(cutoff) {
			result = append(result, metrics.Process)
		}
	}
	
	return result
}

// GetResourceUtilization returns current resource utilization summary
func (sm *SystemMonitor) GetResourceUtilization() map[string]interface{} {
	current, err := sm.GetCurrentMetrics()
	if err != nil {
		return nil
	}
	
	utilization := make(map[string]interface{})
	
	// CPU utilization
	utilization["cpu"] = map[string]interface{}{
		"usage_percent":    current.CPU.Usage,
		"user_percent":     current.CPU.UserTime,
		"system_percent":   current.CPU.SystemTime,
		"iowait_percent":   current.CPU.IOWaitTime,
		"load_1min":        current.CPU.LoadAverage.Load1,
		"load_5min":        current.CPU.LoadAverage.Load5,
		"load_15min":       current.CPU.LoadAverage.Load15,
		"cores":            current.CPU.Cores,
		"threads":          current.CPU.Threads,
	}
	
	// Memory utilization
	utilization["memory"] = map[string]interface{}{
		"system_usage_percent": current.Memory.UsagePercent,
		"system_used_bytes":    current.Memory.UsedRAM,
		"system_total_bytes":   current.Memory.TotalRAM,
		"system_available_bytes": current.Memory.AvailableRAM,
		"swap_usage_percent":   current.Memory.SwapPercent,
		"heap_alloc_bytes":     current.Memory.HeapAlloc,
		"heap_sys_bytes":       current.Memory.HeapSys,
		"heap_objects":         current.Memory.HeapObjects,
		"gc_cpu_fraction":      current.Memory.GCCPUFraction,
		"num_gc":               current.Memory.NumGC,
	}
	
	// Process utilization
	utilization["process"] = map[string]interface{}{
		"pid":                current.Process.PID,
		"threads":            current.Process.Threads,
		"file_descriptors":   current.Process.FDs,
		"virtual_memory_bytes": current.Process.VirtualMemory,
		"resident_memory_bytes": current.Process.ResidentMemory,
		"cpu_percent":        current.Process.CPUPercent,
		"memory_percent":     current.Process.MemoryPercent,
		"uptime_seconds":     current.Process.Uptime.Seconds(),
	}
	
	// System info
	utilization["system"] = map[string]interface{}{
		"os":             current.System.OS,
		"architecture":   current.System.Architecture,
		"hostname":       current.System.Hostname,
		"kernel_version": current.System.KernelVersion,
		"uptime_seconds": current.System.Uptime.Seconds(),
	}
	
	return utilization
}

// GetPerformanceAlerts checks for performance issues and returns alerts
func (sm *SystemMonitor) GetPerformanceAlerts() []string {
	current, err := sm.GetCurrentMetrics()
	if err != nil {
		return []string{"failed_to_get_current_metrics"}
	}
	
	var alerts []string
	
	// CPU alerts
	if current.CPU.Usage > 90 {
		alerts = append(alerts, fmt.Sprintf("high_cpu_usage: %.1f%%", current.CPU.Usage))
	}
	
	if current.CPU.LoadAverage.Load1 > float64(current.CPU.Cores)*2 {
		alerts = append(alerts, fmt.Sprintf("high_load_average: %.2f (cores: %d)", current.CPU.LoadAverage.Load1, current.CPU.Cores))
	}
	
	if current.CPU.IOWaitTime > 20 {
		alerts = append(alerts, fmt.Sprintf("high_iowait: %.1f%%", current.CPU.IOWaitTime))
	}
	
	// Memory alerts
	if current.Memory.UsagePercent > 90 {
		alerts = append(alerts, fmt.Sprintf("high_memory_usage: %.1f%%", current.Memory.UsagePercent))
	}
	
	if current.Memory.SwapPercent > 50 {
		alerts = append(alerts, fmt.Sprintf("high_swap_usage: %.1f%%", current.Memory.SwapPercent))
	}
	
	if current.Memory.GCCPUFraction > 0.25 {
		alerts = append(alerts, fmt.Sprintf("high_gc_pressure: %.1f%%", current.Memory.GCCPUFraction*100))
	}
	
	// Process alerts
	if current.Process.FDs > 1000 {
		alerts = append(alerts, fmt.Sprintf("high_file_descriptor_usage: %d", current.Process.FDs))
	}
	
	if current.Process.Threads > 100 {
		alerts = append(alerts, fmt.Sprintf("high_thread_count: %d", current.Process.Threads))
	}
	
	return alerts
}
