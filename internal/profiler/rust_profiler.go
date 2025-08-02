package profiler

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// RustProfiler handles Rust-specific profiling
type RustProfiler struct {
	profiler     *PerformanceProfiler
	projectPath  string
	cargoToml    *CargoToml
	rustVersion  string
	cargoVersion string
	framework    string
	buildType    string
}

// CargoToml represents Cargo.toml structure
type CargoToml struct {
	Package struct {
		Name    string `toml:"name"`
		Version string `toml:"version"`
		Edition string `toml:"edition"`
	} `toml:"package"`
	Dependencies    map[string]interface{} `toml:"dependencies"`
	DevDependencies map[string]interface{} `toml:"dev-dependencies"`
	BuildDependencies map[string]interface{} `toml:"build-dependencies"`
}

// NewRustProfiler creates a new Rust profiler
func NewRustProfiler(profiler *PerformanceProfiler, projectPath string) (*RustProfiler, error) {
	rp := &RustProfiler{
		profiler:    profiler,
		projectPath: projectPath,
	}
	
	// Detect Rust and Cargo versions
	rp.detectVersions()
	
	// Load Cargo.toml
	if err := rp.loadCargoToml(); err != nil {
		return nil, fmt.Errorf("failed to load Cargo.toml: %w", err)
	}
	
	// Detect framework and build type
	rp.detectFrameworkAndBuildType()
	
	return rp, nil
}

// detectVersions detects Rust and Cargo versions
func (rp *RustProfiler) detectVersions() {
	// Rust version
	cmd := exec.Command("rustc", "--version")
	output, err := cmd.Output()
	if err != nil {
		rp.rustVersion = "unknown"
	} else {
		rp.rustVersion = strings.TrimSpace(string(output))
	}
	
	// Cargo version
	cmd = exec.Command("cargo", "--version")
	output, err = cmd.Output()
	if err != nil {
		rp.cargoVersion = "unknown"
	} else {
		rp.cargoVersion = strings.TrimSpace(string(output))
	}
}

// loadCargoToml loads and parses Cargo.toml
func (rp *RustProfiler) loadCargoToml() error {
	cargoPath := filepath.Join(rp.projectPath, "Cargo.toml")
	
	// For simplicity, we'll parse basic info manually
	// In a real implementation, you'd use a TOML parser
	data, err := os.ReadFile(cargoPath)
	if err != nil {
		return err
	}
	
	// Basic parsing (simplified)
	rp.cargoToml = &CargoToml{
		Dependencies:    make(map[string]interface{}),
		DevDependencies: make(map[string]interface{}),
	}
	
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "name = ") {
			rp.cargoToml.Package.Name = strings.Trim(strings.Split(line, "=")[1], " \"")
		} else if strings.HasPrefix(line, "version = ") {
			rp.cargoToml.Package.Version = strings.Trim(strings.Split(line, "=")[1], " \"")
		}
	}
	
	return nil
}

// detectFrameworkAndBuildType detects Rust framework and build type
func (rp *RustProfiler) detectFrameworkAndBuildType() {
	cargoContent, _ := os.ReadFile(filepath.Join(rp.projectPath, "Cargo.toml"))
	content := string(cargoContent)
	
	// Detect framework
	if strings.Contains(content, "actix-web") {
		rp.framework = "Actix Web"
	} else if strings.Contains(content, "warp") {
		rp.framework = "Warp"
	} else if strings.Contains(content, "rocket") {
		rp.framework = "Rocket"
	} else if strings.Contains(content, "axum") {
		rp.framework = "Axum"
	} else if strings.Contains(content, "tokio") {
		rp.framework = "Tokio"
	} else if strings.Contains(content, "async-std") {
		rp.framework = "Async-std"
	} else if strings.Contains(content, "tauri") {
		rp.framework = "Tauri"
	} else if strings.Contains(content, "yew") {
		rp.framework = "Yew"
	} else if strings.Contains(content, "bevy") {
		rp.framework = "Bevy"
	} else {
		rp.framework = "Rust"
	}
	
	// Detect build type
	if rp.hasFile("src/main.rs") {
		rp.buildType = "Binary"
	} else if rp.hasFile("src/lib.rs") {
		rp.buildType = "Library"
	} else {
		rp.buildType = "Unknown"
	}
}

// hasFile checks if file exists
func (rp *RustProfiler) hasFile(filename string) bool {
	_, err := os.Stat(filepath.Join(rp.projectPath, filename))
	return err == nil
}

// InjectRustProfilingHooks creates Rust profiling code
func (rp *RustProfiler) InjectRustProfilingHooks() error {
	profilingCode := rp.generateRustProfilingCode()
	
	// Create profiler module
	profilerDir := filepath.Join(rp.projectPath, "src", "profiler")
	os.MkdirAll(profilerDir, 0755)
	
	modPath := filepath.Join(profilerDir, "mod.rs")
	if err := os.WriteFile(modPath, []byte(profilingCode), 0644); err != nil {
		return fmt.Errorf("failed to write Rust profiling code: %w", err)
	}
	
	// Create Cargo.toml additions
	cargoAdditions := rp.generateCargoAdditions()
	additionsPath := filepath.Join(rp.projectPath, "profiler-dependencies.toml")
	if err := os.WriteFile(additionsPath, []byte(cargoAdditions), 0644); err != nil {
		return fmt.Errorf("failed to write Cargo additions: %w", err)
	}
	
	fmt.Printf("🦀 Rust profiling hooks injected: %s\n", modPath)
	fmt.Printf("📦 Add dependencies from: %s\n", additionsPath)
	return nil
}

// generateRustProfilingCode creates comprehensive Rust profiling code
func (rp *RustProfiler) generateRustProfilingCode() string {
	return fmt.Sprintf(`//! Rust Performance Profiler for %s (%s)
//! Rust Version: %s | Framework: %s | Build Type: %s
//! Generated by pmon CLI tool

use std::collections::HashMap;
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant, SystemTime, UNIX_EPOCH};
use std::thread;
use sysinfo::{System, SystemExt, ProcessExt, PidExt};

#[derive(Debug, Clone)]
pub struct FunctionMetrics {
    pub name: String,
    pub calls: u64,
    pub total_time: Duration,
    pub min_time: Duration,
    pub max_time: Duration,
    pub total_memory: i64,
}

#[derive(Debug, Clone)]
pub struct MemorySnapshot {
    pub timestamp: u64,
    pub rss_memory: u64,
    pub virtual_memory: u64,
    pub cpu_usage: f32,
}

#[derive(Debug, Clone)]
pub struct LoopMetrics {
    pub name: String,
    pub iterations: u64,
    pub total_time: Duration,
    pub avg_time: Duration,
}

pub struct RustProfiler {
    functions: Arc<Mutex<HashMap<String, FunctionMetrics>>>,
    memory_snapshots: Arc<Mutex<Vec<MemorySnapshot>>>,
    loops: Arc<Mutex<HashMap<String, LoopMetrics>>>,
    start_time: Instant,
    is_running: Arc<Mutex<bool>>,
    system: Arc<Mutex<System>>,
}

impl RustProfiler {
    pub fn new() -> Self {
        Self {
            functions: Arc::new(Mutex::new(HashMap::new())),
            memory_snapshots: Arc::new(Mutex::new(Vec::new())),
            loops: Arc::new(Mutex::new(HashMap::new())),
            start_time: Instant::now(),
            is_running: Arc::new(Mutex::new(false)),
            system: Arc::new(Mutex::new(System::new_all())),
        }
    }
    
    pub fn start(&self) {
        let mut running = self.is_running.lock().unwrap();
        if *running {
            return;
        }
        *running = true;
        
        println!("🚀 Rust Profiler started");
        
        // Start background monitoring
        let snapshots = Arc::clone(&self.memory_snapshots);
        let system = Arc::clone(&self.system);
        let is_running = Arc::clone(&self.is_running);
        
        thread::spawn(move || {
            while *is_running.lock().unwrap() {
                let mut sys = system.lock().unwrap();
                sys.refresh_all();
                
                if let Some(process) = sys.processes().values().find(|p| p.pid().as_u32() == std::process::id()) {
                    let snapshot = MemorySnapshot {
                        timestamp: SystemTime::now()
                            .duration_since(UNIX_EPOCH)
                            .unwrap()
                            .as_secs(),
                        rss_memory: process.memory(),
                        virtual_memory: process.virtual_memory(),
                        cpu_usage: process.cpu_usage(),
                    };
                    
                    let mut snapshots = snapshots.lock().unwrap();
                    snapshots.push(snapshot);
                    
                    // Keep only recent snapshots
                    if snapshots.len() > 1000 {
                        snapshots.remove(0);
                    }
                }
                
                thread::sleep(Duration::from_secs(1));
            }
        });
    }
    
    pub fn stop(&self) {
        let mut running = self.is_running.lock().unwrap();
        if !*running {
            return;
        }
        *running = false;
        
        println!("🛑 Rust Profiler stopped");
        self.generate_report();
    }
    
    pub fn profile_function<F, R>(&self, name: &str, func: F) -> R
    where
        F: FnOnce() -> R,
    {
        let start_time = Instant::now();
        let start_memory = self.get_memory_usage();
        
        let result = func();
        
        let duration = start_time.elapsed();
        let end_memory = self.get_memory_usage();
        let memory_delta = end_memory as i64 - start_memory as i64;
        
        // Update function metrics
        let mut functions = self.functions.lock().unwrap();
        let metrics = functions.entry(name.to_string()).or_insert(FunctionMetrics {
            name: name.to_string(),
            calls: 0,
            total_time: Duration::new(0, 0),
            min_time: Duration::from_secs(u64::MAX),
            max_time: Duration::new(0, 0),
            total_memory: 0,
        });
        
        metrics.calls += 1;
        metrics.total_time += duration;
        metrics.total_memory += memory_delta;
        
        if duration < metrics.min_time {
            metrics.min_time = duration;
        }
        if duration > metrics.max_time {
            metrics.max_time = duration;
        }
        
        println!("⚡ Function: {} | Duration: {:.2}ms | Memory: {}KB", 
                name, 
                duration.as_secs_f64() * 1000.0,
                memory_delta / 1024);
        
        result
    }
    
    pub fn profile_loop<F>(&self, name: &str, mut func: F) 
    where
        F: FnMut() -> bool,
    {
        let start_time = Instant::now();
        let mut iterations = 0u64;
        
        while func() {
            iterations += 1;
        }
        
        let total_time = start_time.elapsed();
        let avg_time = if iterations > 0 {
            total_time / iterations as u32
        } else {
            Duration::new(0, 0)
        };
        
        let loop_metrics = LoopMetrics {
            name: name.to_string(),
            iterations,
            total_time,
            avg_time,
        };
        
        let mut loops = self.loops.lock().unwrap();
        loops.insert(name.to_string(), loop_metrics);
        
        println!("🔄 Loop: {} | Iterations: {} | Total: {:.2}ms | Avg: {:.2}μs",
                name,
                iterations,
                total_time.as_secs_f64() * 1000.0,
                avg_time.as_secs_f64() * 1_000_000.0);
    }
    
    fn get_memory_usage(&self) -> u64 {
        let mut sys = self.system.lock().unwrap();
        sys.refresh_all();
        
        if let Some(process) = sys.processes().values().find(|p| p.pid().as_u32() == std::process::id()) {
            process.memory()
        } else {
            0
        }
    }
    
    pub fn force_gc(&self) {
        // Rust doesn't have a traditional GC, but we can drop unused memory
        println!("🗑️  Rust: Memory management is automatic (no GC to force)");
    }
    
    fn generate_report(&self) {
        let total_runtime = self.start_time.elapsed();
        
        let functions = self.functions.lock().unwrap().clone();
        let memory_snapshots = self.memory_snapshots.lock().unwrap().clone();
        let loops = self.loops.lock().unwrap().clone();
        
        let report = serde_json::json!({
            "rust_version": "%s",
            "framework": "%s",
            "build_type": "%s",
            "total_runtime_ms": total_runtime.as_millis(),
            "functions": functions,
            "memory_snapshots": memory_snapshots,
            "loops": loops,
            "summary": {
                "functions_tracked": functions.len(),
                "loops_tracked": loops.len(),
                "memory_snapshots": memory_snapshots.len(),
                "peak_memory": memory_snapshots.iter().map(|s| s.rss_memory).max().unwrap_or(0)
            }
        });
        
        if let Ok(report_json) = serde_json::to_string_pretty(&report) {
            std::fs::write("rust-performance-report.json", report_json)
                .expect("Failed to write performance report");
        }
        
        println!("📄 Rust performance report saved: rust-performance-report.json");
        
        // Print summary
        println!("\n📊 Performance Summary:");
        println!("  Total Runtime: {:.2}s", total_runtime.as_secs_f64());
        println!("  Functions Tracked: {}", functions.len());
        println!("  Loops Tracked: {}", loops.len());
        println!("  Memory Snapshots: {}", memory_snapshots.len());
        
        if let Some(peak_memory) = memory_snapshots.iter().map(|s| s.rss_memory).max() {
            println!("  Peak Memory: {}MB", peak_memory / 1024 / 1024);
        }
    }
}

// Global profiler instance
lazy_static::lazy_static! {
    pub static ref RUST_PROFILER: RustProfiler = RustProfiler::new();
}

// Convenience macros
#[macro_export]
macro_rules! profile_function {
    ($name:expr, $func:expr) => {
        RUST_PROFILER.profile_function($name, || $func)
    };
}

#[macro_export]
macro_rules! profile_loop {
    ($name:expr, $condition:expr, $body:expr) => {
        RUST_PROFILER.profile_loop($name, || {
            if $condition {
                $body;
                true
            } else {
                false
            }
        });
    };
}

// Auto-start profiling
pub fn init_profiler() {
    RUST_PROFILER.start();
    
    // Register cleanup on exit
    std::panic::set_hook(Box::new(|_| {
        RUST_PROFILER.stop();
    }));
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::thread;
    
    #[test]
    fn test_function_profiling() {
        let profiler = RustProfiler::new();
        profiler.start();
        
        let result = profiler.profile_function("test_function", || {
            thread::sleep(Duration::from_millis(10));
            42
        });
        
        assert_eq!(result, 42);
        profiler.stop();
    }
    
    #[test]
    fn test_loop_profiling() {
        let profiler = RustProfiler::new();
        profiler.start();
        
        let mut counter = 0;
        profiler.profile_loop("test_loop", || {
            counter += 1;
            counter < 10
        });
        
        assert_eq!(counter, 10);
        profiler.stop();
    }
}
`, rp.cargoToml.Package.Name, rp.cargoToml.Package.Version, rp.rustVersion, rp.framework, rp.buildType, rp.rustVersion, rp.framework, rp.buildType)
}

// generateCargoAdditions creates Cargo.toml dependencies for profiling
func (rp *RustProfiler) generateCargoAdditions() string {
	return `# Add these dependencies to your Cargo.toml for profiling support

[dependencies]
serde = { version = "1.0", features = ["derive"] }
serde_json = "1.0"
sysinfo = "0.29"
lazy_static = "1.4"

[dev-dependencies]
criterion = "0.5"  # For benchmarking

# Optional: For more advanced profiling
# pprof = { version = "0.12", features = ["flamegraph", "protobuf-codec"] }
# tokio = { version = "1.0", features = ["macros", "rt-multi-thread"] }  # If using async

# Example usage in your main.rs or lib.rs:
# 
# mod profiler;
# use profiler::*;
# 
# fn main() {
#     init_profiler();
#     
#     // Your code here
#     let result = profile_function!("my_function", {
#         // Your function code
#         42
#     });
#     
#     // Loop profiling
#     let mut i = 0;
#     profile_loop!("my_loop", i < 100, {
#         i += 1;
#         // Loop body
#     });
# }
`
}

// GetFramework returns detected framework
func (rp *RustProfiler) GetFramework() string {
	return rp.framework
}

// GetRustVersion returns Rust version
func (rp *RustProfiler) GetRustVersion() string {
	return rp.rustVersion
}

// GetCargoVersion returns Cargo version
func (rp *RustProfiler) GetCargoVersion() string {
	return rp.cargoVersion
}

// GetBuildType returns build type
func (rp *RustProfiler) GetBuildType() string {
	return rp.buildType
}
