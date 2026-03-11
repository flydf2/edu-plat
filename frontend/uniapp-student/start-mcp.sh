#!/bin/bash

# Start MCP server for Browser-Use tool
echo "Starting MCP server for Browser-Use tool..."

source browser-use-env/bin/activate

browser-use --mcp < mcp-config.json
