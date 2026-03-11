#!/bin/bash

# 生成测试用 JWT Token 脚本

set -e

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查是否安装了 jwt-cli
if ! command -v jwt-cli &> /dev/null; then
    echo -e "${YELLOW}⚠️  jwt-cli 未安装，使用 Go 程序生成 token${NC}"
    
    # 创建临时的 Go 程序来生成 token
    cat > /tmp/generate_token.go << 'EOF'
package main

import (
    "fmt"
    "time"
    "github.com/golang-jwt/jwt/v5"
)

func main() {
    // 使用配置文件中的密钥
    secret := "your-secret-key"
    
    // 创建 claims
    claims := jwt.MapClaims{
        "user_id": "test-user",
        "service_name": "test-service",
        "exp": time.Now().Add(24 * time.Hour).Unix(),
        "iat": time.Now().Unix(),
        "iss": "trace-service",
        "aud": "trace-service",
    }
    
    // 创建 token
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    
    // 签名
    tokenString, err := token.SignedString([]byte(secret))
    if err != nil {
        panic(err)
    }
    
    fmt.Println(tokenString)
}
EOF

    # 运行 Go 程序生成 token
    cd /tmp
    go mod init token-generator
    go get github.com/golang-jwt/jwt/v5
    go run generate_token.go > /tmp/test_token.txt
    
    # 清理临时文件
    rm -f generate_token.go go.mod go.sum
    
    echo -e "${GREEN}✅ 测试 token 已生成并保存到 /tmp/test_token.txt${NC}"
    echo -e "${YELLOW}使用方法:${NC}"
    echo "export TEST_TOKEN=\$(cat /tmp/test_token.txt)"
    echo "curl -H \"Authorization: Bearer \$TEST_TOKEN\" http://localhost:8097/api/v1/traces"
    
else
    echo -e "${GREEN}✅ 使用 jwt-cli 生成 token${NC}"
    
    # 使用 jwt-cli 生成 token
    jwt-cli encode \
        --secret "your-secret-key" \
        --payload '{"user_id":"test-user","service_name":"test-service","exp":'$(($(date +%s) + 86400))',"iat":'$(date +%s)',"iss":"trace-service","aud":"trace-service"}' \
        > /tmp/test_token.txt
    
    echo -e "${GREEN}✅ 测试 token 已生成并保存到 /tmp/test_token.txt${NC}"
    echo -e "${YELLOW}使用方法:${NC}"
    echo "export TEST_TOKEN=\$(cat /tmp/test_token.txt)"
    echo "curl -H \"Authorization: Bearer \$TEST_TOKEN\" http://localhost:8097/api/v1/traces"
fi

echo ""
echo -e "${YELLOW}📝 注意: 这个 token 仅用于测试，有效期为24小时${NC}"
echo -e "${YELLOW}📝 在生产环境中，请使用真实的用户认证系统${NC}"
