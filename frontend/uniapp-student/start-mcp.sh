#!/bin/bash

# Start MCP server for Browser-Use tool
echo "Starting MCP server for Browser-Use tool..."

source browser-use-env/bin/activate

python3 mcp-server.py
