#!/usr/bin/env python3
"""
MCP server for Browser-Use tool
This script runs a JSON-RPC server that interfaces with the Browser-Use tool
"""

import json
import sys
import subprocess
import os

class MCPServer:
    def __init__(self):
        self.browser_use_env = os.path.join(os.path.dirname(__file__), "browser-use-env")
        self.activate_script = os.path.join(self.browser_use_env, "bin", "activate")
    
    def run_browser_command(self, command, args=None, options=None):
        """Run a browser command using the Browser-Use tool"""
        if args is None:
            args = []
        if options is None:
            options = {}
        
        # Build the browser-use command
        cmd = ["bash", "-c", f"source {self.activate_script} && browser-use"]
        
        # Add options
        if options.get("browser"):
            cmd.append(f"--browser={options['browser']}")
        if options.get("headed"):
            cmd.append("--headed")
        if options.get("session"):
            cmd.append(f"--session={options['session']}")
        
        # Add command and arguments
        cmd.append(command)
        cmd.extend(args)
        
        try:
            result = subprocess.run(cmd, capture_output=True, text=True, check=True)
            return {
                "success": True,
                "output": result.stdout,
                "error": result.stderr
            }
        except subprocess.CalledProcessError as e:
            return {
                "success": False,
                "output": e.stdout,
                "error": e.stderr
            }
    
    def handle_request(self, request):
        """Handle an MCP request"""
        try:
            # Parse the request
            data = json.loads(request)
            
            # Get the method and parameters
            method = data.get("method")
            params = data.get("params", {})
            
            # Handle the request
            if method == "browser_use":
                command = params.get("command")
                args = params.get("args")
                options = params.get("options")
                
                result = self.run_browser_command(command, args, options)
                
                return {
                    "jsonrpc": "2.0",
                    "id": data.get("id"),
                    "result": result
                }
            else:
                return {
                    "jsonrpc": "2.0",
                    "id": data.get("id"),
                    "error": {
                        "code": -32601,
                        "message": f"Method not found: {method}"
                    }
                }
        except json.JSONDecodeError:
            return {
                "jsonrpc": "2.0",
                "id": None,
                "error": {
                    "code": -32700,
                    "message": "Invalid JSON"
                }
            }
        except Exception as e:
            return {
                "jsonrpc": "2.0",
                "id": data.get("id"),
                "error": {
                    "code": -32603,
                    "message": f"Internal error: {str(e)}"
                }
            }
    
    def run(self):
        """Run the MCP server"""
        print("MCP server for Browser-Use tool started")
        print("Listening for JSON-RPC requests...")
        
        while True:
            try:
                # Read request from stdin
                request = sys.stdin.readline()
                if not request:
                    break
                
                # Handle the request
                response = self.handle_request(request)
                
                # Write response to stdout
                print(json.dumps(response))
                sys.stdout.flush()
            except KeyboardInterrupt:
                break
            except Exception as e:
                print(f"Error: {str(e)}", file=sys.stderr)

if __name__ == "__main__":
    server = MCPServer()
    server.run()
