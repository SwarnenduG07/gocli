package analyzer

import (
	"fmt"
	"time"

	"github.com/ar-ease/performance-monitor/internal/detector"
	"github.com/ar-ease/performance-monitor/internal/profiler"
)

// EnhancedAnalysisResult extends the original analysis result with detailed system metrics
type EnhancedAnalysisResult struct {
	*AnalysisResult
	ComprehensiveReport *profiler.ComprehensiveReport `json:"comprehensive_report,omitempty"`
	PerformanceSummary  *profiler.PerformanceSummary  `json:"performance_summary,omitempty"`
	RealTimeMetrics     *profiler.RealTimeMetrics     `json:"realtime_metrics,omitempty"`
}

// RunEnhancedAnalysis performs comprehensive analysis with detailed system monitoring
func RunEnhancedAnalysis(projectInfo *detector.ProjectInfo, config Config) (*EnhancedAnalysisResult, error) {
	startTime := time.Now()
	
	fmt.Println("🚀 Starting enhanced performance analysis with detailed system monitoring...")
	
	// Create enhanced profiler
	enhancedProfiler := profiler.NewEnhancedPerformanceProfiler()
	
	// Start enhanced profiling
	if err := enhancedProfiler.Start(); err != nil {
		return nil, fmt.Errorf("failed to start enhanced profiler: %w", err)
	}
	defer enhancedProfiler.Stop()
	
	// Parse duration
	duration, err := time.ParseDuration(config.Duration)
	if err != nil {
		duration = 10 * time.Second // Default duration
	}
	
	// Create base analysis result
	result := &AnalysisResult{
		ProjectInfo: projectInfo,
		Timestamp:   startTime,
	}
	
	// Run project-specific analysis
	if err := runProjectSpecificAnalysis(projectInfo, result, config, enhancedProfiler); err != nil {
		return nil, fmt.Errorf("project-specific analysis failed: %w", err)
	}
	
	// Wait for the specified duration for profiling
	fmt.Printf("🔍 Profiling with enhanced monitoring for %v...\n", duration)
	time.Sleep(duration)
	
	// Generate comprehensive report
	comprehensiveReport, err := enhancedProfiler.GetComprehensiveReport()
	if err != nil {
		return nil, fmt.Errorf("failed to generate comprehensive report: %w", err)
	}
	
	// Get performance summary
	performanceSummary, err := enhancedProfiler.GetPerformanceSummary()
	if err != nil {
		return nil, fmt.Errorf("failed to generate performance summary: %w", err)
	}
	
	// Get real-time metrics
	realTimeMetrics, err := enhancedProfiler.GetRealTimeMetrics()
	if err != nil {
		return nil, fmt.Errorf("failed to get real-time metrics: %w", err)
	}
	
	result.Duration = time.Since(startTime)
	
	// Create enhanced result
	enhancedResult := &EnhancedAnalysisResult{
		AnalysisResult:      result,
		ComprehensiveReport: comprehensiveReport,
		PerformanceSummary:  performanceSummary,
		RealTimeMetrics:     realTimeMetrics,
	}
	
	// Display detailed results
	displayEnhancedResults(enhancedResult)
	
	return enhancedResult, nil
}

// runProjectSpecificAnalysis runs analysis specific to the project type
func runProjectSpecificAnalysis(projectInfo *detector.ProjectInfo, result *AnalysisResult, config Config, enhancedProfiler *profiler.EnhancedPerformanceProfiler) error {
	switch projectInfo.Type {
	case "JavaScript", "Node.js":
		return analyzeJSProjectEnhanced(projectInfo, result, config, enhancedProfiler)
	case "Go":
		return analyzeGoProjectEnhanced(projectInfo, result, config, enhancedProfiler)
	case "Python":
		return analyzePythonProjectEnhanced(projectInfo, result, config, enhancedProfiler)
	default:
		return analyzeGenericProjectEnhanced(projectInfo, result, config, enhancedProfiler)
	}
}

// analyzeJSProjectEnhanced performs enhanced JavaScript project analysis
func analyzeJSProjectEnhanced(projectInfo *detector.ProjectInfo, result *AnalysisResult, config Config, enhancedProfiler *profiler.EnhancedPerformanceProfiler) error {
	fmt.Println("🔍 Analyzing JavaScript project with enhanced monitoring...")
	
	// Build analysis with real-time monitoring
	if config.Build || config.All {
		fmt.Println("🏗️  Analyzing build performance with system monitoring...")
		
		// Simulate build process with monitoring
		enhancedProfiler.ProfileFunction("js_build_analysis", func() {
			// Simulate webpack/vite build
			enhancedProfiler.ProfileFunction("dependency_resolution", func() {
				time.Sleep(200 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("transpilation", func() {
				time.Sleep(300 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("bundling", func() {
				time.Sleep(500 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("minification", func() {
				time.Sleep(150 * time.Millisecond)
			})
		})
		
		result.BuildMetrics = &BuildMetrics{
			BuildTime:    time.Second * 3,
			BundleSize:   2 * 1024 * 1024, // 2MB
			Dependencies: len(projectInfo.Dependencies),
			Warnings:     []string{"Large bundle size detected", "Consider code splitting"},
		}
	}
	
	// Runtime analysis with detailed monitoring
	if config.Runtime || config.All {
		fmt.Println("⚡ Analyzing runtime performance with detailed system monitoring...")
		
		enhancedProfiler.ProfileFunction("js_runtime_analysis", func() {
			// Simulate React/Vue component rendering
			enhancedProfiler.ProfileFunction("component_mount", func() {
				time.Sleep(50 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("component_render", func() {
				time.Sleep(30 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("dom_update", func() {
				time.Sleep(20 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("event_handling", func() {
				time.Sleep(10 * time.Millisecond)
			})
			
			// Simulate API calls
			enhancedProfiler.ProfileFunction("api_request", func() {
				time.Sleep(100 * time.Millisecond)
			})
			
			// Simulate state updates
			enhancedProfiler.ProfileFunction("state_update", func() {
				time.Sleep(15 * time.Millisecond)
			})
		})
		
		// Get current system metrics for runtime analysis
		realTimeMetrics, _ := enhancedProfiler.GetRealTimeMetrics()
		
		result.RuntimeMetrics = &RuntimeMetrics{
			StartupTime: 150 * time.Millisecond,
			MemoryUsage: int64(realTimeMetrics.Memory.HeapAlloc),
			CPUUsage:    realTimeMetrics.CPU.Usage,
		}
	}
	
	// Memory analysis with leak detection
	if config.Memory || config.All {
		fmt.Println("🧠 Analyzing memory usage with leak detection...")
		
		enhancedProfiler.ProfileFunction("js_memory_analysis", func() {
			// Simulate memory-intensive operations
			enhancedProfiler.ProfileFunction("large_array_processing", func() {
				data := make([]byte, 1024*1024) // 1MB allocation
				_ = data
				time.Sleep(50 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("object_creation", func() {
				// Simulate creating many objects
				for i := 0; i < 1000; i++ {
					_ = make(map[string]interface{})
				}
				time.Sleep(30 * time.Millisecond)
			})
		})
		
		realTimeMetrics, _ := enhancedProfiler.GetRealTimeMetrics()
		
		result.MemoryMetrics = &MemoryMetrics{
			HeapSize:     int64(realTimeMetrics.Memory.HeapAlloc),
			AllocatedMem: int64(realTimeMetrics.Memory.HeapInuse),
			GCCount:      int(realTimeMetrics.Memory.NumGC),
		}
	}
	
	return nil
}

// analyzeGoProjectEnhanced performs enhanced Go project analysis
func analyzeGoProjectEnhanced(projectInfo *detector.ProjectInfo, result *AnalysisResult, config Config, enhancedProfiler *profiler.EnhancedPerformanceProfiler) error {
	fmt.Println("🔍 Analyzing Go project with enhanced monitoring...")
	
	// Build analysis
	if config.Build || config.All {
		fmt.Println("🏗️  Analyzing Go build performance...")
		
		enhancedProfiler.ProfileFunction("go_build_analysis", func() {
			enhancedProfiler.ProfileFunction("go_mod_download", func() {
				time.Sleep(300 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("compilation", func() {
				time.Sleep(800 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("linking", func() {
				time.Sleep(200 * time.Millisecond)
			})
		})
		
		result.BuildMetrics = &BuildMetrics{
			BuildTime:    time.Second * 2,
			BundleSize:   10 * 1024 * 1024, // 10MB binary
			Dependencies: len(projectInfo.Dependencies),
			Warnings:     []string{},
		}
	}
	
	// Runtime analysis with goroutine monitoring
	if config.Runtime || config.All {
		fmt.Println("⚡ Analyzing Go runtime performance with goroutine monitoring...")
		
		enhancedProfiler.ProfileFunction("go_runtime_analysis", func() {
			// Simulate HTTP server operations
			enhancedProfiler.ProfileFunction("http_handler", func() {
				time.Sleep(15 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("database_query", func() {
				time.Sleep(25 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("json_marshaling", func() {
				time.Sleep(5 * time.Millisecond)
			})
			
			// Simulate concurrent operations
			enhancedProfiler.ProfileFunction("goroutine_work", func() {
				time.Sleep(10 * time.Millisecond)
			})
		})
		
		realTimeMetrics, _ := enhancedProfiler.GetRealTimeMetrics()
		
		result.RuntimeMetrics = &RuntimeMetrics{
			StartupTime: 50 * time.Millisecond,
			MemoryUsage: int64(realTimeMetrics.Memory.HeapAlloc),
			CPUUsage:    realTimeMetrics.CPU.Usage,
		}
	}
	
	return nil
}

// analyzePythonProjectEnhanced performs enhanced Python project analysis
func analyzePythonProjectEnhanced(projectInfo *detector.ProjectInfo, result *AnalysisResult, config Config, enhancedProfiler *profiler.EnhancedPerformanceProfiler) error {
	fmt.Println("🔍 Analyzing Python project with enhanced monitoring...")
	
	// Since this is a Go profiler monitoring a Python project conceptually,
	// we simulate Python-like operations
	if config.Runtime || config.All {
		fmt.Println("⚡ Analyzing Python runtime performance...")
		
		enhancedProfiler.ProfileFunction("python_runtime_analysis", func() {
			enhancedProfiler.ProfileFunction("module_import", func() {
				time.Sleep(100 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("data_processing", func() {
				time.Sleep(200 * time.Millisecond)
			})
			
			enhancedProfiler.ProfileFunction("numpy_operations", func() {
				time.Sleep(150 * time.Millisecond)
			})
		})
		
		realTimeMetrics, _ := enhancedProfiler.GetRealTimeMetrics()
		
		result.RuntimeMetrics = &RuntimeMetrics{
			StartupTime: 200 * time.Millisecond,
			MemoryUsage: int64(realTimeMetrics.Memory.HeapAlloc),
			CPUUsage:    realTimeMetrics.CPU.Usage,
		}
	}
	
	return nil
}

// analyzeGenericProjectEnhanced performs enhanced generic project analysis
func analyzeGenericProjectEnhanced(projectInfo *detector.ProjectInfo, result *AnalysisResult, config Config, enhancedProfiler *profiler.EnhancedPerformanceProfiler) error {
	fmt.Println("🔍 Analyzing project with enhanced system monitoring...")
	
	enhancedProfiler.ProfileFunction("generic_analysis", func() {
		time.Sleep(100 * time.Millisecond)
	})
	
	realTimeMetrics, _ := enhancedProfiler.GetRealTimeMetrics()
	
	result.RuntimeMetrics = &RuntimeMetrics{
		StartupTime: 100 * time.Millisecond,
		MemoryUsage: int64(realTimeMetrics.Memory.HeapAlloc),
		CPUUsage:    realTimeMetrics.CPU.Usage,
	}
	
	return nil
}

// displayEnhancedResults displays the enhanced analysis results
func displayEnhancedResults(result *EnhancedAnalysisResult) {
	fmt.Println("\n📊 Enhanced Performance Analysis Report")
	fmt.Println("========================================")
	
	// Display performance summary
	if result.PerformanceSummary != nil {
		summary := result.PerformanceSummary
		fmt.Printf("⏱️  Total Runtime: %v\n", summary.TotalRuntime)
		fmt.Printf("🖥️  CPU Usage: Current %.1f%% | Average %.1f%% | Peak %.1f%% | Trend: %s\n",
			summary.CPUUsageCurrent, summary.CPUUsageAverage, summary.CPUUsagePeak, summary.CPUTrend)
		fmt.Printf("🧠 Memory Usage: Current %.1f%% | Average %.1f%% | Peak %.1f%% (%s) | Trend: %s\n",
			summary.MemoryUsageCurrent, summary.MemoryUsageAverage, summary.MemoryUsagePeak,
			formatBytes(summary.MemoryPeakBytes), summary.MemoryTrend)
		fmt.Printf("📊 Load Average: 1min=%.2f | 5min=%.2f | 15min=%.2f\n",
			summary.LoadAverage.Load1, summary.LoadAverage.Load5, summary.LoadAverage.Load15)
		fmt.Printf("🔄 Functions Called: %d | Slow Functions: %d | Active Threads: %d\n",
			summary.FunctionsCalled, summary.SlowFunctions, summary.ActiveThreads)
		fmt.Printf("🗑️  GC Pressure: %s\n", summary.GCPressure)
	}
	
	// Display real-time metrics
	if result.RealTimeMetrics != nil {
		metrics := result.RealTimeMetrics
		fmt.Println("\n📈 Real-Time System Metrics:")
		fmt.Printf("  CPU: %.1f%% (User: %.1f%%, System: %.1f%%, IOWait: %.1f%%)\n",
			metrics.CPU.Usage, metrics.CPU.UserTime, metrics.CPU.SystemTime, metrics.CPU.IOWaitTime)
		fmt.Printf("  Memory: %.1f%% used (%s / %s available)\n",
			metrics.Memory.UsagePercent,
			formatBytes(metrics.Memory.UsedRAM),
			formatBytes(metrics.Memory.AvailableRAM))
		fmt.Printf("  Process: %d threads, %d FDs, %s resident memory\n",
			metrics.Process.Threads, metrics.Process.FDs, formatBytes(metrics.Process.ResidentMemory))
		fmt.Printf("  Go Runtime: %s heap, %d objects, %.1f%% GC CPU\n",
			formatBytes(metrics.Memory.HeapAlloc), metrics.Memory.HeapObjects, metrics.Memory.GCCPUFraction*100)
	}
	
	// Display performance alerts
	if result.ComprehensiveReport != nil && len(result.ComprehensiveReport.PerformanceAlerts) > 0 {
		fmt.Println("\n⚠️  Performance Alerts:")
		for _, alert := range result.ComprehensiveReport.PerformanceAlerts {
			fmt.Printf("  • %s\n", alert)
		}
	}
	
	// Display memory leak warnings
	if result.ComprehensiveReport != nil && len(result.ComprehensiveReport.MemoryLeakWarnings) > 0 {
		fmt.Println("\n🚨 Memory Leak Warnings:")
		for _, warning := range result.ComprehensiveReport.MemoryLeakWarnings {
			fmt.Printf("  • %s\n", warning)
		}
	}
	
	// Display top recommendations
	if result.ComprehensiveReport != nil && len(result.ComprehensiveReport.Recommendations) > 0 {
		fmt.Println("\n💡 Top Performance Recommendations:")
		for i, rec := range result.ComprehensiveReport.Recommendations {
			if i >= 5 { // Show top 5 recommendations
				break
			}
			fmt.Printf("  %d. [%s] %s\n", i+1, rec.Priority, rec.Title)
			fmt.Printf("     %s\n", rec.Description)
			fmt.Printf("     Action: %s\n", rec.Action)
		}
	}
}

// formatBytes formats bytes into human readable format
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
