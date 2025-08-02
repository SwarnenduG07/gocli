# Comprehensive Performance Profiling with pmon

This document explains how to use the comprehensive performance profiling features of pmon to monitor every aspect of your application's performance during development.

## 🚀 Quick Start

```bash
# Full comprehensive analysis (recommended)
./pmon --deep-profile --realtime

# Function-level profiling only
./pmon --functions --duration 30s

# Loop performance analysis
./pmon --loops --memory

# Real-time dashboard
./pmon --realtime --functions --loops
```

## 📊 Available Profiling Options

### Core Analysis Types
- `--all` / `-a`: Run all standard analysis
- `--build` / `-b`: Build performance analysis
- `--runtime` / `-r`: Runtime performance analysis
- `--memory` / `-m`: Memory profiling
- `--static` / `-s`: Static code analysis
- `--network` / `-n`: Network analysis

### Comprehensive Profiling
- `--deep-profile`: Enable comprehensive deep profiling
- `--functions`: Track function-level performance metrics
- `--loops`: Track loop performance and iteration times
- `--realtime`: Show live performance dashboard

### Output Options
- `--output json`: JSON format output
- `--output html`: HTML report
- `--duration 30s`: Set monitoring duration
- `--watch`: Continuous monitoring

## 🔍 What Gets Measured

### Function-Level Metrics
- **Execution Time**: Total and average execution time per function
- **Call Count**: Number of times each function is called
- **Memory Delta**: Memory allocated/deallocated per function call
- **Min/Max Times**: Fastest and slowest execution times
- **CPU Usage**: CPU time consumed by each function

### Loop Performance
- **Iteration Count**: Total number of loop iterations
- **Average Iteration Time**: Time per iteration
- **Memory per Iteration**: Memory usage per loop iteration
- **Min/Max Iteration Times**: Performance variance analysis
- **Total Loop Time**: Complete loop execution time

### Memory Profiling
- **Heap Usage**: Current heap allocation and system memory
- **Stack Usage**: Stack memory consumption
- **GC Metrics**: Garbage collection frequency and CPU impact
- **Memory Trends**: Memory usage over time
- **Peak Memory**: Maximum memory usage during profiling

### Real-time Metrics
- **Live Dashboard**: Updates every 500ms
- **Top Functions**: Most time-consuming functions
- **Active Loops**: Currently executing loops
- **Memory Usage Bar**: Visual memory consumption
- **Quick Recommendations**: Performance optimization tips

## 🎯 Language-Specific Features

### JavaScript/Node.js Projects
```bash
# Comprehensive JS profiling
./pmon --deep-profile --functions --loops --realtime

# Framework-specific analysis
./pmon --all  # Auto-detects React, Next.js, Vue.js, etc.
```

**Features:**
- Automatic framework detection (React, Next.js, Vue.js, Angular, Svelte)
- Build tool detection (Vite, Webpack, Rollup, Parcel)
- Performance hooks injection
- Component render time tracking
- Bundle size analysis
- Memory leak detection

### Go Projects
```bash
# Go-specific profiling
./pmon --deep-profile --memory --functions

# Goroutine monitoring
./pmon --runtime --realtime
```

**Features:**
- Goroutine tracking
- Memory allocation patterns
- Build time analysis
- Binary size optimization
- Concurrent operation profiling

### Python Projects
```bash
# Python profiling
./pmon --deep-profile --loops --memory

# Import time analysis
./pmon --runtime --functions
```

**Features:**
- Import time tracking
- List comprehension performance
- Memory usage patterns
- Setup/build time analysis

## 📈 Real-time Dashboard

The real-time dashboard provides live updates of your application's performance:

```
🔥 Real-time Performance Monitor
Press Ctrl+C to stop monitoring
================================================================================
🚀 Performance Monitor - Runtime: 45s | Goroutines: 12 | Functions: 23

🧠 Memory Usage:
  Heap Alloc: 45.2 MB | Heap Sys: 67.1 MB | Stack: 2.1 MB | GC: 2.3%
  Heap Usage: [████████████████████████████████████████░░░░░░░░░░] 67.2%

⚡ Top Functions (by total time):
   1. main.processData          | Calls:   1250 | Avg:   125μs | Total:   156ms | Mem: 2.1KB
   2. api.handleRequest         | Calls:    450 | Avg:   89μs  | Total:    40ms | Mem: 1.5KB
   3. db.queryUsers             | Calls:     23 | Avg:  1.2ms  | Total:    28ms | Mem: 4.2KB

🔄 Active Loops:
   1. data_processing          | Iters:     1000 | Avg:   45μs  | Total:    45ms | Mem/Iter: 256B
   2. user_validation          | Iters:      450 | Avg:   12μs  | Total:     5ms | Mem/Iter: 128B

💻 CPU Metrics:
  Usage: 12.5% | User: 8.2% | System: 4.3% | Idle: 87.5%
  CPU Usage: [████████████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░] 12.5%

💡 Quick Recommendations:
  • Function 'processData' is slow (avg: 125μs)
  • High memory usage detected - consider memory optimization
```

## 🔧 Advanced Usage Examples

### 1. Comprehensive Development Monitoring
```bash
# Monitor everything during development
./pmon --deep-profile --realtime --functions --loops --memory --duration 60s
```

### 2. Function Performance Analysis
```bash
# Focus on function-level performance
./pmon --functions --output json > function_report.json
```

### 3. Memory Leak Detection
```bash
# Long-running memory analysis
./pmon --memory --watch --duration 300s
```

### 4. Loop Optimization
```bash
# Identify slow loops
./pmon --loops --realtime --duration 30s
```

### 5. CI/CD Integration
```bash
# Generate reports for CI
./pmon --all --ci --output json > performance_report.json
```

## 📄 Report Formats

### Console Output (Default)
Human-readable output with colors and formatting.

### JSON Output
```json
{
  "performance_report": {
    "functions": {
      "main.processData": {
        "name": "main.processData",
        "execution_time": 156000000,
        "call_count": 1250,
        "memory_delta": 2150,
        "average_time": 124800,
        "min_time": 89000,
        "max_time": 245000
      }
    },
    "memory": {
      "current": {
        "heap_alloc": 47448064,
        "heap_sys": 70254592,
        "stack_inuse": 2195456,
        "num_gc": 15,
        "gc_cpu_fraction": 0.023
      }
    },
    "recommendations": [
      "Function 'processData' has high average execution time (124.8μs). Consider optimization.",
      "High memory usage detected. Consider memory optimization strategies."
    ]
  }
}
```

### HTML Output
Interactive HTML report with charts and graphs.

## 🎛️ Configuration Options

### Duration Settings
```bash
--duration 10s    # 10 seconds
--duration 2m     # 2 minutes
--duration 1h     # 1 hour
```

### Output Formats
```bash
--output console  # Default console output
--output json     # JSON format
--output html     # HTML report
```

### Monitoring Modes
```bash
--watch          # Continuous monitoring
--realtime       # Live dashboard
--ci             # CI-friendly output
```

## 🚨 Performance Impact

The profiling system is designed to have minimal impact on your application:

- **Function Profiling**: ~1-5μs overhead per function call
- **Loop Profiling**: ~0.5μs overhead per iteration
- **Memory Tracking**: ~100μs overhead per snapshot
- **Real-time Dashboard**: Updates every 500ms (configurable)

## 🔍 Troubleshooting

### Common Issues

1. **High Memory Usage During Profiling**
   ```bash
   # Reduce history size
   ./pmon --deep-profile --duration 30s  # Shorter duration
   ```

2. **Too Much Output**
   ```bash
   # Focus on specific metrics
   ./pmon --functions --output json | jq '.performance_report.functions'
   ```

3. **Performance Impact**
   ```bash
   # Lighter profiling
   ./pmon --runtime --memory  # Skip function-level profiling
   ```

## 📚 Integration Examples

### With Your Application Code

#### Go Example
```go
// Wrap critical functions
profiler.ProfileFunction("critical_operation", func() {
    // Your critical code here
})

// Profile loops
profiler.ProfileLoop("data_processing", func(i int64) bool {
    // Process item i
    return i < totalItems
})
```

#### JavaScript Example
```javascript
// Auto-injected by pmon
const wrappedFunction = PMonitor.wrapFunction(myFunction, 'myFunction');

// Manual loop profiling
const loop = LoopMonitor.startLoop('data_processing');
for (let i = 0; i < items.length; i++) {
    loop.startIteration();
    processItem(items[i]);
    loop.endIteration();
}
loop.complete();
```

This comprehensive profiling system gives you complete visibility into your application's performance, helping you identify bottlenecks, optimize critical paths, and ensure optimal performance during development.
