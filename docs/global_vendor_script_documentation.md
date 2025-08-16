# vendor-all-services.sh 脚本文档

## 概述

`vendor-all-services.sh` 是一个自动化脚本，用于为项目中的所有Go服务执行依赖管理命令。该脚本会遍历所有服务目录，并为每个服务执行适当的vendor命令，确保依赖包正确同步和管理。

## 功能特点

- 为整个workspace执行`go work vendor`命令
- 遍历`services`目录下的所有服务
- 对每个Go服务执行独立的`go mod vendor`命令（使用`GOWORK=off`确保在独立模式下执行）
- 提供清晰的执行状态反馈，包括成功/失败提示
- 最终再次同步workspace vendor以确保一致性

## 文件位置

脚本位于项目根目录的`scripts`文件夹中：

```
/scripts/vendor-all-services.sh
```

## 使用方法

1. 打开终端并导航到项目根目录
2. 直接运行脚本：

```bash
./scripts/vendor-all-services.sh
```

或者使用完整路径：

```bash
/System/Volumes/Data/webcode/service-edt-plat/scripts/vendor-all-services.sh
```

## 执行流程

脚本执行时会经历以下步骤：

1. 设置工作目录为项目根目录
2. 检查`services`目录是否存在
3. 为整个workspace执行vendor命令
4. 遍历`services`目录下的所有子目录
5. 对于每个包含`go.mod`文件的服务：
   - 进入服务目录
   - 执行`GOWORK=off go mod vendor`命令
   - 显示执行结果
6. 返回项目根目录
7. 再次执行workspace vendor命令以确保同步
8. 显示完成信息

## 输出说明

脚本使用彩色输出以便于区分不同类型的信息：
- 黄色：执行中的操作信息
- 绿色：成功完成的操作
- 红色：失败的操作

## 注意事项

- 脚本必须在项目根目录下运行，或者使用完整路径运行
- 确保已安装Go环境（建议Go 1.21+版本）
- 脚本需要执行权限，如果权限不足，请先运行`chmod +x vendor-all-services.sh`
- 对于非Go项目（没有go.mod文件的目录），脚本会自动跳过

## 常见问题

1. **错误：找不到services目录**
   - 确保在项目根目录下运行脚本，或使用完整路径运行

2. **vendor命令执行失败**
   - 检查Go环境配置
   - 确保服务的go.mod文件有效
   - 可能需要先执行`go mod tidy`清理依赖

3. **权限不足**
   - 运行`chmod +x vendor-all-services.sh`添加执行权限

## 创建日期

2024年8月16日