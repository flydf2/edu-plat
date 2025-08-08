#!/bin/bash
# 路径
SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$SCRIPT_DIR"
$SCRIPT_DIR/start-all-services.sh stop
$SCRIPT_DIR/start-all-services.sh status