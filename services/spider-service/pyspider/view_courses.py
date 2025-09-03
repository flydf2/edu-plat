#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
查看数据库中的课程数据脚本
"""

def main():
    """主函数"""
    print("=" * 50)
    print("查看数据库中的课程数据")
    print("=" * 50)
    
    try:
        from database_config import DatabaseManager
        
        # 创建数据库管理器
        db_manager = DatabaseManager()
        
        # 查询最新的课程数据
        with db_manager.get_connection() as conn:
            with conn.cursor() as cursor:
                cursor.execute("""
                    SELECT course_id, course_name, course_introduction, 
                           course_chapters, course_period, course_hours, 
                           course_status, course_team, course_url
                    FROM courses 
                    ORDER BY created_at DESC 
                    LIMIT 3
                """)
                courses = cursor.fetchall()
                
                print(f"📊 找到 {len(courses)} 门课程:")
                print("=" * 80)
                
                for i, course in enumerate(courses, 1):
                    print(f"🎯 课程 {i}:")
                    print(f"  课程ID: {course.get('course_id', 'N/A')}")
                    print(f"  课程名称: {course.get('course_name', 'N/A')}")
                    print(f"  课程URL: {course.get('course_url', 'N/A')}")
                    
                    # 课程简介
                    intro = course.get('course_introduction', '')
                    if intro:
                        print(f"  课程简介: {intro[:100]}...")
                    else:
                        print(f"  课程简介: 无")
                    
                    # 课程章节
                    chapters = course.get('course_chapters', '')
                    if chapters:
                        print(f"  课程章节: {chapters}")
                    else:
                        print(f"  课程章节: 无")
                    
                    # 其他信息
                    print(f"  课程期次: {course.get('course_period', 'N/A')}")
                    print(f"  课程学时: {course.get('course_hours', 'N/A')}")
                    print(f"  课程状态: {course.get('course_status', 'N/A')}")
                    print(f"  教师团队: {course.get('course_team', 'N/A')}")
                    print("-" * 80)
        
        return True
        
    except Exception as e:
        print(f"❌ 查看课程数据失败: {e}")
        return False

if __name__ == "__main__":
    success = main()
    exit(0 if success else 1)
