#!/bin/bash
set -e
cd /System/Volumes/Data/webcode/service-edt-plat/services/user-service
 echo "Building user-service..."
 go build -tags debug -o cmd/http/__debug_bin ./cmd/http/main.go
 if [ $? -eq 0 ]; then
   echo "Build successful!"
 else
   echo "Build failed!"
   exit 1
 fi