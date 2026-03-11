#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
检查数据库表结构脚本
"""

def main():
    """主函数"""
    print("=" * 50)
    print("检查数据库表结构")
    print("=" * 50)
    
    try:
        from database_config import DatabaseManager
        
        # 创建数据库管理器
        db_manager = DatabaseManager()
        
        # 检查表结构
        with db_manager.get_connection() as conn:
            with conn.cursor() as cursor:
                cursor.execute("SHOW COLUMNS FROM courses")
                columns = cursor.fetchall()
                
                print("📊 courses表结构:")
                for col in columns:
                    field_name = str(col.get('Field', ''))
                    field_type = str(col.get('Type', ''))
                    field_null = str(col.get('Null', ''))
                    field_key = str(col.get('Key', ''))
                    field_default = str(col.get('Default', '')) if col.get('Default') is not None else ''
                    field_extra = str(col.get('Extra', ''))
                    
                    print(f"  {field_name:<25} {field_type:<20} {field_null:<5} {field_key:<5} {field_default:<10} {field_extra}")
        
        return True
        
    except Exception as e:
        print(f"❌ 检查表结构失败: {e}")
        return False

if __name__ == "__main__":
    success = main()
    exit(0 if success else 1)
