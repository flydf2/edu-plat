#!/bin/bash

# 抓取全部数据的爬虫脚本

echo "🕷️  开始抓取易教网全部数据..."
echo "================================"

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ Go环境未安装，无法运行爬虫"
    exit 1
fi

# 进入项目目录
cd "$(dirname "$0")"

# 备份当前配置
if [ -f .env ]; then
    echo "📋 备份当前配置..."
    cp .env .env.backup
fi

# 使用完整爬取配置
echo "🔧 使用完整爬取配置..."
cp env.full_crawl .env

echo "📊 配置信息:"
echo "   📄 最大爬取页数: 100"
echo "   ⏱️  页面间延迟: 3秒"
echo "   ⏱️  教师间延迟: 2秒"
echo "   🔄 最大重试次数: 3"
echo ""

# 显示预计时间
echo "⏰ 预计爬取时间:"
echo "   假设每页20个教师，100页约2000个教师"
echo "   总延迟时间: 约2-3小时"
echo "   建议在服务器上后台运行"
echo ""

# 询问是否继续
read -p "是否继续抓取全部数据？(y/N): " confirm
if [[ $confirm != [yY] ]]; then
    echo "❌ 用户取消操作"
    if [ -f .env.backup ]; then
        echo "🔄 恢复原配置..."
        mv .env.backup .env
    fi
    exit 0
fi

echo "🚀 开始爬取全部数据..."
echo "💡 提示: 可以使用 Ctrl+C 随时停止，数据会自动保存"
echo ""

# 运行爬虫
go run main.go

# 爬取完成后的统计
echo ""
echo "📊 爬取完成统计:"
echo "================================"

# 查询数据库统计
if command -v mysql &> /dev/null; then
    echo "查询数据库统计..."
    mysql -u root -p12345678 spider_service -e "
    SELECT 
        COUNT(*) as total_teachers,
        COUNT(CASE WHEN gender = '男' THEN 1 END) as male_count,
        COUNT(CASE WHEN gender = '女' THEN 1 END) as female_count,
        COUNT(CASE WHEN university IS NOT NULL AND university != '' THEN 1 END) as with_university,
        COUNT(CASE WHEN salary IS NOT NULL AND salary != '' THEN 1 END) as with_salary
    FROM teachers;
    "
    
    echo ""
    echo "最新爬取的教师:"
    mysql -u root -p12345678 spider_service -e "
    SELECT platform_id, name, gender, university, major, created_at 
    FROM teachers 
    ORDER BY created_at DESC 
    LIMIT 10;
    "
else
    echo "⚠️  MySQL客户端未安装，无法查询统计信息"
fi

# 恢复原配置
if [ -f .env.backup ]; then
    echo ""
    echo "🔄 恢复原配置..."
    mv .env.backup .env
fi

echo ""
echo "🎉 全部数据爬取完成！"
echo "📚 数据已保存到 spider_service.teachers 表"
echo "🔍 可以使用以下命令查看数据:"
echo "   mysql -u root -p12345678 spider_service -e 'SELECT COUNT(*) FROM teachers;'"
echo "   mysql -u root -p12345678 spider_service -e 'SELECT * FROM teachers ORDER BY created_at DESC LIMIT 20;'"
