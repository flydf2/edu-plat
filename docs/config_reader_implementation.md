# 配置读取工具实现文档

## 概述

为了实现从 `config.yaml` 文件中动态读取服务配置，创建了配置读取工具，使得所有脚本都能实时获取最新的服务和端口配置。

## 实现内容

### 1. 创建配置读取脚本

**文件**: `scripts/config_reader.sh`

**主要功能**:
- 从 `services/gateway-service/configs/config.yaml` 文件中解析服务配置
- 提供服务名称和端口号的动态查询
- 配置文件验证功能
- 支持生成 shell 数组格式的配置

**核心函数**:
```bash
# 获取所有服务名称
get_all_service_names()

# 获取指定服务的端口
get_service_port(service_name)

# 获取所有服务和端口映射
get_all_services_with_ports()

# 生成服务名称数组
generate_service_names_array()

# 生成服务端口数组  
generate_service_ports_array()

# 验证配置文件
validate_config()

# 初始化动态配置数组
init_dynamic_config()
```

### 2. 修改启动脚本

**文件**: `scripts/start-all-services.sh`

**主要修改**:
1. 导入配置读取工具
2. 在启动时从 `config.yaml` 动态加载配置
3. 修改 `get_service_port` 函数优先使用动态配置
4. 保留静态配置作为备用方案

**修改前**:
```bash
# 硬编码的服务配置
SERVICE_NAMES=("auth-service" "user-service" ...)
SERVICE_PORTS=(8082 8083 ...)
```

**修改后**:
```bash
# 导入配置读取工具
source "$SCRIPT_DIR/config_reader.sh"

# 动态加载配置
if ! init_dynamic_config; then
    # 使用备用静态配置
    SERVICE_NAMES=("auth-service" "user-service" ...)
    SERVICE_PORTS=(8082 8083 ...)
fi
```

## 使用方法

### 配置读取脚本直接使用

```bash
# 查看所有服务配置
./scripts/config_reader.sh list

# 获取特定服务端口
./scripts/config_reader.sh port auth-service

# 获取所有服务名称
./scripts/config_reader.sh names

# 验证配置文件
./scripts/config_reader.sh validate

# 生成配置数组
./scripts/config_reader.sh generate-arrays
```

### 在其他脚本中使用

```bash
# 导入配置读取功能
source "$(dirname "${BASH_SOURCE[0]}")/config_reader.sh"

# 获取服务端口
port=$(get_service_port "auth-service")

# 获取所有服务名称
services=($(get_all_service_names))

# 初始化动态配置
if init_dynamic_config; then
    echo "配置加载成功: ${#SERVICE_NAMES[@]} 个服务"
fi
```

## 技术实现

### YAML 解析

使用 `awk` 脚本解析 YAML 配置文件：

```bash
# 解析服务配置的 awk 脚本
awk '
/^upstream:/ { in_upstream = 1; next }
/^[^ ]/ && in_upstream { in_upstream = 0 }
in_upstream && /^  services:/ { in_services = 1; next }
in_upstream && in_services && /^    [a-zA-Z]/ {
    gsub(/:$/, ""); 
    gsub(/^    /, ""); 
    current_service = $1
    next
}
in_upstream && in_services && current_service && /url:/ {
    if (match($0, /localhost:[0-9]+/)) {
        url = substr($0, RSTART, RLENGTH)
        gsub(/.*localhost:/, "", url)
        print current_service ":" url
    }
    current_service = ""
}
' "$config_file"
```

### 配置文件结构

配置文件位置: `services/gateway-service/configs/config.yaml`

相关配置结构:
```yaml
upstream:
  services:
    auth-service:
      url: http://localhost:8082
      prefix: /api/v1/auth
    user-service:
      url: http://localhost:8083
      prefix: /api/v1/users,/api/v1/teachers,/api/v1/students
    # ... 其他服务
```

## 优势

1. **动态配置**: 无需修改脚本即可更新服务端口配置
2. **统一配置源**: 所有配置来源于同一个 `config.yaml` 文件
3. **向后兼容**: 保留静态配置作为备用方案
4. **配置验证**: 提供配置文件验证功能
5. **易于维护**: 集中化的配置管理

## 配置获取流程

```mermaid
graph TD
    A[脚本启动] --> B[导入 config_reader.sh]
    B --> C[调用 init_dynamic_config]
    C --> D[验证 config.yaml 文件]
    D --> E{验证成功?}
    E -->|是| F[解析服务配置]
    E -->|否| G[使用静态配置]
    F --> H[生成服务数组]
    H --> I[配置加载完成]
    G --> I
```

## 注意事项

1. 确保 `config.yaml` 文件格式正确
2. 服务URL必须包含 `localhost:端口号` 格式
3. 脚本具有读取配置文件的权限
4. 如果配置文件解析失败，会自动回退到静态配置

## 测试验证

```bash
# 验证配置读取功能
./scripts/config_reader.sh validate

# 测试启动脚本状态
./scripts/start-all-services.sh status

# 查看当前配置
./scripts/config_reader.sh list
```

## 修改记录

- **2024-12-19**: 创建配置读取工具，实现动态配置加载功能
- **实现者**: AI Assistant
- **测试状态**: 配置读取功能测试通过，启动脚本集成待进一步测试
