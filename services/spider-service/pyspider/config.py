#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
爬虫配置文件
"""

import os
from typing import Dict, Any


class SpiderConfig:
    """爬虫配置类"""
    
    # 基础配置
    BASE_URL = "https://www.xueyinonline.com"
    COURSE_LIST_URL = "https://www.xueyinonline.com/mooc/courselist"
    
    # 爬虫设置
    HEADLESS = os.getenv("SPIDER_HEADLESS", "true").lower() == "true"
    WAIT_TIMEOUT = int(os.getenv("SPIDER_WAIT_TIMEOUT", "15"))
    MAX_RETRIES = int(os.getenv("SPIDER_MAX_RETRIES", "3"))
    MAX_PAGES = int(os.getenv("SPIDER_MAX_PAGES", "100"))
    
    # 延迟设置
    MIN_DELAY = float(os.getenv("SPIDER_MIN_DELAY", "1.0"))
    MAX_DELAY = float(os.getenv("SPIDER_MAX_DELAY", "3.0"))
    PAGE_DELAY = float(os.getenv("SPIDER_PAGE_DELAY", "2.0"))
    
    # 输出设置
    OUTPUT_FORMAT = os.getenv("SPIDER_OUTPUT_FORMAT", "all")  # json, csv, excel, all
    OUTPUT_DIR = os.getenv("SPIDER_OUTPUT_DIR", "./data")
    
    # 日志设置
    LOG_LEVEL = os.getenv("SPIDER_LOG_LEVEL", "INFO")
    LOG_FILE = os.getenv("SPIDER_LOG_FILE", "xueyin_spider.log")
    LOG_ROTATION = os.getenv("SPIDER_LOG_ROTATION", "1 day")
    LOG_RETENTION = os.getenv("SPIDER_LOG_RETENTION", "7 days")
    
    # 浏览器设置
    BROWSER_WINDOW_SIZE = os.getenv("SPIDER_BROWSER_SIZE", "1920,1080")
    BROWSER_USER_AGENT = os.getenv("SPIDER_USER_AGENT", "")
    
    # 课程类型和层次映射
    COURSE_TYPES = [
        "全部", "学银慕课", "国家级金课", "省级金课"
    ]
    
    LEVELS = [
        "全部", "研究生", "本科", "高职", "中职"
    ]
    
    SUBJECTS = [
        "全部", "哲学", "经济学", "法学", "教育学", "文学", "历史学", 
        "理学", "工学", "农学", "医学", "管理学", "艺术学", "公共基础课",
        "交通运输大类", "公共管理与服务大类", "公安与司法大类", "农林牧渔大类",
        "医药卫生大类", "土木建筑大类", "教育与体育大类", "文化艺术大类",
        "新闻传播大类", "旅游大类", "水利大类", "生物与化工大类", 
        "电子信息大类", "能源动力与材料大类", "装备制造大类", "财经商贸大类",
        "资源环境与安全大类", "轻工纺织大类", "食品药品与粮食大类"
    ]
    
    # 选择器配置
    SELECTORS = {
        'course_container': [
            'div[class*="course"]',
            'div[class*="item"]',
            'div[data-type="course"]',
            '.course-card',
            '.course-item',
            '.course',
            '[class*="course"]'
        ],
        'course_name': [
            'h3', 'h4', 'h5', '.title', '.name', 
            '[class*="title"]', '[class*="name"]'
        ],
        'course_link': ['a'],
        'teacher': [
            '.teacher', '.author', 
            '[class*="teacher"]', '[class*="author"]'
        ],
        'school': [
            '.school', '.institution', 
            '[class*="school"]', '[class*="institution"]'
        ],
        'students': [
            '.students', '.enrollment', 
            '[class*="students"]', '[class*="enrollment"]'
        ],
        'cover_image': ['img'],
        'description': [
            '.description', '.desc', '.summary', 
            '[class*="description"]', '[class*="desc"]'
        ],
        'duration': [
            '.duration', '.time', 
            '[class*="duration"]', '[class*="time"]'
        ],
        'price': [
            '.price', '.cost', 
            '[class*="price"]', '[class*="cost"]'
        ],
        'tags': ['.tag', '[class*="tag"]'],
        'next_page': [
            'a[class*="next"]', 'button[class*="next"]', 
            '.next', '[class*="next"]'
        ]
    }
    
    # 反爬虫设置
    ANTI_DETECTION = {
        'disable_webdriver': True,
        'random_user_agent': True,
        'random_delay': True,
        'scroll_page': True,
        'rotate_headers': True
    }
    
    @classmethod
    def get_config(cls) -> Dict[str, Any]:
        """获取配置字典"""
        return {
            'base_url': cls.BASE_URL,
            'course_list_url': cls.COURSE_LIST_URL,
            'headless': cls.HEADLESS,
            'wait_timeout': cls.WAIT_TIMEOUT,
            'max_retries': cls.MAX_RETRIES,
            'max_pages': cls.MAX_PAGES,
            'min_delay': cls.MIN_DELAY,
            'max_delay': cls.MAX_DELAY,
            'page_delay': cls.PAGE_DELAY,
            'output_format': cls.OUTPUT_FORMAT,
            'output_dir': cls.OUTPUT_DIR,
            'log_level': cls.LOG_LEVEL,
            'log_file': cls.LOG_FILE,
            'log_rotation': cls.LOG_ROTATION,
            'log_retention': cls.LOG_RETENTION,
            'browser_window_size': cls.BROWSER_WINDOW_SIZE,
            'browser_user_agent': cls.BROWSER_USER_AGENT,
            'course_types': cls.COURSE_TYPES,
            'levels': cls.LEVELS,
            'subjects': cls.SUBJECTS,
            'selectors': cls.SELECTORS,
            'anti_detection': cls.ANTI_DETECTION
        }
    
    @classmethod
    def validate_config(cls) -> bool:
        """验证配置有效性"""
        try:
            # 检查必要的配置项
            if not cls.BASE_URL or not cls.COURSE_LIST_URL:
                return False
            
            # 检查数值配置
            if cls.WAIT_TIMEOUT <= 0 or cls.MAX_RETRIES <= 0 or cls.MAX_PAGES <= 0:
                return False
            
            # 检查延迟配置
            if cls.MIN_DELAY < 0 or cls.MAX_DELAY < cls.MIN_DELAY:
                return False
            
            return True
        except Exception:
            return False


# 默认配置实例
config = SpiderConfig()
