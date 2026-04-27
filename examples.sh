#!/bin/bash

# =============================================================================
# Product Parser Examples
# Usage: ./examples.sh
# =============================================================================

set -e

echo "╔════════════════════════════════════════════════════════════════╗"
echo "║         Product Parser - Usage Examples & Demonstrations      ║"
echo "╚════════════════════════════════════════════════════════════════╝"
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Build the parser
echo -e "${BLUE}[1/5]${NC} Building parser..."
if [ ! -f "parser" ]; then
    go build -o parser ./cmd
    echo -e "${GREEN}✓ Build successful${NC}\n"
else
    echo -e "${GREEN}✓ Parser already built${NC}\n"
fi

# Example 1: Basic parsing without proxy
echo -e "${BLUE}[2/5]${NC} Example 1: Basic parsing (no proxy, default settings)"
echo "Command: ./parser -verbose -output ./output/example1"
echo "Description: Parse 2 categories with default settings"
echo ""
read -p "Run this example? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    mkdir -p ./output/example1
    ./parser -verbose -output ./output/example1
    echo -e "${GREEN}✓ Results saved to ./output/example1${NC}\n"
fi

# Example 2: Parsing with custom timeout and retries
echo -e "${BLUE}[3/5]${NC} Example 2: Custom timeout and retry settings"
echo "Command: ./parser -timeout 45s -retries 5 -output ./output/example2 -verbose"
echo "Description: Increase timeout to 45s and allow 5 retry attempts"
echo ""
read -p "Run this example? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    mkdir -p ./output/example2
    ./parser -timeout 45s -retries 5 -output ./output/example2 -verbose
    echo -e "${GREEN}✓ Results saved to ./output/example2${NC}\n"
fi

# Example 3: Parsing with proxy
echo -e "${BLUE}[4/5]${NC} Example 3: Parsing with HTTP proxy"
echo "Command: ./parser -proxy http://proxy.example.com:8080 -output ./output/example3"
echo "Description: Use HTTP proxy for requests (replace with real proxy URL)"
echo ""
read -p "Run this example? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    mkdir -p ./output/example3
    # Uncomment and modify the proxy URL
    # ./parser -proxy http://your.proxy.com:8080 -output ./output/example3 -verbose
    echo -e "${YELLOW}⚠ Skipped - please set a real proxy URL in the script${NC}\n"
fi

# Example 4: Different store and city
echo -e "${BLUE}[5/5]${NC} Example 4: Parsing for different location"
echo "Command: ./parser -store 2004000000 -address Санкт-Петербург -output ./output/example4"
echo "Description: Parse products for Saint Petersburg store"
echo ""
read -p "Run this example? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    mkdir -p ./output/example4
    ./parser -store 2004000000 -address "Санкт-Петербург" -output ./output/example4 -verbose
    echo -e "${GREEN}✓ Results saved to ./output/example4${NC}\n"
fi

# Summary
echo "╔════════════════════════════════════════════════════════════════╗"
echo "║                        SUMMARY                                 ║"
echo "╚════════════════════════════════════════════════════════════════╝"
echo ""
echo "✓ Examples completed!"
echo ""
echo "Generated output files:"
echo "  • JSON format: ./output/example*/products_*.json"
echo "  • CSV format:  ./output/example*/products_*.csv"
echo ""
echo "View results:"
echo "  JSON: cat ./output/example1/products_*.json | jq '.'"
echo "  CSV:  cat ./output/example1/products_*.csv"
echo ""
echo "Additional commands you can try:"
echo ""
echo "1. Basic run:"
echo "   ./parser"
echo ""
echo "2. With verbose logging:"
echo "   ./parser -verbose"
echo ""
echo "3. Custom timeout:"
echo "   ./parser -timeout 60s"
echo ""
echo "4. With proxy authentication:"
echo "   ./parser -proxy http://user:pass@proxy.com:8080"
echo ""
echo "5. Custom output directory:"
echo "   ./parser -output ./my_results"
echo ""
echo "6. Help:"
echo "   ./parser -help"
echo ""
echo "For more information, see README.md"
echo ""
