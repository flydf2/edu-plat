#!/bin/bash

echo "🧪 测试数据质量检查功能..."
echo "=================================="

# 编译程序
echo "📦 编译爬虫程序..."
go build eduease_spider.go
if [ $? -eq 0 ]; then
    echo "   ✅ 编译成功"
else
    echo "   ❌ 编译失败"
    exit 1
fi

# 运行爬虫（只爬取1页进行测试）
echo ""
echo "🚀 运行爬虫程序（测试模式）..."
echo "   注意：程序将只爬取第1页进行测试"
echo "   数据质量检查：只有当至少60%的字段有值时才保存数据"
echo ""

# 设置环境变量（可选）
export MAX_PAGES=1

# 运行程序
./eduease_spider

echo ""
echo "✨ 测试完成！"
echo ""
echo "📊 检查数据库中的数据质量："
echo "   mysql -u root -p12345678 spider_service -e 'SELECT COUNT(*) FROM teachers;'"
echo "   mysql -u root -p12345678 spider_service -e 'SELECT name, teacher_id, university, major, subjects FROM teachers ORDER BY created_at DESC LIMIT 5;'"
echo ""
echo "🔍 数据质量检查结果："
echo "   - 只有数据完整性达到60%以上的教师信息才会被保存"
echo "   - 关键字段（姓名、编号、院校、专业、科目）至少要有3个有值"
echo "   - 所有字段中至少60%要有值"
