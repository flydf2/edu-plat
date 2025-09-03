#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
数据库配置文件
用于配置数据库连接和操作
"""

import os
import json
import logging
from typing import Dict, Any, Optional, List
from dataclasses import dataclass
from contextlib import contextmanager

try:
    import pymysql
    from pymysql.cursors import DictCursor
    PYMYSL_AVAILABLE = True
except ImportError:
    PYMYSL_AVAILABLE = False
    print("警告: pymysql未安装，数据库功能将不可用")
    print("请运行: pip install pymysql")

@dataclass
class DatabaseConfig:
    """数据库配置类"""
    host: str = 'localhost'
    port: int = 3306
    user: str = 'root'
    password: str = ''
    database: str = 'xueyin_crawler'
    charset: str = 'utf8mb4'
    autocommit: bool = True
    max_connections: int = 10
    connection_timeout: int = 10
    read_timeout: int = 30
    write_timeout: int = 30

class DatabaseManager:
    """数据库管理器"""
    
    def __init__(self, config: Optional[DatabaseConfig] = None):
        """初始化数据库管理器"""
        self.config = config or self._load_config()
        self.connection_pool = []
        self._setup_logging()
        
        if not PYMYSL_AVAILABLE:
            raise ImportError("pymysql未安装，无法使用数据库功能")
    
    def _setup_logging(self):
        """设置日志"""
        self.logger = logging.getLogger(__name__)
        if not self.logger.handlers:
            handler = logging.StreamHandler()
            formatter = logging.Formatter(
                '%(asctime)s - %(name)s - %(levelname)s - %(message)s'
            )
            handler.setFormatter(formatter)
            self.logger.addHandler(handler)
            self.logger.setLevel(logging.INFO)
    
    def _load_config(self) -> DatabaseConfig:
        """从环境变量或配置文件加载数据库配置"""
        config = DatabaseConfig()
        
        # 从环境变量加载
        if os.getenv('DB_HOST'):
            config.host = os.getenv('DB_HOST')
        if os.getenv('DB_PORT'):
            config.port = int(os.getenv('DB_PORT'))
        if os.getenv('DB_USER'):
            config.user = os.getenv('DB_USER')
        if os.getenv('DB_PASSWORD'):
            config.password = os.getenv('DB_PASSWORD')
        if os.getenv('DB_NAME'):
            config.database = os.getenv('DB_NAME')
        
        # 从配置文件加载
        config_file = os.path.join(os.path.dirname(__file__), 'database.json')
        if os.path.exists(config_file):
            try:
                with open(config_file, 'r', encoding='utf-8') as f:
                    file_config = json.load(f)
                    for key, value in file_config.items():
                        if hasattr(config, key):
                            setattr(config, key, value)
            except Exception as e:
                self.logger.warning(f"加载数据库配置文件失败: {e}")
        
        return config
    
    @contextmanager
    def get_connection(self):
        """获取数据库连接的上下文管理器"""
        connection = None
        try:
            connection = pymysql.connect(
                host=self.config.host,
                port=self.config.port,
                user=self.config.user,
                password=self.config.password,
                database=self.config.database,
                charset=self.config.charset,
                autocommit=self.config.autocommit,
                connect_timeout=self.config.connection_timeout,
                read_timeout=self.config.read_timeout,
                write_timeout=self.config.write_timeout,
                cursorclass=DictCursor
            )
            yield connection
        except Exception as e:
            self.logger.error(f"数据库连接失败: {e}")
            if connection:
                connection.rollback()
            raise
        finally:
            if connection:
                connection.close()
    
    def test_connection(self) -> bool:
        """测试数据库连接"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    cursor.execute("SELECT 1")
                    result = cursor.fetchone()
                    return result is not None
        except Exception as e:
            self.logger.error(f"数据库连接测试失败: {e}")
            return False
    
    def create_database(self) -> bool:
        """创建数据库"""
        try:
            # 连接到MySQL服务器（不指定数据库）
            conn = pymysql.connect(
                host=self.config.host,
                port=self.config.port,
                user=self.config.user,
                password=self.config.password,
                charset=self.config.charset
            )
            
            with conn.cursor() as cursor:
                # 创建数据库
                cursor.execute(f"CREATE DATABASE IF NOT EXISTS {self.config.database} CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
                self.logger.info(f"数据库 {self.config.database} 创建成功")
                
                # 使用数据库
                cursor.execute(f"USE {self.config.database}")
                
                # 读取并执行SQL文件
                sql_file = os.path.join(os.path.dirname(__file__), 'database_schema.sql')
                if os.path.exists(sql_file):
                    with open(sql_file, 'r', encoding='utf-8') as f:
                        sql_content = f.read()
                        
                    # 分割SQL语句
                    sql_statements = [stmt.strip() for stmt in sql_content.split(';') if stmt.strip()]
                    
                    for statement in sql_statements:
                        if statement and not statement.startswith('--'):
                            try:
                                cursor.execute(statement)
                                self.logger.debug(f"执行SQL: {statement[:50]}...")
                            except Exception as e:
                                self.logger.warning(f"执行SQL失败: {e}")
                                continue
                    
                    self.logger.info("数据库表结构创建完成")
                else:
                    self.logger.warning("未找到数据库表结构文件")
            
            conn.commit()
            return True
            
        except Exception as e:
            self.logger.error(f"创建数据库失败: {e}")
            return False
        finally:
            if conn:
                conn.close()
    
    def insert_course(self, course_data: Dict[str, Any]) -> bool:
        """插入课程数据"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # 准备SQL语句
                    sql = """
                    INSERT INTO courses (
                        course_id, course_name, course_type, level, subject,
                        teacher, school, students_count, course_url, cover_image,
                        description, duration, price, tags, status, crawl_status,
                        course_introduction, course_chapters, course_period, course_hours,
                        course_status, course_start_date, course_end_date, course_team,
                        course_views, course_enrollments, course_interactions
                    ) VALUES (
                        %(course_id)s, %(course_name)s, %(course_type)s, %(level)s, %(subject)s,
                        %(teacher)s, %(school)s, %(students_count)s, %(course_url)s, %(cover_image)s,
                        %(description)s, %(duration)s, %(price)s, %(tags)s, %(status)s, %(crawl_status)s,
                        %(course_introduction)s, %(course_chapters)s, %(course_period)s, %(course_hours)s,
                        %(course_status)s, %(course_start_date)s, %(course_end_date)s, %(course_team)s,
                        %(course_views)s, %(course_enrollments)s, %(course_interactions)s
                    ) ON DUPLICATE KEY UPDATE
                        course_name = VALUES(course_name),
                        teacher = VALUES(teacher),
                        school = VALUES(school),
                        students_count = VALUES(students_count),
                        description = VALUES(description),
                        duration = VALUES(duration),
                        price = VALUES(price),
                        tags = VALUES(tags),
                        course_introduction = VALUES(course_introduction),
                        course_chapters = VALUES(course_chapters),
                        course_period = VALUES(course_period),
                        course_hours = VALUES(course_hours),
                        course_status = VALUES(course_status),
                        course_start_date = VALUES(course_start_date),
                        course_end_date = VALUES(course_end_date),
                        course_team = VALUES(course_team),
                        course_views = VALUES(course_views),
                        course_enrollments = VALUES(course_enrollments),
                        course_interactions = VALUES(course_interactions),
                        updated_at = CURRENT_TIMESTAMP,
                        crawl_count = crawl_count + 1,
                        last_crawl_time = CURRENT_TIMESTAMP
                    """
                    
                    # 处理tags字段（转换为JSON字符串）
                    if 'tags' in course_data and isinstance(course_data['tags'], list):
                        course_data['tags'] = json.dumps(course_data['tags'], ensure_ascii=False)
                    
                    # 处理course_chapters字段（转换为JSON字符串）
                    if 'course_chapters' in course_data and isinstance(course_data['course_chapters'], list):
                        course_data['course_chapters'] = json.dumps(course_data['course_chapters'], ensure_ascii=False)
                    
                    # 设置默认值
                    course_data.setdefault('status', 'active')
                    course_data.setdefault('crawl_status', 'completed')
                    course_data.setdefault('course_views', 0)
                    course_data.setdefault('course_enrollments', 0)
                    course_data.setdefault('course_interactions', 0)
                    
                    cursor.execute(sql, course_data)
                    return True
                    
        except Exception as e:
            self.logger.error(f"插入课程数据失败: {e}")
            return False
    
    def insert_courses_batch(self, courses: List[Dict[str, Any]]) -> int:
        """批量插入课程数据"""
        success_count = 0
        for course in courses:
            if self.insert_course(course):
                success_count += 1
        
        self.logger.info(f"批量插入完成: {success_count}/{len(courses)} 成功")
        return success_count
    
    def create_crawl_session(self, session_id: str, config: Dict[str, Any]) -> bool:
        """创建爬取会话"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    sql = """
                    INSERT INTO crawl_sessions (session_id, config)
                    VALUES (%s, %s)
                    """
                    cursor.execute(sql, (session_id, json.dumps(config)))
                    return True
        except Exception as e:
            self.logger.error(f"创建爬取会话失败: {e}")
            return False
    
    def update_crawl_session(self, session_id: str, **kwargs) -> bool:
        """更新爬取会话"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    # 构建更新字段
                    update_fields = []
                    values = []
                    for key, value in kwargs.items():
                        if hasattr(self, key) or key in ['total_pages', 'total_courses', 'success_pages', 'failed_pages', 'status', 'end_time']:
                            update_fields.append(f"{key} = %s")
                            values.append(value)
                    
                    if not update_fields:
                        return False
                    
                    sql = f"UPDATE crawl_sessions SET {', '.join(update_fields)} WHERE session_id = %s"
                    values.append(session_id)
                    
                    cursor.execute(sql, values)
                    return True
                    
        except Exception as e:
            self.logger.error(f"更新爬取会话失败: {e}")
            return False
    
    def log_crawl_page(self, session_id: str, page_number: int, page_url: str, 
                       courses_found: int, courses_extracted: int, 
                       status: str, error_message: str = None, 
                       response_time_ms: int = None) -> bool:
        """记录爬取页面日志"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    sql = """
                    INSERT INTO crawl_logs (
                        crawl_session_id, page_number, page_url, courses_found,
                        courses_extracted, status, error_message, response_time_ms
                    ) VALUES (%s, %s, %s, %s, %s, %s, %s, %s)
                    """
                    cursor.execute(sql, (
                        session_id, page_number, page_url, courses_found,
                        courses_extracted, status, error_message, response_time_ms
                    ))
                    return True
                    
        except Exception as e:
            self.logger.error(f"记录爬取日志失败: {e}")
            return False
    
    def get_course_count(self) -> int:
        """获取课程总数"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    cursor.execute("SELECT COUNT(*) as count FROM courses WHERE status = 'active'")
                    result = cursor.fetchone()
                    return result['count'] if result else 0
        except Exception as e:
            self.logger.error(f"获取课程数量失败: {e}")
            return 0
    
    def get_courses_by_school(self, school: str, limit: int = 100) -> List[Dict[str, Any]]:
        """根据学校获取课程"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    sql = """
                    SELECT * FROM courses 
                    WHERE school = %s AND status = 'active'
                    ORDER BY created_at DESC
                    LIMIT %s
                    """
                    cursor.execute(sql, (school, limit))
                    return cursor.fetchall()
        except Exception as e:
            self.logger.error(f"获取学校课程失败: {e}")
            return []
    
    def search_courses(self, keyword: str, limit: int = 100) -> List[Dict[str, Any]]:
        """搜索课程"""
        try:
            with self.get_connection() as conn:
                with conn.cursor() as cursor:
                    sql = """
                    SELECT * FROM courses 
                    WHERE (course_name LIKE %s OR description LIKE %s OR teacher LIKE %s OR school LIKE %s)
                    AND status = 'active'
                    ORDER BY created_at DESC
                    LIMIT %s
                    """
                    search_term = f"%{keyword}%"
                    cursor.execute(sql, (search_term, search_term, search_term, search_term, limit))
                    return cursor.fetchall()
        except Exception as e:
            self.logger.error(f"搜索课程失败: {e}")
            return []

# 创建默认配置文件
def create_default_config():
    """创建默认数据库配置文件"""
    config = {
        "host": "localhost",
        "port": 3306,
        "user": "root",
        "password": "",
        "database": "xueyin_crawler",
        "charset": "utf8mb4",
        "autocommit": True,
        "max_connections": 10,
        "connection_timeout": 10,
        "read_timeout": 30,
        "write_timeout": 30
    }
    
    config_file = os.path.join(os.path.dirname(__file__), 'database.json')
    if not os.path.exists(config_file):
        try:
            with open(config_file, 'w', encoding='utf-8') as f:
                json.dump(config, f, indent=2, ensure_ascii=False)
            print(f"✅ 默认数据库配置文件已创建: {config_file}")
            print("请根据你的MySQL配置修改此文件")
        except Exception as e:
            print(f"❌ 创建配置文件失败: {e}")

if __name__ == "__main__":
    # 创建默认配置文件
    create_default_config()
    
    # 测试数据库连接
    try:
        db_manager = DatabaseManager()
        if db_manager.test_connection():
            print("✅ 数据库连接测试成功")
        else:
            print("❌ 数据库连接测试失败")
            print("请检查数据库配置和连接")
    except Exception as e:
        print(f"❌ 数据库管理器初始化失败: {e}")
        print("请确保已安装pymysql: pip install pymysql")
