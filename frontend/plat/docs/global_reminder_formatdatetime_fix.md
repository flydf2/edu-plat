# 修复 Reminder.vue 中 formatDateTime 函数重复声明的问题

## 问题描述
在 `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/reminder/Reminder.vue` 文件中，`formatDateTime` 函数被重复声明，导致编译错误：

```
[plugin:vite:vue] [vue/compiler-sfc] Identifier 'formatDateTime' has already been declared. (512:6)
```

## 问题定位
通过搜索发现，`formatDateTime` 函数在文件中被声明了两次：
1. 第 243 行: `const formatDateTime = (dateStr: string) => {...}`
2. 第 685 行: `const formatDateTime = (dateString: string) => {...}`

两个函数的实现几乎相同，只是参数名称不同。

## 解决方案
删除第 685 行的重复声明。两个函数的功能相同，保留第 243 行的原始实现。

## 修改记录
```diff
- // 格式化日期时间
- const formatDateTime = (dateString: string) => {
-   if (!dateString) return '';
-   const date = new Date(dateString);
-   return date.toLocaleString('zh-CN', {
-     year: 'numeric',
-     month: '2-digit',
-     day: '2-digit',
-     hour: '2-digit',
-     minute: '2-digit'
-   });
- }
+ // 已移除重复的formatDateTime函数声明
```

## 验证
修改后，编译错误消失，日历功能正常工作。