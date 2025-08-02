package profiler

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// NodeJSProfiler handles Node.js specific profiling with V8 engine monitoring
type NodeJSProfiler struct {
	profiler    *PerformanceProfiler
	projectPath string
	packageJSON *PackageJSON
	framework   string
	buildTool   string
	nodeVersion string
	v8Flags     []string
}

// V8EngineMetrics represents V8 JavaScript engine metrics
type V8EngineMetrics struct {
	HeapUsed            uint64    `json:"heap_used"`
	HeapTotal           uint64    `json:"heap_total"`
	HeapSizeLimit       uint64    `json:"heap_size_limit"`
	MallocedMemory      uint64    `json:"malloced_memory"`
	PeakMallocedMemory  uint64    `json:"peak_malloced_memory"`
	ExternalMemory      uint64    `json:"external_memory"`
	ArrayBuffers        uint64    `json:"array_buffers"`
	CompilationTime     float64   `json:"compilation_time"`
	OptimizationTime    float64   `json:"optimization_time"`
	DeoptimizationCount int       `json:"deoptimization_count"`
	Timestamp           time.Time `json:"timestamp"`
}

// EventLoopMetrics tracks Node.js event loop performance
type EventLoopMetrics struct {
	Delay       time.Duration `json:"delay"`
	Utilization float64       `json:"utilization"`
	Min         time.Duration `json:"min"`
	Max         time.Duration `json:"max"`
	Mean        time.Duration `json:"mean"`
	Stddev      time.Duration `json:"stddev"`
	Timestamp   time.Time     `json:"timestamp"`
}

// NewNodeJSProfiler creates a new Node.js profiler
func NewNodeJSProfiler(profiler *PerformanceProfiler, projectPath string) (*NodeJSProfiler, error) {
	njsp := &NodeJSProfiler{
		profiler:    profiler,
		projectPath: projectPath,
		v8Flags:     []string{"--expose-gc", "--trace-gc", "--trace-gc-verbose"},
	}
	
	// Load package.json
	if err := njsp.loadPackageJSON(); err != nil {
		return nil, fmt.Errorf("failed to load package.json: %w", err)
	}
	
	// Detect Node.js version
	njsp.detectNodeVersion()
	
	// Detect framework and build tool
	njsp.detectFrameworkAndBuildTool()
	
	return njsp, nil
}

// loadPackageJSON loads and parses the package.json file
func (njsp *NodeJSProfiler) loadPackageJSON() error {
	packagePath := filepath.Join(njsp.projectPath, "package.json")
	
	data, err := os.ReadFile(packagePath)
	if err != nil {
		return err
	}
	
	njsp.packageJSON = &PackageJSON{}
	return json.Unmarshal(data, njsp.packageJSON)
}

// detectNodeVersion detects the Node.js version
func (njsp *NodeJSProfiler) detectNodeVersion() {
	cmd := exec.Command("node", "--version")
	output, err := cmd.Output()
	if err != nil {
		njsp.nodeVersion = "unknown"
		return
	}
	njsp.nodeVersion = strings.TrimSpace(string(output))
}

// detectFrameworkAndBuildTool detects framework and build tools
func (njsp *NodeJSProfiler) detectFrameworkAndBuildTool() {
	// Detect framework
	if njsp.hasDependency("next") {
		njsp.framework = "Next.js"
	} else if njsp.hasDependency("react") {
		njsp.framework = "React"
	} else if njsp.hasDependency("vue") {
		njsp.framework = "Vue.js"
	} else if njsp.hasDependency("@angular/core") {
		njsp.framework = "Angular"
	} else if njsp.hasDependency("svelte") {
		njsp.framework = "Svelte"
	} else if njsp.hasDependency("express") {
		njsp.framework = "Express.js"
	} else if njsp.hasDependency("fastify") {
		njsp.framework = "Fastify"
	} else if njsp.hasDependency("koa") {
		njsp.framework = "Koa.js"
	} else {
		njsp.framework = "Node.js"
	}
	
	// Detect build tool
	if njsp.hasFile("vite.config.js") || njsp.hasFile("vite.config.ts") {
		njsp.buildTool = "Vite"
	} else if njsp.hasFile("webpack.config.js") {
		njsp.buildTool = "Webpack"
	} else if njsp.hasFile("rollup.config.js") {
		njsp.buildTool = "Rollup"
	} else if njsp.hasDependency("parcel") {
		njsp.buildTool = "Parcel"
	} else if njsp.hasFile("turbo.json") {
		njsp.buildTool = "Turbo"
	} else {
		njsp.buildTool = "Node.js"
	}
}

// hasDependency checks if a dependency exists
func (njsp *NodeJSProfiler) hasDependency(name string) bool {
	if njsp.packageJSON.Dependencies != nil {
		if _, exists := njsp.packageJSON.Dependencies[name]; exists {
			return true
		}
	}
	if njsp.packageJSON.DevDependencies != nil {
		if _, exists := njsp.packageJSON.DevDependencies[name]; exists {
			return true
		}
	}
	return false
}

// hasFile checks if a file exists
func (njsp *NodeJSProfiler) hasFile(filename string) bool {
	_, err := os.Stat(filepath.Join(njsp.projectPath, filename))
	return err == nil
}

// InjectV8ProfilingHooks injects V8 engine profiling hooks
func (njsp *NodeJSProfiler) InjectV8ProfilingHooks() error {
	profilingScript := njsp.generateV8ProfilingScript()
	
	scriptPath := filepath.Join(njsp.projectPath, "v8-profiler.js")
	if err := os.WriteFile(scriptPath, []byte(profilingScript), 0644); err != nil {
		return fmt.Errorf("failed to write V8 profiling script: %w", err)
	}
	
	fmt.Printf("🔥 V8 profiling hooks injected: %s\n", scriptPath)
	return nil
}

// generateV8ProfilingScript creates V8 engine profiling script
func (njsp *NodeJSProfiler) generateV8ProfilingScript() string {
	return fmt.Sprintf(`
// V8 Engine Performance Profiler for %s (%s)
// Node.js Version: %s | Framework: %s | Build Tool: %s

const v8 = require('v8');
const perf_hooks = require('perf_hooks');
const fs = require('fs');

class V8Profiler {
    constructor() {
        this.metrics = [];
        this.eventLoopMetrics = [];
        this.isRunning = false;
        this.interval = null;
        this.eventLoopMonitor = null;
    }
    
    start() {
        if (this.isRunning) return;
        
        this.isRunning = true;
        console.log('🚀 V8 Profiler started');
        
        // Monitor V8 heap statistics
        this.interval = setInterval(() => {
            this.collectV8Metrics();
        }, 1000);
        
        // Monitor event loop
        this.startEventLoopMonitoring();
        
        // Monitor GC events
        this.monitorGC();
    }
    
    stop() {
        if (!this.isRunning) return;
        
        this.isRunning = false;
        
        if (this.interval) {
            clearInterval(this.interval);
        }
        
        if (this.eventLoopMonitor) {
            this.eventLoopMonitor.disconnect();
        }
        
        console.log('🛑 V8 Profiler stopped');
        this.generateReport();
    }
    
    collectV8Metrics() {
        const heapStats = v8.getHeapStatistics();
        const heapSpaceStats = v8.getHeapSpaceStatistics();
        
        const metrics = {
            timestamp: new Date().toISOString(),
            heap_used: heapStats.used_heap_size,
            heap_total: heapStats.total_heap_size,
            heap_size_limit: heapStats.heap_size_limit,
            malloced_memory: heapStats.malloced_memory,
            peak_malloced_memory: heapStats.peak_malloced_memory,
            external_memory: heapStats.external_memory,
            heap_spaces: heapSpaceStats,
            memory_usage: process.memoryUsage()
        };
        
        this.metrics.push(metrics);
        
        // Keep only recent metrics
        if (this.metrics.length > 1000) {
            this.metrics.shift();
        }
    }
    
    startEventLoopMonitoring() {
        const { monitorEventLoopDelay } = perf_hooks;
        this.eventLoopMonitor = monitorEventLoopDelay({ resolution: 20 });
        this.eventLoopMonitor.enable();
        
        setInterval(() => {
            const eventLoopMetrics = {
                timestamp: new Date().toISOString(),
                delay: this.eventLoopMonitor.mean,
                min: this.eventLoopMonitor.min,
                max: this.eventLoopMonitor.max,
                stddev: this.eventLoopMonitor.stddev,
                percentiles: {
                    p50: this.eventLoopMonitor.percentile(50),
                    p90: this.eventLoopMonitor.percentile(90),
                    p99: this.eventLoopMonitor.percentile(99)
                }
            };
            
            this.eventLoopMetrics.push(eventLoopMetrics);
            
            // Reset for next measurement
            this.eventLoopMonitor.reset();
            
            // Keep only recent metrics
            if (this.eventLoopMetrics.length > 500) {
                this.eventLoopMetrics.shift();
            }
        }, 2000);
    }
    
    monitorGC() {
        const obs = new perf_hooks.PerformanceObserver((list) => {
            const entries = list.getEntries();
            entries.forEach((entry) => {
                if (entry.entryType === 'gc') {
                    console.log('🗑️  GC Event:', {
                        kind: entry.kind,
                        duration: entry.duration,
                        startTime: entry.startTime
                    });
                }
            });
        });
        
        obs.observe({ entryTypes: ['gc'] });
    }
    
    generateReport() {
        const report = {
            node_version: process.version,
            platform: process.platform,
            arch: process.arch,
            uptime: process.uptime(),
            v8_metrics: this.metrics,
            event_loop_metrics: this.eventLoopMetrics,
            final_memory: process.memoryUsage(),
            heap_statistics: v8.getHeapStatistics(),
            heap_space_statistics: v8.getHeapSpaceStatistics()
        };
        
        const reportPath = 'v8-performance-report.json';
        fs.writeFileSync(reportPath, JSON.stringify(report, null, 2));
        console.log('📄 V8 Performance report saved:', reportPath);
    }
    
    // Function profiling wrapper
    profileFunction(fn, name) {
        return function(...args) {
            const start = perf_hooks.performance.now();
            const memBefore = process.memoryUsage();
            
            let result;
            try {
                result = fn.apply(this, args);
            } catch (error) {
                console.error('❌ Function error:', name, error);
                throw error;
            }
            
            const end = perf_hooks.performance.now();
            const memAfter = process.memoryUsage();
            
            const metrics = {
                name: name,
                duration: end - start,
                memory_delta: memAfter.heapUsed - memBefore.heapUsed,
                timestamp: new Date().toISOString()
            };
            
            console.log('⚡ Function:', name, 'Duration:', metrics.duration.toFixed(2) + 'ms', 'Memory:', formatBytes(metrics.memory_delta));
            
            return result;
        };
    }
}

function formatBytes(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

// Global profiler instance
global.v8Profiler = new V8Profiler();

// Auto-start profiling
if (process.env.NODE_ENV !== 'production') {
    global.v8Profiler.start();
    
    // Stop profiling on exit
    process.on('SIGINT', () => {
        global.v8Profiler.stop();
        process.exit(0);
    });
    
    process.on('SIGTERM', () => {
        global.v8Profiler.stop();
        process.exit(0);
    });
}

module.exports = { V8Profiler };
`, njsp.packageJSON.Name, njsp.packageJSON.Version, njsp.nodeVersion, njsp.framework, njsp.buildTool)
}

// GetFramework returns detected framework
func (njsp *NodeJSProfiler) GetFramework() string {
	return njsp.framework
}

// GetBuildTool returns detected build tool
func (njsp *NodeJSProfiler) GetBuildTool() string {
	return njsp.buildTool
}

// GetNodeVersion returns Node.js version
func (njsp *NodeJSProfiler) GetNodeVersion() string {
	return njsp.nodeVersion
}
