# ElMessage提示框位置修改记录

## 更新时间
2024年9月27日

## 修改内容
将Element Plus的ElMessage提示框位置从默认的页面顶部居中修改为页面右上角区域。

## 实现细节
1. 在`main.ts`文件中保持Element Plus的基本配置：
   ```javascript
   app.use(ElementPlus, {
     locale: zhCn,
     size: 'default'
   })
   ```

2. 在`global.scss`文件中添加全局样式，直接修改所有ElMessage提示框的位置：
   ```scss
   // ElMessage提示框样式 - 右上角位置
   .el-message {
     left: auto !important;
     right: 20px !important;
     top: 20px !important;
     transform: translateX(0) !important;
     margin-left: 0 !important;
   }
   ```

## 文件结构变更
- 修改: `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/main.ts` - 更新Element Plus配置
- 修改: `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/assets/styles/global.scss` - 添加自定义样式
- 创建: `/System/Volumes/Data/webcode/service-edt-plat/frontend/docs/service_el_message_position_fix.md` - 记录修改内容

## 验证方式
启动开发服务器并触发任意使用ElMessage的操作，观察提示框是否显示在页面右上角区域。