#!/bin/bash

echo "🚀 Enhanced Performance Monitor Demo"
echo "===================================="
echo ""

echo "📊 1. Basic Enhanced Analysis (5 seconds)"
echo "----------------------------------------"
./pmon-enhanced -a --duration 5s
echo ""

echo "📈 2. Memory-Focused Analysis with Leak Detection"
echo "------------------------------------------------"
./pmon-enhanced -m --duration 3s
echo ""

echo "🖥️  3. CPU-Focused Runtime Analysis"
echo "-----------------------------------"
./pmon-enhanced -r --duration 3s
echo ""

echo "📄 4. Generating Comprehensive JSON Report"
echo "------------------------------------------"
./pmon-enhanced -a --duration 4s --output json
echo ""

echo "🌐 5. Generating Interactive HTML Report"
echo "----------------------------------------"
./pmon-enhanced -a --duration 4s --output html
echo ""

echo "📋 6. Available Reports:"
echo "----------------------"
ls -la enhanced-performance-report-*.json | tail -2
ls -la enhanced-performance-report-*.html | tail -2
echo ""

echo "✅ Demo Complete!"
echo ""
echo "🔍 Key Features Demonstrated:"
echo "  • Real-time CPU monitoring with detailed breakdowns"
echo "  • Comprehensive memory tracking and leak detection"
echo "  • System-wide performance metrics"
echo "  • Process-level resource monitoring"
echo "  • Intelligent performance recommendations"
echo "  • Multiple output formats (Console, JSON, HTML)"
echo ""
echo "📖 For detailed documentation, see: ENHANCED_MONITORING.md"
