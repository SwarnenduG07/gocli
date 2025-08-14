# Performance Monitor (pmon)

A CLI tool for monitoring and analyzing performance of local projects across different languages and frameworks.

## Features

- Auto-detect project type (JavaScript, Go, Python, Java)
- Framework-specific analysis (React, Next.js, Vue.js, etc.)
- Multiple analysis types (Build, Runtime, Static, Memory, Network)
- Multiple output formats (Console, JSON, HTML)
- Actionable insights and optimization recommendations
- Detailed CPU and memory monitoring
- Real-time performance tracking

## Installation

```bash
# Clone the repository
git clone https://github.com/ar-ease/performance-monitor.git
cd performance-monitor

# Build the CLI
go build -o pmon

# Make it globally available (optional)
sudo mv pmon /usr/local/bin/
```

## Usage

## Usage

```bash
# Run full analysis (recommended)
./pmon-enhanced -a

# Run specific analysis
./pmon-enhanced -b          # Build performance
./pmon-enhanced -r          # Runtime performance
./pmon-enhanced -s          # Static code analysis
./pmon-enhanced -m          # Memory profiling
./pmon-enhanced -n          # Network analysis

# Output formats
pmon -a --output json       # JSON output
pmon -a --output html       # HTML report

# Advanced options
pmon -a --duration 30s      # Set monitoring duration
pmon -a --watch             # Continuous monitoring
pmon -a --ci                # CI-friendly output
```

## Supported Projects

### JavaScript/Node.js

- ✅ Vanilla JavaScript
- ✅ React
- ✅ Next.js
- ✅ Vue.js
- ✅ Angular
- ✅ Svelte

### Other Languages

- ✅ Go
- ✅ Python
- ✅ Java
- 🔄 More coming soon...

## What We Measure

### Build Performance

- Build time
- Bundle size
- Dependency analysis
- Build warnings/errors

### Runtime Performance

- Startup time
- Memory usage
- CPU utilization
- Performance bottlenecks

### Code Quality

- Lines of code
- Cyclomatic complexity
- Test coverage
- Static analysis issues

### Network Performance

- API response times
- Asset loading times
- Bandwidth usage

## Example Output

```
🚀 Performance Monitor CLI (pmon)
================================
🔍 Detected: JavaScript project
📁 Framework: React
🔧 Build Tool: Vite
📍 Root Path: /path/to/your/project
📦 Dependencies: 42 packages

🚀 Running enhanced performance analysis with detailed system monitoring...

📊 Enhanced Performance Analysis Report
========================================
⏱️  Total Runtime: 10.5s
🖥️  CPU Usage: Current 15.3% | Average 12.8% | Peak 18.7% | Trend: stable
🧠 Memory Usage: Current 25.0% | Average 23.2% | Peak 26.1% (2.2 GB) | Trend: increasing
📊 Load Average: 1min=1.25 | 5min=0.98 | 15min=0.76
🔄 Functions Called: 156 | Slow Functions: 3 | Active Threads: 8
🗑️  GC Pressure: low

📈 Real-Time System Metrics:
  CPU: 15.3% (User: 12.1%, System: 3.2%, IOWait: 0.8%)
  Memory: 25.0% used (2.1 GB / 6.4 GB available)
  Process: 8 threads, 64 FDs, 64.0 MB resident memory
  Go Runtime: 1.0 MB heap, 15432 objects, 2.0% GC CPU

💡 Top Performance Recommendations:
  1. [HIGH] Slow Function: componentRender
     Function has average execution time of 150ms
     Action: Profile and optimize this function's implementation
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
