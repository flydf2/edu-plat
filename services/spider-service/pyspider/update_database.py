#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
更新数据库表结构脚本
"""

import os
import sys

def main():
    """主函数"""
    print("=" * 50)
    print("数据库表结构更新脚本")
    print("=" * 50)
    
    try:
        from database_config import DatabaseManager
        
        # 创建数据库管理器
        db_manager = DatabaseManager()
        
        # 读取SQL文件
        sql_file = os.path.join(os.path.dirname(__file__), 'update_table.sql')
        if not os.path.exists(sql_file):
            print(f"❌ SQL文件不存在: {sql_file}")
            return False
        
        with open(sql_file, 'r', encoding='utf-8') as f:
            sql_content = f.read()
        
        # 分割SQL语句
        sql_statements = [stmt.strip() for stmt in sql_content.split(';') if stmt.strip()]
        
        print("🔧 开始更新数据库表结构...")
        
        # 执行SQL语句
        with db_manager.get_connection() as conn:
            with conn.cursor() as cursor:
                for i, statement in enumerate(sql_statements):
                    if statement and not statement.startswith('--'):
                        try:
                            cursor.execute(statement)
                            print(f"✅ 执行SQL {i+1}: {statement[:50]}...")
                        except Exception as e:
                            print(f"⚠️  SQL {i+1} 执行失败: {e}")
                            continue
        
        print("✅ 数据库表结构更新完成")
        
        # 显示更新后的表结构
        print("\n📊 更新后的表结构:")
        with db_manager.get_connection() as conn:
            with conn.cursor() as cursor:
                cursor.execute("DESCRIBE courses")
                columns = cursor.fetchall()
                
                for column in columns:
                    field_name = str(column.get('Field', ''))
                    field_type = str(column.get('Type', ''))
                    field_null = str(column.get('Null', ''))
                    field_key = str(column.get('Key', ''))
                    field_default = str(column.get('Default', '')) if column.get('Default') is not None else ''
                    field_extra = str(column.get('Extra', ''))
                    
                    print(f"  {field_name:<25} {field_type:<20} {field_null:<5} {field_key:<5} {field_default:<10} {field_extra}")
        
        return True
        
    except Exception as e:
        print(f"❌ 更新数据库表结构失败: {e}")
        return False

if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)
