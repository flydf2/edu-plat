#!/bin/bash

# 脚本功能：为项目中所有的Go服务执行vendor命令
# 适用环境：项目根目录下运行

# 设置工作目录为脚本所在目录的父目录（即项目根目录）
WORKSPACE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && cd .. && pwd)"
SERVICES_DIR="$WORKSPACE_DIR/services"

# 输出颜色设置
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
NC='\033[0m' # 无颜色

# 检查工作目录是否正确
if [ ! -d "$SERVICES_DIR" ]; then
  echo -e "${RED}错误: 找不到services目录，请确保在项目根目录下运行此脚本${NC}"
  exit 1
fi

# 首先为整个workspace执行vendor命令
cd "$WORKSPACE_DIR"
echo -e "${YELLOW}正在为整个workspace执行vendor命令...${NC}"
go work vendor


if [ $? -eq 0 ]; then
  echo -e "${GREEN}✅ Workspace vendor命令执行成功${NC}"
else
  echo -e "${RED}❌ Workspace vendor命令执行失败${NC}"
fi

# 遍历services目录下的所有服务
for service in "$SERVICES_DIR"/*; do
  if [ -d "$service" ]; then
    service_name=$(basename "$service")
    go_mod_file="$service/go.mod"
    
    # 检查是否是Go项目
    if [ -f "$go_mod_file" ]; then
      echo -e "\n${YELLOW}正在为服务 $service_name 执行vendor命令...${NC}"
      cd "$service"
      
      # 使用GOWORK=off确保在独立模式下执行vendor
      GOWORK=off go mod vendor
      go mod tidy
      if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ 服务 $service_name vendor命令执行成功${NC}"
      else
        echo -e "${RED}❌ 服务 $service_name vendor命令执行失败${NC}"
      fi
    else
      echo -e "\n${YELLOW}跳过 $service_name：不是Go项目（未找到go.mod文件）${NC}"
    fi
  fi
done

# 回到工作空间目录
cd "$WORKSPACE_DIR"

# 最后再执行一次workspace vendor以确保同步
if [ -f "go.work" ]; then
  echo -e "\n${YELLOW}最后一次同步workspace vendor...${NC}"
  go work vendor
  
  if [ $? -eq 0 ]; then
    echo -e "${GREEN}✅ Workspace vendor同步完成${NC}"
  else
    echo -e "${RED}❌ Workspace vendor同步失败${NC}"
  fi
fi

echo -e "\n${GREEN}所有服务vendor命令执行完成！${NC}"

exit 0