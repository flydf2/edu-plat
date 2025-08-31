# 申请人ID列显示问题修复

## 问题描述
在`Applications.vue`文件中，"收到的申请"表格中的"申请人ID"列（位于第176-177行）没有显示值。

## 问题原因
通过分析代码和数据结构，发现表格中使用了错误的属性路径：
- 原代码中使用了`prop="applicant.applicant_id"`
- 根据`application.ts`中的`Application`接口定义，`applicant_id`是直接在`Application`对象上的字段，而不是在`applicant`对象内部
- 进一步查看`user.ts`中的`UserInfo`接口定义，确认`applicant`对象（即`UserInfo`类型）中没有`applicant_id`字段，只有`id`字段表示用户ID

## 解决方案
将`applicant.applicant_id`修改为`applicant_id`，正确引用`Application`对象上的`applicant_id`字段。

## 修改内容
```diff
- <el-table-column prop="applicant.applicant_id" label="申请人ID" width="80" />
+ <el-table-column prop="applicant_id" label="申请人ID" width="80" />
```

## 验证
修改后，"申请人ID"列将正确显示申请人的ID值，因为现在正确引用了数据对象中的属性。

## 修改时间
"+new Date().toLocaleString('zh-CN')+"