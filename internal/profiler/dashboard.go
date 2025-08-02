package profiler

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"time"
)

type Dashboard struct {
	profiler       *PerformanceProfiler
	isRunning      bool
	updateInterval time.Duration
	maxFunctions   int
	maxLoops       int
}

// NewDashboard creates a new real-time dashboard
func NewDashboard(profiler *PerformanceProfiler) *Dashboard {
	return &Dashboard{
		profiler:       profiler,
		updateInterval: 500 * time.Millisecond,
		maxFunctions:   10,
		maxLoops:       5,
	}
}

// Start begins the real-time dashboard
func (d *Dashboard) Start() {
	d.isRunning = true
	
	// Set up the profiler callback
	d.profiler.SetUpdateCallback(d.updateDisplay)
	
	// Clear screen initially
	d.clearScreen()
	
	fmt.Println("🔥 Real-time Performance Monitor")
	fmt.Println("Press Ctrl+C to stop monitoring")
	fmt.Println(strings.Repeat("=", 80))
}

// Stop stops the real-time dashboard
func (d *Dashboard) Stop() {
	d.isRunning = false
}

// updateDisplay updates the dashboard display
func (d *Dashboard) updateDisplay(snapshot *PerformanceSnapshot) {
	if !d.isRunning {
		return
	}
	
	// Move cursor to top and clear screen content
	fmt.Print("\033[H")
	
	// Display header
	d.displayHeader(snapshot)
	
	// Display memory metrics
	d.displayMemoryMetrics(snapshot.Memory)
	
	// Display top functions
	d.displayTopFunctions(snapshot.Functions)
	
	// Display active loops
	d.displayActiveLoops(snapshot.Loops)
	
	// Display CPU metrics
	d.displayCPUMetrics(snapshot.CPU)
	
	// Display recommendations
	d.displayQuickRecommendations(snapshot)
}

// displayHeader shows the main dashboard header
func (d *Dashboard) displayHeader(snapshot *PerformanceSnapshot) {
	fmt.Printf("🚀 Performance Monitor - Runtime: %v | Goroutines: %d | Functions: %d\n",
		snapshot.TotalRuntime.Round(time.Second),
		snapshot.ActiveThreads,
		len(snapshot.Functions))
	fmt.Println(strings.Repeat("-", 80))
}

// displayMemoryMetrics shows current memory usage
func (d *Dashboard) displayMemoryMetrics(memory MemoryMetrics) {
	fmt.Printf("🧠 Memory Usage:\n")
	fmt.Printf("  Heap Alloc: %s | Heap Sys: %s | Stack: %s | GC: %.2f%%\n",
		formatBytes(memory.HeapAlloc),
		formatBytes(memory.HeapSys),
		formatBytes(memory.StackInuse),
		memory.GCCPUFraction*100)
	
	// Memory usage bar
	heapUsagePercent := float64(memory.HeapInuse) / float64(memory.HeapSys) * 100
	d.displayProgressBar("Heap Usage", heapUsagePercent, 50)
	fmt.Println()
}

// displayTopFunctions shows the most active functions
func (d *Dashboard) displayTopFunctions(functions map[string]*FunctionMetrics) {
	if len(functions) == 0 {
		return
	}
	
	fmt.Printf("⚡ Top Functions (by total time):\n")
	
	// Sort functions by total execution time
	type funcPair struct {
		name    string
		metrics *FunctionMetrics
	}
	
	var pairs []funcPair
	for name, metrics := range functions {
		pairs = append(pairs, funcPair{name, metrics})
	}
	
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].metrics.ExecutionTime > pairs[j].metrics.ExecutionTime
	})
	
	// Display top functions
	maxDisplay := d.maxFunctions
	if len(pairs) < maxDisplay {
		maxDisplay = len(pairs)
	}
	
	for i := 0; i < maxDisplay; i++ {
		pair := pairs[i]
		fmt.Printf("  %2d. %-25s | Calls: %6d | Avg: %8v | Total: %8v | Mem: %s\n",
			i+1,
			d.truncateString(pair.name, 25),
			pair.metrics.CallCount,
			pair.metrics.AverageTime.Round(time.Microsecond),
			pair.metrics.ExecutionTime.Round(time.Millisecond),
			formatBytes(uint64(pair.metrics.MemoryDelta)))
	}
	fmt.Println()
}

// displayActiveLoops shows currently active loops
func (d *Dashboard) displayActiveLoops(loops map[string]*LoopMetrics) {
	if len(loops) == 0 {
		return
	}
	
	fmt.Printf("🔄 Active Loops:\n")
	
	// Sort loops by total iterations
	type loopPair struct {
		name    string
		metrics *LoopMetrics
	}
	
	var pairs []loopPair
	for name, metrics := range loops {
		pairs = append(pairs, loopPair{name, metrics})
	}
	
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].metrics.TotalIterations > pairs[j].metrics.TotalIterations
	})
	
	// Display loops
	maxDisplay := d.maxLoops
	if len(pairs) < maxDisplay {
		maxDisplay = len(pairs)
	}
	
	for i := 0; i < maxDisplay; i++ {
		pair := pairs[i]
		fmt.Printf("  %2d. %-20s | Iters: %8d | Avg: %8v | Total: %8v | Mem/Iter: %s\n",
			i+1,
			d.truncateString(pair.name, 20),
			pair.metrics.TotalIterations,
			pair.metrics.AverageIterTime.Round(time.Microsecond),
			pair.metrics.TotalTime.Round(time.Millisecond),
			formatBytes(uint64(pair.metrics.MemoryPerIter)))
	}
	fmt.Println()
}

// displayCPUMetrics shows CPU usage information
func (d *Dashboard) displayCPUMetrics(cpu CPUMetrics) {
	fmt.Printf("💻 CPU Metrics:\n")
	fmt.Printf("  Usage: %.1f%% | User: %.1f%% | System: %.1f%% | Idle: %.1f%%\n",
		cpu.Usage, cpu.UserTime, cpu.SysTime, cpu.IdleTime)
	
	// CPU usage bar
	d.displayProgressBar("CPU Usage", cpu.Usage, 50)
	fmt.Println()
}

// displayQuickRecommendations shows quick performance recommendations
func (d *Dashboard) displayQuickRecommendations(snapshot *PerformanceSnapshot) {
	recommendations := d.generateQuickRecommendations(snapshot)
	
	if len(recommendations) > 0 {
		fmt.Printf("💡 Quick Recommendations:\n")
		for i, rec := range recommendations {
			if i >= 3 { // Limit to 3 recommendations
				break
			}
			fmt.Printf("  • %s\n", rec)
		}
		fmt.Println()
	}
}

// generateQuickRecommendations generates quick performance recommendations
func (d *Dashboard) generateQuickRecommendations(snapshot *PerformanceSnapshot) []string {
	var recommendations []string
	
	// Check for high memory usage
	if snapshot.Memory.HeapAlloc > 50*1024*1024 { // 50MB
		recommendations = append(recommendations, "High memory usage detected - consider memory optimization")
	}
	
	// Check for slow functions
	for name, metrics := range snapshot.Functions {
		if metrics.AverageTime > 50*time.Millisecond {
			recommendations = append(recommendations, 
				fmt.Sprintf("Function '%s' is slow (avg: %v)", d.truncateString(name, 20), metrics.AverageTime))
			break // Only show one slow function recommendation
		}
	}
	
	// Check for high GC pressure
	if snapshot.Memory.GCCPUFraction > 0.05 {
		recommendations = append(recommendations, "High GC pressure - reduce allocation rate")
	}
	
	// Check for many goroutines
	if snapshot.ActiveThreads > 100 {
		recommendations = append(recommendations, "High number of goroutines - check for goroutine leaks")
	}
	
	return recommendations
}

// displayProgressBar displays a progress bar
func (d *Dashboard) displayProgressBar(label string, percentage float64, width int) {
	filled := int(percentage / 100.0 * float64(width))
	if filled > width {
		filled = width
	}
	
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	fmt.Printf("  %s: [%s] %.1f%%\n", label, bar, percentage)
}

// truncateString truncates a string to a maximum length
func (d *Dashboard) truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// clearScreen clears the terminal screen
func (d *Dashboard) clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

// StartInteractiveDashboard starts an interactive dashboard with keyboard controls
func (d *Dashboard) StartInteractiveDashboard() {
	d.Start()
	
	fmt.Println("\n📊 Real-time Performance Dashboard")
	fmt.Println("Press Ctrl+C to stop monitoring")
	fmt.Println(strings.Repeat("=", 80))
	
	// Force initial display
	snapshot := d.profiler.GetCurrentSnapshot()
	d.updateDisplay(snapshot)
	
	// Start continuous updates
	ticker := time.NewTicker(d.updateInterval)
	defer ticker.Stop()
	
	for range ticker.C {
		if !d.isRunning {
			break
		}
		snapshot := d.profiler.GetCurrentSnapshot()
		d.updateDisplay(snapshot)
	}
}

// SaveCurrentReport saves the current performance report to a file
func (d *Dashboard) SaveCurrentReport(filename string) error {
	report := d.profiler.GenerateReport()
	
	jsonData, err := report.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to generate JSON report: %w", err)
	}
	
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create report file: %w", err)
	}
	defer file.Close()
	
	_, err = file.Write(jsonData)
	if err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}
	
	fmt.Printf("📄 Report saved to: %s\n", filename)
	return nil
}

// DisplaySummaryStats displays a summary of current statistics
func (d *Dashboard) DisplaySummaryStats() {
	snapshot := d.profiler.GetCurrentSnapshot()
	
	fmt.Println("\n📊 Performance Summary")
	fmt.Println(strings.Repeat("=", 50))
	
	// Runtime summary
	fmt.Printf("Total Runtime: %v\n", snapshot.TotalRuntime.Round(time.Second))
	fmt.Printf("Active Goroutines: %d\n", snapshot.ActiveThreads)
	fmt.Printf("Functions Tracked: %d\n", len(snapshot.Functions))
	fmt.Printf("Loops Tracked: %d\n", len(snapshot.Loops))
	
	// Memory summary
	fmt.Printf("\nMemory Usage:\n")
	fmt.Printf("  Current Heap: %s\n", formatBytes(snapshot.Memory.HeapAlloc))
	fmt.Printf("  System Memory: %s\n", formatBytes(snapshot.Memory.HeapSys))
	fmt.Printf("  Stack Usage: %s\n", formatBytes(snapshot.Memory.StackInuse))
	fmt.Printf("  GC Cycles: %d\n", snapshot.Memory.NumGC)
	
	// Top function summary
	if len(snapshot.Functions) > 0 {
		var totalCalls int64
		var totalTime time.Duration
		
		for _, metrics := range snapshot.Functions {
			totalCalls += metrics.CallCount
			totalTime += metrics.ExecutionTime
		}
		
		fmt.Printf("\nFunction Summary:\n")
		fmt.Printf("  Total Function Calls: %d\n", totalCalls)
		fmt.Printf("  Total Execution Time: %v\n", totalTime.Round(time.Millisecond))
		fmt.Printf("  Average Call Time: %v\n", (totalTime / time.Duration(totalCalls)).Round(time.Microsecond))
	}
	
	fmt.Println(strings.Repeat("=", 50))
}
