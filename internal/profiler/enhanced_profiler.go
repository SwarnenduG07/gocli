package profiler

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// EnhancedPerformanceProfiler combines the original profiler with system monitoring
type EnhancedPerformanceProfiler struct {
	*PerformanceProfiler
	systemMonitor *SystemMonitor
	isRunning     bool
	ctx           context.Context
	cancel        context.CancelFunc
	mu            sync.RWMutex
}

// NewEnhancedPerformanceProfiler creates a new enhanced profiler
func NewEnhancedPerformanceProfiler() *EnhancedPerformanceProfiler {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &EnhancedPerformanceProfiler{
		PerformanceProfiler: NewPerformanceProfiler(),
		systemMonitor:       NewSystemMonitor(),
		ctx:                 ctx,
		cancel:              cancel,
	}
}

// Start begins enhanced profiling with system monitoring
func (epp *EnhancedPerformanceProfiler) Start() error {
	epp.mu.Lock()
	defer epp.mu.Unlock()
	
	if epp.isRunning {
		return nil
	}
	
	// Start the original profiler
	epp.PerformanceProfiler.Start()
	
	// Start system monitoring
	if err := epp.systemMonitor.Start(); err != nil {
		epp.PerformanceProfiler.Stop()
		return fmt.Errorf("failed to start system monitor: %w", err)
	}
	
	epp.isRunning = true
	
	// Set up real-time callbacks
	epp.setupCallbacks()
	
	return nil
}

// Stop stops enhanced profiling
func (epp *EnhancedPerformanceProfiler) Stop() {
	epp.mu.Lock()
	defer epp.mu.Unlock()
	
	if !epp.isRunning {
		return
	}
	
	epp.isRunning = false
	epp.PerformanceProfiler.Stop()
	epp.systemMonitor.Stop()
	epp.cancel()
}

// setupCallbacks sets up real-time monitoring callbacks
func (epp *EnhancedPerformanceProfiler) setupCallbacks() {
	// Set up system monitor callback
	epp.systemMonitor.SetUpdateCallback(func(metrics *SystemMetrics) {
		// You can add custom logic here for real-time alerts
		alerts := epp.systemMonitor.GetPerformanceAlerts()
		if len(alerts) > 0 {
			// Log or handle alerts
			for _, alert := range alerts {
				fmt.Printf("⚠️  Performance Alert: %s\n", alert)
			}
		}
	})
}

// GetComprehensiveReport generates a comprehensive performance report
func (epp *EnhancedPerformanceProfiler) GetComprehensiveReport() (*ComprehensiveReport, error) {
	// Get original performance report
	perfReport := epp.PerformanceProfiler.GenerateReport()
	
	// Get current system metrics
	systemMetrics, err := epp.systemMonitor.GetCurrentMetrics()
	if err != nil {
		return nil, fmt.Errorf("failed to get system metrics: %w", err)
	}
	
	// Get system history
	systemHistory := epp.systemMonitor.GetHistory()
	
	// Get resource utilization
	resourceUtil := epp.systemMonitor.GetResourceUtilization()
	
	// Get performance alerts
	alerts := epp.systemMonitor.GetPerformanceAlerts()
	
	// Get memory leak warnings
	memoryLeakWarnings := epp.systemMonitor.DetectMemoryLeaks(10 * time.Minute)
	
	// Generate comprehensive recommendations
	recommendations := epp.generateComprehensiveRecommendations(perfReport, systemMetrics)
	
	return &ComprehensiveReport{
		PerformanceReport:    perfReport,
		SystemMetrics:        systemMetrics,
		SystemHistory:        systemHistory,
		ResourceUtilization:  resourceUtil,
		PerformanceAlerts:    alerts,
		MemoryLeakWarnings:   memoryLeakWarnings,
		Recommendations:      recommendations,
		GeneratedAt:          time.Now(),
	}, nil
}

// ComprehensiveReport contains all performance and system data
type ComprehensiveReport struct {
	PerformanceReport   *PerformanceReport    `json:"performance_report"`
	SystemMetrics       *SystemMetrics        `json:"system_metrics"`
	SystemHistory       []SystemMetrics       `json:"system_history"`
	ResourceUtilization map[string]interface{} `json:"resource_utilization"`
	PerformanceAlerts   []string              `json:"performance_alerts"`
	MemoryLeakWarnings  []string              `json:"memory_leak_warnings"`
	Recommendations     []Recommendation      `json:"recommendations"`
	GeneratedAt         time.Time             `json:"generated_at"`
}

// Recommendation represents a performance recommendation
type Recommendation struct {
	Category    string `json:"category"`
	Priority    string `json:"priority"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Action      string `json:"action"`
	Impact      string `json:"impact"`
}

// generateComprehensiveRecommendations generates detailed recommendations
func (epp *EnhancedPerformanceProfiler) generateComprehensiveRecommendations(
	perfReport *PerformanceReport,
	systemMetrics *SystemMetrics,
) []Recommendation {
	var recommendations []Recommendation
	
	// CPU recommendations
	if systemMetrics.CPU.Usage > 80 {
		recommendations = append(recommendations, Recommendation{
			Category:    "CPU",
			Priority:    "HIGH",
			Title:       "High CPU Usage Detected",
			Description: fmt.Sprintf("CPU usage is at %.1f%%, which may impact performance", systemMetrics.CPU.Usage),
			Action:      "Consider optimizing CPU-intensive operations or scaling resources",
			Impact:      "Reduced response times and potential system instability",
		})
	}
	
	if systemMetrics.CPU.LoadAverage.Load1 > float64(systemMetrics.CPU.Cores)*1.5 {
		recommendations = append(recommendations, Recommendation{
			Category:    "CPU",
			Priority:    "MEDIUM",
			Title:       "High Load Average",
			Description: fmt.Sprintf("1-minute load average (%.2f) exceeds 1.5x CPU cores (%d)", 
				systemMetrics.CPU.LoadAverage.Load1, systemMetrics.CPU.Cores),
			Action:      "Investigate processes causing high load and consider load balancing",
			Impact:      "Increased response times and potential queuing delays",
		})
	}
	
	// Memory recommendations
	if systemMetrics.Memory.UsagePercent > 85 {
		recommendations = append(recommendations, Recommendation{
			Category:    "Memory",
			Priority:    "HIGH",
			Title:       "High Memory Usage",
			Description: fmt.Sprintf("System memory usage is at %.1f%%", systemMetrics.Memory.UsagePercent),
			Action:      "Consider increasing available memory or optimizing memory usage",
			Impact:      "Risk of out-of-memory errors and performance degradation",
		})
	}
	
	if systemMetrics.Memory.GCCPUFraction > 0.15 {
		recommendations = append(recommendations, Recommendation{
			Category:    "Memory",
			Priority:    "MEDIUM",
			Title:       "High Garbage Collection Overhead",
			Description: fmt.Sprintf("GC is consuming %.1f%% of CPU time", systemMetrics.Memory.GCCPUFraction*100),
			Action:      "Optimize memory allocation patterns and reduce object creation",
			Impact:      "Reduced application performance due to GC pauses",
		})
	}
	
	// Function-level recommendations
	for name, metrics := range perfReport.Functions {
		if metrics.AverageTime > 500*time.Millisecond {
			recommendations = append(recommendations, Recommendation{
				Category:    "Performance",
				Priority:    "HIGH",
				Title:       fmt.Sprintf("Slow Function: %s", name),
				Description: fmt.Sprintf("Function has average execution time of %v", metrics.AverageTime),
				Action:      "Profile and optimize this function's implementation",
				Impact:      "Significant impact on overall application performance",
			})
		}
		
		if metrics.MemoryDelta > 10*1024*1024 { // 10MB
			recommendations = append(recommendations, Recommendation{
				Category:    "Memory",
				Priority:    "MEDIUM",
				Title:       fmt.Sprintf("High Memory Allocation: %s", name),
				Description: fmt.Sprintf("Function allocates %s per call", formatBytes(uint64(metrics.MemoryDelta))),
				Action:      "Review memory allocation patterns and consider object pooling",
				Impact:      "Increased GC pressure and memory usage",
			})
		}
	}
	
	// Process recommendations
	if systemMetrics.Process.FDs > 500 {
		recommendations = append(recommendations, Recommendation{
			Category:    "Resources",
			Priority:    "MEDIUM",
			Title:       "High File Descriptor Usage",
			Description: fmt.Sprintf("Process is using %d file descriptors", systemMetrics.Process.FDs),
			Action:      "Review file and network connection management",
			Impact:      "Risk of hitting file descriptor limits",
		})
	}
	
	if systemMetrics.Process.Threads > 50 {
		recommendations = append(recommendations, Recommendation{
			Category:    "Resources",
			Priority:    "LOW",
			Title:       "High Thread Count",
			Description: fmt.Sprintf("Process is using %d threads", systemMetrics.Process.Threads),
			Action:      "Consider using goroutine pools or reducing concurrent operations",
			Impact:      "Increased context switching overhead",
		})
	}
	
	return recommendations
}

// GetRealTimeMetrics returns current real-time metrics
func (epp *EnhancedPerformanceProfiler) GetRealTimeMetrics() (*RealTimeMetrics, error) {
	systemMetrics, err := epp.systemMonitor.GetCurrentMetrics()
	if err != nil {
		return nil, err
	}
	
	perfSnapshot := epp.PerformanceProfiler.GetCurrentSnapshot()
	
	return &RealTimeMetrics{
		Timestamp:     time.Now(),
		CPU:           systemMetrics.CPU,
		Memory:        systemMetrics.Memory,
		Process:       systemMetrics.Process,
		Functions:     perfSnapshot.Functions,
		Loops:         perfSnapshot.Loops,
		ActiveThreads: perfSnapshot.ActiveThreads,
		TotalRuntime:  perfSnapshot.TotalRuntime,
	}, nil
}

// RealTimeMetrics represents current real-time performance metrics
type RealTimeMetrics struct {
	Timestamp     time.Time                   `json:"timestamp"`
	CPU           CPUMetricsDetailed          `json:"cpu"`
	Memory        MemoryMetricsDetailed       `json:"memory"`
	Process       ProcessMetrics              `json:"process"`
	Functions     map[string]*FunctionMetrics `json:"functions"`
	Loops         map[string]*LoopMetrics     `json:"loops"`
	ActiveThreads int                         `json:"active_threads"`
	TotalRuntime  time.Duration               `json:"total_runtime"`
}

// GetPerformanceSummary returns a concise performance summary
func (epp *EnhancedPerformanceProfiler) GetPerformanceSummary() (*PerformanceSummary, error) {
	realTimeMetrics, err := epp.GetRealTimeMetrics()
	if err != nil {
		return nil, err
	}
	
	// Calculate averages over the last 5 minutes
	avgCPU := epp.systemMonitor.GetAverageCPUUsage(5 * time.Minute)
	avgMemory := epp.systemMonitor.GetAverageMemoryUsage(5 * time.Minute)
	peakCPU := epp.systemMonitor.GetPeakCPUUsage(5 * time.Minute)
	peakMemoryPercent, peakMemoryBytes := epp.systemMonitor.GetPeakMemoryUsage(5 * time.Minute)
	
	// Get trends
	cpuTrend := epp.systemMonitor.GetCPUTrend(5 * time.Minute)
	memoryTrend := epp.systemMonitor.GetMemoryTrend(5 * time.Minute)
	
	// Count function calls
	totalFunctionCalls := int64(0)
	slowFunctions := 0
	for _, fn := range realTimeMetrics.Functions {
		totalFunctionCalls += fn.CallCount
		if fn.AverageTime > 100*time.Millisecond {
			slowFunctions++
		}
	}
	
	return &PerformanceSummary{
		Timestamp:         time.Now(),
		CPUUsageCurrent:   realTimeMetrics.CPU.Usage,
		CPUUsageAverage:   avgCPU,
		CPUUsagePeak:      peakCPU,
		CPUTrend:          cpuTrend,
		MemoryUsageCurrent: realTimeMetrics.Memory.UsagePercent,
		MemoryUsageAverage: avgMemory,
		MemoryUsagePeak:   peakMemoryPercent,
		MemoryPeakBytes:   peakMemoryBytes,
		MemoryTrend:       memoryTrend,
		FunctionsCalled:   totalFunctionCalls,
		SlowFunctions:     slowFunctions,
		ActiveThreads:     realTimeMetrics.ActiveThreads,
		TotalRuntime:      realTimeMetrics.TotalRuntime,
		LoadAverage:       realTimeMetrics.CPU.LoadAverage,
		GCPressure:        epp.systemMonitor.GetGCPressure(),
	}, nil
}

// PerformanceSummary provides a concise overview of performance
type PerformanceSummary struct {
	Timestamp          time.Time   `json:"timestamp"`
	CPUUsageCurrent    float64     `json:"cpu_usage_current"`
	CPUUsageAverage    float64     `json:"cpu_usage_average"`
	CPUUsagePeak       float64     `json:"cpu_usage_peak"`
	CPUTrend           string      `json:"cpu_trend"`
	MemoryUsageCurrent float64     `json:"memory_usage_current"`
	MemoryUsageAverage float64     `json:"memory_usage_average"`
	MemoryUsagePeak    float64     `json:"memory_usage_peak"`
	MemoryPeakBytes    uint64      `json:"memory_peak_bytes"`
	MemoryTrend        string      `json:"memory_trend"`
	FunctionsCalled    int64       `json:"functions_called"`
	SlowFunctions      int         `json:"slow_functions"`
	ActiveThreads      int         `json:"active_threads"`
	TotalRuntime       time.Duration `json:"total_runtime"`
	LoadAverage        LoadAvg     `json:"load_average"`
	GCPressure         string      `json:"gc_pressure"`
}
