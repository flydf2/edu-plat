#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
数据库初始化脚本
用于创建数据库和表结构
"""

import os
import sys
import time
from pathlib import Path

def main():
    """主函数"""
    print("=" * 60)
    print("学银在线课程爬虫数据库初始化脚本")
    print("=" * 60)
    
    # 检查数据库配置文件
    config_file = Path(__file__).parent / "database.json"
    if not config_file.exists():
        print("📝 创建默认数据库配置文件...")
        try:
            from database_config import create_default_config
            create_default_config()
            print("✅ 配置文件创建完成")
            print(f"📁 配置文件路径: {config_file}")
            print("⚠️  请根据你的MySQL配置修改此文件，然后重新运行此脚本")
            return
        except Exception as e:
            print(f"❌ 创建配置文件失败: {e}")
            return
    
    # 尝试初始化数据库
    try:
        print("🔍 检查数据库依赖...")
        from database_config import DatabaseManager
        
        print("✅ 数据库依赖检查通过")
        
        # 创建数据库管理器
        print("🔧 初始化数据库管理器...")
        db_manager = DatabaseManager()
        
        # 测试连接
        print("🔍 测试数据库连接...")
        if db_manager.test_connection():
            print("✅ 数据库连接成功")
        else:
            print("❌ 数据库连接失败")
            print("请检查数据库配置和连接")
            print("确保MySQL服务正在运行，并且配置信息正确")
            return
        
        # 创建数据库和表结构
        print("🏗️  创建数据库和表结构...")
        if db_manager.create_database():
            print("✅ 数据库和表结构创建成功")
        else:
            print("❌ 数据库和表结构创建失败")
            return
        
        # 显示数据库信息
        print("\n📊 数据库信息:")
        try:
            course_count = db_manager.get_course_count()
            print(f"   课程总数: {course_count}")
            
            # 检查表结构
            with db_manager.get_connection() as conn:
                with conn.cursor() as cursor:
                    cursor.execute("SHOW TABLES")
                    tables = cursor.fetchall()
                    print(f"   数据表数量: {len(tables)}")
                    
                    for table in tables:
                        table_name = list(table.values())[0]
                        cursor.execute(f"SELECT COUNT(*) as count FROM {table_name}")
                        count_result = cursor.fetchone()
                        count = count_result['count'] if count_result else 0
                        print(f"     - {table_name}: {count} 条记录")
                        
        except Exception as e:
            print(f"   获取数据库信息失败: {e}")
        
        print("\n🎉 数据库初始化完成！")
        print("\n下一步:")
        print("1. 运行爬虫: python run_spider.py")
        print("2. 或者使用启动脚本: ./start.sh")
        print("3. 查看数据库: mysql -u root -p xueyin_crawler")
        
    except ImportError as e:
        print(f"❌ 导入数据库模块失败: {e}")
        print("请安装必要的依赖包:")
        print("pip install pymysql cryptography")
        return
    except Exception as e:
        print(f"❌ 数据库初始化失败: {e}")
        print("请检查错误信息并解决问题")
        return

if __name__ == "__main__":
    main()
