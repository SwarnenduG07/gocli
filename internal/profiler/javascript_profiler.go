package profiler

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// JavaScriptProfiler handles JavaScript/Node.js specific profiling
type JavaScriptProfiler struct {
	profiler    *PerformanceProfiler
	projectPath string
	packageJSON *PackageJSON
	framework   string
	buildTool   string
}

// PackageJSON represents the structure of package.json
type PackageJSON struct {
	Name            string            `json:"name"`
	Version         string            `json:"version"`
	Scripts         map[string]string `json:"scripts"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// JSPerformanceHooks represents the JavaScript performance monitoring hooks
type JSPerformanceHooks struct {
	FunctionWrappers string
	MemoryTracking   string
	LoopMonitoring   string
	EventListeners   string
}

// NewJavaScriptProfiler creates a new JavaScript profiler
func NewJavaScriptProfiler(profiler *PerformanceProfiler, projectPath string) (*JavaScriptProfiler, error) {
	jsp := &JavaScriptProfiler{
		profiler:    profiler,
		projectPath: projectPath,
	}
	
	// Load package.json
	if err := jsp.loadPackageJSON(); err != nil {
		return nil, fmt.Errorf("failed to load package.json: %w", err)
	}
	
	// Detect framework and build tool
	jsp.detectFrameworkAndBuildTool()
	
	return jsp, nil
}

// loadPackageJSON loads and parses the package.json file
func (jsp *JavaScriptProfiler) loadPackageJSON() error {
	packagePath := filepath.Join(jsp.projectPath, "package.json")
	
	data, err := os.ReadFile(packagePath)
	if err != nil {
		return err
	}
	
	jsp.packageJSON = &PackageJSON{}
	return json.Unmarshal(data, jsp.packageJSON)
}

// detectFrameworkAndBuildTool detects the JavaScript framework and build tool
func (jsp *JavaScriptProfiler) detectFrameworkAndBuildTool() {
	// Detect framework
	if jsp.hasDependency("next") {
		jsp.framework = "Next.js"
	} else if jsp.hasDependency("react") {
		jsp.framework = "React"
	} else if jsp.hasDependency("vue") {
		jsp.framework = "Vue.js"
	} else if jsp.hasDependency("@angular/core") {
		jsp.framework = "Angular"
	} else if jsp.hasDependency("svelte") {
		jsp.framework = "Svelte"
	} else {
		jsp.framework = "Vanilla JavaScript"
	}
	
	// Detect build tool
	if jsp.hasFile("vite.config.js") || jsp.hasFile("vite.config.ts") {
		jsp.buildTool = "Vite"
	} else if jsp.hasFile("webpack.config.js") {
		jsp.buildTool = "Webpack"
	} else if jsp.hasFile("rollup.config.js") {
		jsp.buildTool = "Rollup"
	} else if jsp.hasDependency("parcel") {
		jsp.buildTool = "Parcel"
	} else {
		jsp.buildTool = "Unknown"
	}
}

// hasDependency checks if a dependency exists in package.json
func (jsp *JavaScriptProfiler) hasDependency(name string) bool {
	if jsp.packageJSON.Dependencies != nil {
		if _, exists := jsp.packageJSON.Dependencies[name]; exists {
			return true
		}
	}
	if jsp.packageJSON.DevDependencies != nil {
		if _, exists := jsp.packageJSON.DevDependencies[name]; exists {
			return true
		}
	}
	return false
}

// hasFile checks if a file exists in the project directory
func (jsp *JavaScriptProfiler) hasFile(filename string) bool {
	_, err := os.Stat(filepath.Join(jsp.projectPath, filename))
	return err == nil
}

// InjectPerformanceHooks injects performance monitoring hooks into JavaScript code
func (jsp *JavaScriptProfiler) InjectPerformanceHooks() error {
	hooks := jsp.generatePerformanceHooks()
	
	// Create monitoring script
	monitoringScript := jsp.createMonitoringScript(hooks)
	
	// Write monitoring script to file
	scriptPath := filepath.Join(jsp.projectPath, "pmon-hooks.js")
	if err := os.WriteFile(scriptPath, []byte(monitoringScript), 0644); err != nil {
		return fmt.Errorf("failed to write monitoring script: %w", err)
	}
	
	fmt.Printf("📝 Performance hooks injected: %s\n", scriptPath)
	return nil
}

// generatePerformanceHooks generates JavaScript performance monitoring hooks
func (jsp *JavaScriptProfiler) generatePerformanceHooks() JSPerformanceHooks {
	return JSPerformanceHooks{
		FunctionWrappers: jsp.generateFunctionWrappers(),
		MemoryTracking:   jsp.generateMemoryTracking(),
		LoopMonitoring:   jsp.generateLoopMonitoring(),
		EventListeners:   jsp.generateEventListeners(),
	}
}

// generateFunctionWrappers creates JavaScript function wrapper code
func (jsp *JavaScriptProfiler) generateFunctionWrappers() string {
	return `
// Function performance wrapper
const PMonitor = {
    functions: new Map(),
    
    wrapFunction: function(fn, name) {
        const self = this;
        return function(...args) {
            const start = performance.now();
            const memBefore = performance.memory ? performance.memory.usedJSHeapSize : 0;
            
            let result;
            try {
                result = fn.apply(this, args);
            } catch (error) {
                self.recordFunction(name, performance.now() - start, 0, true);
                throw error;
            }
            
            const end = performance.now();
            const memAfter = performance.memory ? performance.memory.usedJSHeapSize : 0;
            const duration = end - start;
            const memoryDelta = memAfter - memBefore;
            
            self.recordFunction(name, duration, memoryDelta, false);
            
            return result;
        };
    },
    
    recordFunction: function(name, duration, memoryDelta, hasError) {
        if (!this.functions.has(name)) {
            this.functions.set(name, {
                name: name,
                callCount: 0,
                totalTime: 0,
                totalMemory: 0,
                minTime: Infinity,
                maxTime: 0,
                errors: 0,
                lastCalled: null
            });
        }
        
        const metrics = this.functions.get(name);
        metrics.callCount++;
        metrics.totalTime += duration;
        metrics.totalMemory += memoryDelta;
        metrics.minTime = Math.min(metrics.minTime, duration);
        metrics.maxTime = Math.max(metrics.maxTime, duration);
        metrics.lastCalled = new Date();
        
        if (hasError) {
            metrics.errors++;
        }
        
        // Send to Go profiler via HTTP or WebSocket
        this.sendMetrics(name, metrics);
    },
    
    sendMetrics: function(name, metrics) {
        // This would send data to the Go profiler
        if (typeof window !== 'undefined' && window.pmonCollector) {
            window.pmonCollector.recordFunction(name, metrics);
        }
    }
};`
}

// generateMemoryTracking creates JavaScript memory tracking code
func (jsp *JavaScriptProfiler) generateMemoryTracking() string {
	return `
// Memory tracking utilities
const MemoryTracker = {
    snapshots: [],
    maxSnapshots: 100,
    
    takeSnapshot: function() {
        if (!performance.memory) {
            return null;
        }
        
        const snapshot = {
            timestamp: Date.now(),
            usedJSHeapSize: performance.memory.usedJSHeapSize,
            totalJSHeapSize: performance.memory.totalJSHeapSize,
            jsHeapSizeLimit: performance.memory.jsHeapSizeLimit
        };
        
        this.snapshots.push(snapshot);
        
        // Keep only recent snapshots
        if (this.snapshots.length > this.maxSnapshots) {
            this.snapshots.shift();
        }
        
        return snapshot;
    },
    
    getMemoryTrend: function() {
        if (this.snapshots.length < 2) {
            return { trend: 'stable', change: 0 };
        }
        
        const recent = this.snapshots.slice(-10);
        const first = recent[0].usedJSHeapSize;
        const last = recent[recent.length - 1].usedJSHeapSize;
        const change = last - first;
        
        return {
            trend: change > 1024 * 1024 ? 'increasing' : change < -1024 * 1024 ? 'decreasing' : 'stable',
            change: change
        };
    },
    
    startMonitoring: function(interval = 1000) {
        setInterval(() => {
            this.takeSnapshot();
        }, interval);
    }
};`
}

// generateLoopMonitoring creates JavaScript loop monitoring code
func (jsp *JavaScriptProfiler) generateLoopMonitoring() string {
	return `
// Loop performance monitoring
const LoopMonitor = {
    loops: new Map(),
    
    startLoop: function(identifier) {
        return {
            identifier: identifier,
            startTime: performance.now(),
            iterations: 0,
            totalTime: 0,
            minIterTime: Infinity,
            maxIterTime: 0,
            
            startIteration: function() {
                this.iterStartTime = performance.now();
                this.iterMemBefore = performance.memory ? performance.memory.usedJSHeapSize : 0;
            },
            
            endIteration: function() {
                const iterTime = performance.now() - this.iterStartTime;
                const iterMemAfter = performance.memory ? performance.memory.usedJSHeapSize : 0;
                const memoryDelta = iterMemAfter - this.iterMemBefore;
                
                this.iterations++;
                this.totalTime += iterTime;
                this.minIterTime = Math.min(this.minIterTime, iterTime);
                this.maxIterTime = Math.max(this.maxIterTime, iterTime);
                
                // Record iteration metrics
                LoopMonitor.recordIteration(this.identifier, iterTime, memoryDelta);
            },
            
            complete: function() {
                const totalDuration = performance.now() - this.startTime;
                LoopMonitor.recordLoop(this.identifier, {
                    totalIterations: this.iterations,
                    totalTime: totalDuration,
                    averageIterTime: this.totalTime / this.iterations,
                    minIterTime: this.minIterTime,
                    maxIterTime: this.maxIterTime
                });
            }
        };
    },
    
    recordIteration: function(identifier, duration, memoryDelta) {
        // Send iteration data to profiler
        if (typeof window !== 'undefined' && window.pmonCollector) {
            window.pmonCollector.recordIteration(identifier, duration, memoryDelta);
        }
    },
    
    recordLoop: function(identifier, metrics) {
        this.loops.set(identifier, metrics);
        
        // Send loop completion data to profiler
        if (typeof window !== 'undefined' && window.pmonCollector) {
            window.pmonCollector.recordLoop(identifier, metrics);
        }
    }
};`
}

// generateEventListeners creates JavaScript event listener monitoring code
func (jsp *JavaScriptProfiler) generateEventListeners() string {
	return `
// Event listener performance monitoring
const EventMonitor = {
    events: new Map(),
    
    wrapEventListener: function(element, eventType, listener, options) {
        const wrappedListener = function(event) {
            const start = performance.now();
            const memBefore = performance.memory ? performance.memory.usedJSHeapSize : 0;
            
            let result;
            try {
                result = listener.call(this, event);
            } catch (error) {
                EventMonitor.recordEvent(eventType, performance.now() - start, 0, true);
                throw error;
            }
            
            const duration = performance.now() - start;
            const memAfter = performance.memory ? performance.memory.usedJSHeapSize : 0;
            const memoryDelta = memAfter - memBefore;
            
            EventMonitor.recordEvent(eventType, duration, memoryDelta, false);
            
            return result;
        };
        
        element.addEventListener(eventType, wrappedListener, options);
        return wrappedListener;
    },
    
    recordEvent: function(eventType, duration, memoryDelta, hasError) {
        if (!this.events.has(eventType)) {
            this.events.set(eventType, {
                type: eventType,
                count: 0,
                totalTime: 0,
                totalMemory: 0,
                minTime: Infinity,
                maxTime: 0,
                errors: 0
            });
        }
        
        const metrics = this.events.get(eventType);
        metrics.count++;
        metrics.totalTime += duration;
        metrics.totalMemory += memoryDelta;
        metrics.minTime = Math.min(metrics.minTime, duration);
        metrics.maxTime = Math.max(metrics.maxTime, duration);
        
        if (hasError) {
            metrics.errors++;
        }
        
        // Send to profiler
        if (typeof window !== 'undefined' && window.pmonCollector) {
            window.pmonCollector.recordEvent(eventType, metrics);
        }
    }
};`
}

// createMonitoringScript creates the complete monitoring script
func (jsp *JavaScriptProfiler) createMonitoringScript(hooks JSPerformanceHooks) string {
	return fmt.Sprintf(`
// Performance Monitor for %s (%s)
// Generated by pmon CLI tool
// Framework: %s | Build Tool: %s

%s

%s

%s

%s

// Data collector for communication with Go profiler
window.pmonCollector = {
    recordFunction: function(name, metrics) {
        // Send function metrics to Go profiler via HTTP
        fetch('/pmon/function', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name, metrics })
        }).catch(console.error);
    },
    
    recordIteration: function(identifier, duration, memoryDelta) {
        fetch('/pmon/iteration', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ identifier, duration, memoryDelta })
        }).catch(console.error);
    },
    
    recordLoop: function(identifier, metrics) {
        fetch('/pmon/loop', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ identifier, metrics })
        }).catch(console.error);
    },
    
    recordEvent: function(eventType, metrics) {
        fetch('/pmon/event', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ eventType, metrics })
        }).catch(console.error);
    }
};

// Auto-start memory monitoring
MemoryTracker.startMonitoring(1000);

// Framework-specific optimizations
%s

console.log('🚀 Performance Monitor hooks loaded for %s project');
`,
		jsp.packageJSON.Name,
		jsp.packageJSON.Version,
		jsp.framework,
		jsp.buildTool,
		hooks.FunctionWrappers,
		hooks.MemoryTracking,
		hooks.LoopMonitoring,
		hooks.EventListeners,
		jsp.generateFrameworkSpecificCode(),
		jsp.framework)
}

// generateFrameworkSpecificCode generates framework-specific monitoring code
func (jsp *JavaScriptProfiler) generateFrameworkSpecificCode() string {
	switch jsp.framework {
	case "React":
		return jsp.generateReactSpecificCode()
	case "Next.js":
		return jsp.generateNextJSSpecificCode()
	case "Vue.js":
		return jsp.generateVueSpecificCode()
	case "Angular":
		return jsp.generateAngularSpecificCode()
	default:
		return "// No framework-specific optimizations"
	}
}

// generateReactSpecificCode generates React-specific monitoring code
func (jsp *JavaScriptProfiler) generateReactSpecificCode() string {
	return `
// React-specific performance monitoring
if (typeof React !== 'undefined') {
    // Monitor component render times
    const originalCreateElement = React.createElement;
    React.createElement = function(type, props, ...children) {
        if (typeof type === 'function') {
            const componentName = type.displayName || type.name || 'Anonymous';
            return PMonitor.wrapFunction(originalCreateElement, 'React.createElement:' + componentName)
                .call(this, type, props, ...children);
        }
        return originalCreateElement.call(this, type, props, ...children);
    };
    
    console.log('🔥 React performance monitoring enabled');
}`
}

// generateNextJSSpecificCode generates Next.js-specific monitoring code
func (jsp *JavaScriptProfiler) generateNextJSSpecificCode() string {
	return `
// Next.js-specific performance monitoring
if (typeof window !== 'undefined' && window.next) {
    // Monitor page transitions
    const originalPush = window.next.router.push;
    window.next.router.push = function(...args) {
        const start = performance.now();
        return originalPush.apply(this, args).then(result => {
            const duration = performance.now() - start;
            PMonitor.recordFunction('NextJS.router.push', duration, 0, false);
            return result;
        });
    };
    
    console.log('🔥 Next.js performance monitoring enabled');
}`
}

// generateVueSpecificCode generates Vue.js-specific monitoring code
func (jsp *JavaScriptProfiler) generateVueSpecificCode() string {
	return `
// Vue.js-specific performance monitoring
if (typeof Vue !== 'undefined') {
    // Monitor component lifecycle
    Vue.mixin({
        beforeCreate() {
            this._pmonStart = performance.now();
        },
        created() {
            const duration = performance.now() - this._pmonStart;
            const componentName = this.$options.name || 'Anonymous';
            PMonitor.recordFunction('Vue.component.created:' + componentName, duration, 0, false);
        }
    });
    
    console.log('🔥 Vue.js performance monitoring enabled');
}`
}

// generateAngularSpecificCode generates Angular-specific monitoring code
func (jsp *JavaScriptProfiler) generateAngularSpecificCode() string {
	return `
// Angular-specific performance monitoring
if (typeof ng !== 'undefined') {
    // Monitor Angular change detection
    console.log('🔥 Angular performance monitoring enabled');
}`
}

// StartDevelopmentServer starts the development server with profiling
func (jsp *JavaScriptProfiler) StartDevelopmentServer() error {
	// Inject performance hooks first
	if err := jsp.InjectPerformanceHooks(); err != nil {
		return err
	}
	
	// Determine the start command
	startCommand := jsp.getStartCommand()
	if startCommand == "" {
		return fmt.Errorf("no start command found in package.json")
	}
	
	fmt.Printf("🚀 Starting development server with profiling: %s\n", startCommand)
	
	// Start the development server
	parts := strings.Fields(startCommand)
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Dir = jsp.projectPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	return cmd.Start()
}

// getStartCommand determines the appropriate start command
func (jsp *JavaScriptProfiler) getStartCommand() string {
	if jsp.packageJSON.Scripts != nil {
		if _, exists := jsp.packageJSON.Scripts["dev"]; exists {
			return "npm run dev"
		}
		if _, exists := jsp.packageJSON.Scripts["start"]; exists {
			return "npm run start"
		}
		if _, exists := jsp.packageJSON.Scripts["serve"]; exists {
			return "npm run serve"
		}
	}
	return ""
}

// GetFramework returns the detected framework
func (jsp *JavaScriptProfiler) GetFramework() string {
	return jsp.framework
}

// GetBuildTool returns the detected build tool
func (jsp *JavaScriptProfiler) GetBuildTool() string {
	return jsp.buildTool
}

// GetPackageInfo returns package.json information
func (jsp *JavaScriptProfiler) GetPackageInfo() *PackageJSON {
	return jsp.packageJSON
}
