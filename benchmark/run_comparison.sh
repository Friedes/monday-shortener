#!/usr/bin/env bash
set -euo pipefail

echo "=== Framework Performance Comparison: Chi vs Gin ==="
echo ""

BENCHTIME="${BENCHTIME:-3s}"
OUTPUT_DIR="results"
mkdir -p "$OUTPUT_DIR"

echo "Running benchmarks with benchtime=$BENCHTIME..."
echo ""

# Run all benchmarks
go test -tags=benchmark -bench=. -benchmem -benchtime="$BENCHTIME" > "$OUTPUT_DIR/all_results.txt" 2>&1

# Extract comparison
echo "=== Results Summary ==="
echo ""
echo "Simple GET:"
grep "BenchmarkSimpleGET" "$OUTPUT_DIR/all_results.txt" | head -2

echo ""
echo "POST with JSON:"
grep "BenchmarkPOST" "$OUTPUT_DIR/all_results.txt" | head -2

echo ""
echo "Path Parameters:"
grep "BenchmarkPathParam" "$OUTPUT_DIR/all_results.txt" | head -2

echo ""
echo "Redirect:"
grep "BenchmarkRedirect" "$OUTPUT_DIR/all_results.txt" | head -2

echo ""
echo "Concurrent Requests:"
grep "BenchmarkConcurrent" "$OUTPUT_DIR/all_results.txt" | head -2

echo ""
echo "JSON Encoding:"
grep "BenchmarkJSONEncoding" "$OUTPUT_DIR/all_results.txt" | head -2

echo ""
echo "Full results saved to: $OUTPUT_DIR/all_results.txt"
echo ""
echo "=== Analysis ==="
echo ""
echo "Key Metrics:"
echo "- ns/op: nanoseconds per operation (lower is better)"
echo "- B/op: bytes allocated per operation (lower is better)"
echo "- allocs/op: number of allocations per operation (lower is better)"
echo ""
echo "To view full results:"
echo "  cat $OUTPUT_DIR/all_results.txt"
