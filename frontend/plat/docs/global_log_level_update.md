# 全局日志级别更新记录

## 修改概述
将登录成功处理逻辑中的`console.log`语句修改为`console.info`语句，以便用户在浏览器控制台中能够看到`console.info`类型的信息。

## 修改详情
- **修改文件**：<mcfile name="auth.ts" path="/System/Volumes/Data/webcode/service-edt-plat/frontend/src/store/modules/auth.ts"></mcfile>
- **修改内容**：
  ```typescript
  // 修改前
  console.log('登录成功，状态已更新:', this.$state)
  console.log('状态将通过Pinia持久化插件自动保存到localStorage')

  // 修改后
  console.info('登录成功，状态已更新:', this.$state)
  console.info('状态将通过Pinia持久化插件自动保存到localStorage')
  ```
- **修改原因**：满足用户希望在浏览器控制台中看到`console.info`信息的需求。

## 修改时间
"+new Date().toLocaleString()+"

## 影响范围
- 登录成功后的日志输出类型从`log`变为`info`
- 不影响功能逻辑，仅改变日志输出级别