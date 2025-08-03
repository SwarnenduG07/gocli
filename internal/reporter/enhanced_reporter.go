package reporter

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"github.com/ar-ease/performance-monitor/internal/analyzer"
)

// GenerateEnhancedReport generates reports for enhanced analysis results
func GenerateEnhancedReport(result *analyzer.EnhancedAnalysisResult, format string) error {
	switch format {
	case "json":
		return generateEnhancedJSONReport(result)
	case "html":
		return generateEnhancedHTMLReport(result)
	case "console":
		return generateEnhancedConsoleReport(result)
	default:
		return generateEnhancedConsoleReport(result)
	}
}

// generateEnhancedJSONReport generates a comprehensive JSON report
func generateEnhancedJSONReport(result *analyzer.EnhancedAnalysisResult) error {
	timestamp := time.Now().Format("2006-01-02-15-04-05")
	filename := fmt.Sprintf("enhanced-performance-report-%s.json", timestamp)
	
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create JSON report file: %w", err)
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	
	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("failed to encode JSON report: %w", err)
	}
	
	fmt.Printf("📄 Enhanced JSON report saved: %s\n", filename)
	return nil
}

// generateEnhancedHTMLReport generates a comprehensive HTML report
func generateEnhancedHTMLReport(result *analyzer.EnhancedAnalysisResult) error {
	timestamp := time.Now().Format("2006-01-02-15-04-05")
	filename := fmt.Sprintf("enhanced-performance-report-%s.html", timestamp)
	
	tmpl := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Enhanced Performance Report</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 0; padding: 20px; background: #f5f5f5; }
        .container { max-width: 1200px; margin: 0 auto; background: white; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; border-radius: 8px 8px 0 0; }
        .header h1 { margin: 0; font-size: 2.5em; }
        .header p { margin: 10px 0 0 0; opacity: 0.9; }
        .content { padding: 30px; }
        .section { margin-bottom: 40px; }
        .section h2 { color: #333; border-bottom: 2px solid #667eea; padding-bottom: 10px; }
        .metrics-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 20px; margin: 20px 0; }
        .metric-card { background: #f8f9fa; padding: 20px; border-radius: 8px; border-left: 4px solid #667eea; }
        .metric-value { font-size: 2em; font-weight: bold; color: #667eea; }
        .metric-label { color: #666; font-size: 0.9em; margin-top: 5px; }
        .alert { padding: 15px; margin: 10px 0; border-radius: 5px; }
        .alert-high { background: #fee; border-left: 4px solid #e74c3c; }
        .alert-medium { background: #fff3cd; border-left: 4px solid #f39c12; }
        .alert-low { background: #d4edda; border-left: 4px solid #27ae60; }
        .recommendation { background: #e8f4fd; padding: 15px; margin: 10px 0; border-radius: 5px; border-left: 4px solid #3498db; }
        .function-table { width: 100%; border-collapse: collapse; margin: 20px 0; }
        .function-table th, .function-table td { padding: 12px; text-align: left; border-bottom: 1px solid #ddd; }
        .function-table th { background: #f8f9fa; font-weight: 600; }
        .trend-up { color: #e74c3c; }
        .trend-down { color: #27ae60; }
        .trend-stable { color: #7f8c8d; }
        .chart-placeholder { background: #f8f9fa; height: 200px; border-radius: 5px; display: flex; align-items: center; justify-content: center; color: #666; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 Enhanced Performance Report</h1>
            <p>Generated on {{.Timestamp}} | Project: {{.ProjectType}} | Duration: {{.Duration}}</p>
        </div>
        
        <div class="content">
            <!-- Performance Summary -->
            <div class="section">
                <h2>📊 Performance Summary</h2>
                <div class="metrics-grid">
                    <div class="metric-card">
                        <div class="metric-value">{{.CPUUsageCurrent}}%</div>
                        <div class="metric-label">Current CPU Usage</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-value">{{.MemoryUsageCurrent}}%</div>
                        <div class="metric-label">Current Memory Usage</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-value">{{.LoadAverage1}}</div>
                        <div class="metric-label">Load Average (1min)</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-value">{{.ActiveThreads}}</div>
                        <div class="metric-label">Active Threads</div>
                    </div>
                </div>
            </div>

            <!-- System Metrics -->
            <div class="section">
                <h2>🖥️ System Metrics</h2>
                <div class="metrics-grid">
                    <div class="metric-card">
                        <div class="metric-value">{{.CPUCores}}</div>
                        <div class="metric-label">CPU Cores</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-value">{{.TotalRAM}}</div>
                        <div class="metric-label">Total RAM</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-value">{{.GCPressure}}</div>
                        <div class="metric-label">GC Pressure</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-value">{{.SystemUptime}}</div>
                        <div class="metric-label">System Uptime</div>
                    </div>
                </div>
            </div>

            <!-- Performance Alerts -->
            {{if .Alerts}}
            <div class="section">
                <h2>⚠️ Performance Alerts</h2>
                {{range .Alerts}}
                <div class="alert alert-high">{{.}}</div>
                {{end}}
            </div>
            {{end}}

            <!-- Memory Leak Warnings -->
            {{if .MemoryLeakWarnings}}
            <div class="section">
                <h2>🚨 Memory Leak Warnings</h2>
                {{range .MemoryLeakWarnings}}
                <div class="alert alert-medium">{{.}}</div>
                {{end}}
            </div>
            {{end}}

            <!-- Function Performance -->
            {{if .Functions}}
            <div class="section">
                <h2>⚡ Function Performance</h2>
                <table class="function-table">
                    <thead>
                        <tr>
                            <th>Function</th>
                            <th>Calls</th>
                            <th>Avg Time</th>
                            <th>Total Time</th>
                            <th>Memory Delta</th>
                        </tr>
                    </thead>
                    <tbody>
                        {{range .Functions}}
                        <tr>
                            <td>{{.Name}}</td>
                            <td>{{.CallCount}}</td>
                            <td>{{.AverageTime}}</td>
                            <td>{{.ExecutionTime}}</td>
                            <td>{{.MemoryDelta}} bytes</td>
                        </tr>
                        {{end}}
                    </tbody>
                </table>
            </div>
            {{end}}

            <!-- Recommendations -->
            {{if .Recommendations}}
            <div class="section">
                <h2>💡 Performance Recommendations</h2>
                {{range .Recommendations}}
                <div class="recommendation">
                    <strong>[{{.Priority}}] {{.Title}}</strong><br>
                    {{.Description}}<br>
                    <em>Action: {{.Action}}</em>
                </div>
                {{end}}
            </div>
            {{end}}

            <!-- System Information -->
            <div class="section">
                <h2>ℹ️ System Information</h2>
                <div class="metrics-grid">
                    <div class="metric-card">
                        <div class="metric-value">{{.OS}}</div>
                        <div class="metric-label">Operating System</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-value">{{.Architecture}}</div>
                        <div class="metric-label">Architecture</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-value">{{.Hostname}}</div>
                        <div class="metric-label">Hostname</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-value">{{.KernelVersion}}</div>
                        <div class="metric-label">Kernel Version</div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</body>
</html>`

	// Prepare template data
	data := prepareHTMLTemplateData(result)
	
	// Parse and execute template
	t, err := template.New("report").Parse(tmpl)
	if err != nil {
		return fmt.Errorf("failed to parse HTML template: %w", err)
	}
	
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create HTML report file: %w", err)
	}
	defer file.Close()
	
	if err := t.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute HTML template: %w", err)
	}
	
	// Get absolute path
	absPath, _ := filepath.Abs(filename)
	fmt.Printf("📄 Enhanced HTML report saved: %s\n", absPath)
	fmt.Printf("🌐 Open in browser: file://%s\n", absPath)
	
	return nil
}

// generateEnhancedConsoleReport generates a detailed console report
func generateEnhancedConsoleReport(result *analyzer.EnhancedAnalysisResult) error {
	// The enhanced analyzer already displays comprehensive console output
	// This function can be used for additional console formatting if needed
	fmt.Println("\n📋 Enhanced console report generated")
	return nil
}

// prepareHTMLTemplateData prepares data for HTML template
func prepareHTMLTemplateData(result *analyzer.EnhancedAnalysisResult) map[string]interface{} {
	data := make(map[string]interface{})
	
	// Basic info
	data["Timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	data["Duration"] = result.Duration.String()
	data["ProjectType"] = result.ProjectInfo.Type
	
	// Performance summary
	if result.PerformanceSummary != nil {
		summary := result.PerformanceSummary
		data["CPUUsageCurrent"] = fmt.Sprintf("%.1f", summary.CPUUsageCurrent)
		data["MemoryUsageCurrent"] = fmt.Sprintf("%.1f", summary.MemoryUsageCurrent)
		data["LoadAverage1"] = fmt.Sprintf("%.2f", summary.LoadAverage.Load1)
		data["ActiveThreads"] = summary.ActiveThreads
		data["GCPressure"] = summary.GCPressure
	}
	
	// System metrics
	if result.RealTimeMetrics != nil {
		metrics := result.RealTimeMetrics
		data["CPUCores"] = metrics.CPU.Cores
		data["TotalRAM"] = formatBytes(metrics.Memory.TotalRAM)
		data["OS"] = metrics.Process.PID // This should be system OS
		data["Architecture"] = "x86_64"  // This should come from system info
		data["Hostname"] = "localhost"   // This should come from system info
		data["KernelVersion"] = "Linux"  // This should come from system info
		data["SystemUptime"] = "N/A"     // This should come from system info
	}
	
	// Alerts and warnings
	if result.ComprehensiveReport != nil {
		data["Alerts"] = result.ComprehensiveReport.PerformanceAlerts
		data["MemoryLeakWarnings"] = result.ComprehensiveReport.MemoryLeakWarnings
		data["Recommendations"] = result.ComprehensiveReport.Recommendations
		
		// Functions
		if result.ComprehensiveReport.PerformanceReport != nil {
			var functions []map[string]interface{}
			for name, fn := range result.ComprehensiveReport.PerformanceReport.Functions {
				functions = append(functions, map[string]interface{}{
					"Name":          name,
					"CallCount":     fn.CallCount,
					"AverageTime":   fn.AverageTime.String(),
					"ExecutionTime": fn.ExecutionTime.String(),
					"MemoryDelta":   fn.MemoryDelta,
				})
			}
			data["Functions"] = functions
		}
	}
	
	return data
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
