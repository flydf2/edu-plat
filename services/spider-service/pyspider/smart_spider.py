#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
智能学银在线课程爬虫
使用Selenium处理动态加载内容，支持分页和筛选
"""

import time
import random
import json
import re
from typing import Dict, Any, Optional, List
from dataclasses import dataclass
from urllib.parse import urljoin, urlparse
from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.common.keys import Keys
from selenium.webdriver.chrome.options import Options
from selenium.webdriver.chrome.service import Service
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
from selenium.common.exceptions import TimeoutException, NoSuchElementException
from webdriver_manager.chrome import ChromeDriverManager
from bs4 import BeautifulSoup
from loguru import logger
from retrying import retry
import pandas as pd
import os
from selenium.webdriver.remote.webelement import WebElement

# 尝试导入数据库管理器
try:
    from database_config import DatabaseManager
    DATABASE_AVAILABLE = True
except ImportError:
    DATABASE_AVAILABLE = False
    print("警告: 数据库模块未找到，爬取的数据将只保存到文件")


@dataclass
class CourseInfo:
    """课程信息数据类"""
    course_id: str
    course_name: str
    course_type: str
    level: str
    subject: str
    teacher: str
    school: str
    students_count: int
    course_url: str
    cover_image: str
    description: str
    duration: str
    price: str
    tags: List[str]
    created_at: str
    updated_at: str


class SmartXueyinSpider:
    """智能学银在线课程爬虫"""
    
    def __init__(self, headless: bool = True, wait_timeout: int = 15, 
                 min_delay: float = 1.0, max_delay: float = 3.0, 
                 page_delay: float = 2.0, max_retries: int = 3,
                 max_pages: int = 100, output_dir: str = "./data",
                 output_format: str = "all", use_database: bool = True):
        """初始化爬虫"""
        self.headless = headless
        self.wait_timeout = wait_timeout
        self.min_delay = min_delay
        self.max_delay = max_delay
        self.page_delay = page_delay
        self.max_retries = max_retries
        self.max_pages = max_pages
        self.output_dir = output_dir
        self.output_format = output_format
        self.use_database = use_database and DATABASE_AVAILABLE
        
        # 初始化数据库管理器
        self.db_manager = None
        if self.use_database:
            try:
                self.db_manager = DatabaseManager()
                logger.info("数据库管理器初始化成功")
            except Exception as e:
                logger.warning(f"数据库管理器初始化失败: {e}")
                self.use_database = False
        
        # 爬取会话ID
        self.session_id = f"crawl_{int(time.time())}"
        
        # 其他属性
        self.driver = None
        self.wait = None
        self.base_url = "https://www.xueyinonline.com"
        self.current_page = 1
        self.total_courses = 0
        self.success_pages = 0
        self.failed_pages = 0
        
        # 课程类型和层次映射
        self.course_types = ["全部", "学银慕课", "国家级金课", "省级金课"]
        self.levels = ["全部", "研究生", "本科", "高职", "中职"]
        self.subjects = [
            "全部", "哲学", "经济学", "法学", "教育学", "文学", "历史学", 
            "理学", "工学", "农学", "医学", "管理学", "艺术学", "公共基础课",
            "交通运输大类", "公共管理与服务大类", "公安与司法大类", "农林牧渔大类",
            "医药卫生大类", "土木建筑大类", "教育与体育大类", "文化艺术大类",
            "新闻传播大类", "旅游大类", "水利大类", "生物与化工大类", 
            "电子信息大类", "能源动力与材料大类", "装备制造大类", "财经商贸大类",
            "资源环境与安全大类", "轻工纺织大类", "食品药品与粮食大类"
        ]
        
        logger.info("智能学银在线爬虫初始化完成")
    
    def setup_driver(self):
        """设置Selenium WebDriver"""
        try:
            chrome_options = Options()
            if self.headless:
                chrome_options.add_argument("--headless")
            chrome_options.add_argument("--no-sandbox")
            chrome_options.add_argument("--disable-dev-shm-usage")
            chrome_options.add_argument("--disable-gpu")
            chrome_options.add_argument("--window-size=1920,1080")
            chrome_options.add_argument("--disable-blink-features=AutomationControlled")
            chrome_options.add_experimental_option("excludeSwitches", ["enable-automation"])
            chrome_options.add_experimental_option('useAutomationExtension', False)
            
            # 优先使用Chrome for Testing
            chrome_binary = None
            if os.path.exists("/Applications/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing"):
                chrome_binary = "/Applications/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing"
                logger.info("使用Chrome for Testing")
                # Chrome for Testing 通常与较新版本的ChromeDriver兼容性更好
                chrome_options.add_argument("--remote-debugging-port=9222")
            elif os.path.exists("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"):
                chrome_binary = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
                logger.info("使用Google Chrome")
            
            if chrome_binary:
                chrome_options.binary_location = chrome_binary
            
            # 尝试多种方式启动ChromeDriver
            driver = None
            
            # 方法1: 使用webdriver-manager自动下载
            try:
                logger.info("尝试使用webdriver-manager自动下载ChromeDriver...")
                service = Service(ChromeDriverManager().install())
                driver = webdriver.Chrome(service=service, options=chrome_options)
                logger.info("使用webdriver-manager成功启动ChromeDriver")
            except Exception as e:
                logger.warning(f"webdriver-manager方式失败: {e}")
                
                # 方法2: 尝试使用系统ChromeDriver
                try:
                    logger.info("尝试使用系统ChromeDriver...")
                    driver = webdriver.Chrome(options=chrome_options)
                    logger.info("使用系统ChromeDriver成功")
                except Exception as e2:
                    logger.warning(f"系统ChromeDriver方式失败: {e2}")
                    
                    # 方法3: 尝试指定ChromeDriver路径
                    try:
                        logger.info("尝试指定ChromeDriver路径...")
                        # 查找可能的ChromeDriver路径
                        possible_paths = [
                            "/usr/local/bin/chromedriver",
                            "/usr/bin/chromedriver",
                            os.path.expanduser("~/chromedriver"),
                        ]
                        
                        for path in possible_paths:
                            if os.path.exists(path) and os.access(path, os.X_OK):
                                logger.info(f"找到可用的ChromeDriver: {path}")
                                service = Service(path)
                                driver = webdriver.Chrome(service=service, options=chrome_options)
                                logger.info("使用指定路径的ChromeDriver成功")
                                break
                        else:
                            raise Exception("未找到可用的ChromeDriver")
                            
                    except Exception as e3:
                        logger.error(f"所有ChromeDriver启动方式都失败")
                        logger.error(f"错误1: {e}")
                        logger.error(f"错误2: {e2}")
                        logger.error(f"错误3: {e3}")
                        raise Exception("无法启动ChromeDriver")
            
            if driver:
                self.driver = driver
                # 设置等待对象
                self.wait = WebDriverWait(self.driver, self.wait_timeout)
                
                # 执行反检测脚本
                self.driver.execute_script("Object.defineProperty(navigator, 'webdriver', {get: () => undefined})")
                
                logger.info("Selenium WebDriver设置完成")
                return True
            else:
                raise Exception("ChromeDriver启动失败")
                
        except Exception as e:
            logger.error(f"WebDriver设置失败: {e}")
            return False
    
    def cleanup(self):
        """清理资源"""
        if self.driver:
            self.driver.quit()
        logger.info("资源清理完成")
    
    def wait_for_page_load(self):
        """等待页面加载完成"""
        try:
            self.wait.until(
                EC.presence_of_element_located((By.TAG_NAME, "body"))
            )
            time.sleep(2)  # 额外等待时间
        except Exception as e:
            logger.warning(f"等待页面加载超时: {e}")
    
    def scroll_to_bottom(self):
        """滚动到页面底部"""
        try:
            self.driver.execute_script("window.scrollTo(0, document.body.scrollHeight);")
            time.sleep(2)
        except Exception as e:
            logger.warning(f"滚动页面失败: {e}")
    
    def find_course_elements(self) -> List[WebElement]:
        """查找页面中的课程元素"""
        try:
            # 等待页面加载
            time.sleep(2)
            
            # 方法1: 查找API接口返回的课程结构
            api_course_selectors = [
                'li .qExpress_padd',           # API接口的课程容器
                'li .qExpress_dl dt a',        # API接口的课程链接
                'li a[href*="/detail/"]',      # 包含detail的链接
            ]
            
            for selector in api_course_selectors:
                try:
                    elements = self.driver.find_elements(By.CSS_SELECTOR, selector)
                    if elements:
                        logger.info(f"使用API接口选择器 '{selector}' 找到 {len(elements)} 个课程元素")
                        return elements
                except Exception as e:
                    logger.debug(f"API接口选择器 '{selector}' 查找失败: {e}")
                    continue
            
            # 方法2: 查找原始页面的课程结构
            original_course_selectors = [
                '.course-item',
                '.course-card',
                '.course-list-item',
                '.course',
                '[class*="course"]',
                '.item',
                '.card',
                '.list-item'
            ]
            
            for selector in original_course_selectors:
                try:
                    elements = self.driver.find_elements(By.CSS_SELECTOR, selector)
                    if elements:
                        logger.info(f"使用原始页面选择器 '{selector}' 找到 {len(elements)} 个课程元素")
                        return elements
                except Exception as e:
                    logger.debug(f"原始页面选择器 '{selector}' 查找失败: {e}")
                    continue
            
            # 方法3: 通用方法 - 查找所有可能的课程元素
            try:
                # 查找包含课程链接的元素
                course_links = self.driver.find_elements(By.CSS_SELECTOR, 'a[href*="/detail/"]')
                if course_links:
                    logger.info(f"使用通用方法找到 {len(course_links)} 个可能的课程元素")
                    return course_links
            except Exception as e:
                logger.debug(f"通用方法查找失败: {e}")
            
            logger.warning("未找到任何课程元素")
            return []
            
        except Exception as e:
            logger.error(f"查找课程元素时发生错误: {e}")
            return []
    
    def extract_course_info_from_element(self, element) -> Optional[Dict[str, Any]]:
        """从DOM元素中提取课程信息"""
        try:
            # 获取元素的HTML内容
            html = element.get_attribute('outerHTML')
            soup = BeautifulSoup(html, 'lxml')
            
            # 课程名称
            name_selectors = ['h3', 'h4', 'h5', '.title', '.name', '[class*="title"]', '[class*="name"]']
            course_name = "未知课程"
            for selector in name_selectors:
                name_elem = soup.select_one(selector)
                if name_elem and name_elem.get_text(strip=True):
                    course_name = name_elem.get_text(strip=True)
                    break
            
            # 课程链接
            link_elem = soup.find('a')
            course_url = ""
            if link_elem and link_elem.get('href'):
                href = link_elem.get('href')
                if href.startswith('http'):
                    course_url = href
                else:
                    course_url = urljoin(self.base_url, href)
            
            # 课程ID
            course_id = ""
            if course_url:
                parsed = urlparse(course_url)
                course_id = parsed.path.split('/')[-1] if parsed.path else ""
            
            # 教师信息
            teacher_selectors = ['.teacher', '.author', '[class*="teacher"]', '[class*="author"]']
            teacher = "未知教师"
            for selector in teacher_selectors:
                teacher_elem = soup.select_one(selector)
                if teacher_elem and teacher_elem.get_text(strip=True):
                    teacher = teacher_elem.get_text(strip=True)
                    break
            
            # 学校信息
            school_selectors = ['.school', '.institution', '[class*="school"]', '[class*="institution"]']
            school = "未知学校"
            for selector in school_selectors:
                school_elem = soup.select_one(selector)
                if school_elem and school_elem.get_text(strip=True):
                    school = school_elem.get_text(strip=True)
                    break
            
            # 学生数量
            students_selectors = ['.students', '.enrollment', '[class*="students"]', '[class*="enrollment"]']
            students_count = 0
            for selector in students_selectors:
                students_elem = soup.select_one(selector)
                if students_elem:
                    students_text = students_elem.get_text(strip=True)
                    students_count = self.extract_number(students_text)
                    if students_count > 0:
                        break
            
            # 课程封面
            img_elem = soup.find('img')
            cover_image = ""
            if img_elem and img_elem.get('src'):
                src = img_elem.get('src')
                if src.startswith('http'):
                    cover_image = src
                else:
                    cover_image = urljoin(self.base_url, src)
            
            # 课程描述
            desc_selectors = ['.description', '.desc', '.summary', '[class*="description"]', '[class*="desc"]']
            description = ""
            for selector in desc_selectors:
                desc_elem = soup.select_one(selector)
                if desc_elem and desc_elem.get_text(strip=True):
                    description = desc_elem.get_text(strip=True)
                    break
            
            # 课程时长
            duration_selectors = ['.duration', '.time', '[class*="duration"]', '[class*="time"]']
            duration = ""
            for selector in duration_selectors:
                duration_elem = soup.select_one(selector)
                if duration_elem and duration_elem.get_text(strip=True):
                    duration = duration_elem.get_text(strip=True)
                    break
            
            # 价格信息
            price_selectors = ['.price', '.cost', '[class*="price"]', '[class*="cost"]']
            price = "免费"
            for selector in price_selectors:
                price_elem = soup.select_one(selector)
                if price_elem and price_elem.get_text(strip=True):
                    price = price_elem.get_text(strip=True)
                    break
            
            # 标签
            tags = []
            tag_selectors = ['.tag', '[class*="tag"]']
            for selector in tag_selectors:
                tag_elems = soup.select(selector)
                for tag_elem in tag_elems:
                    tag_text = tag_elem.get_text(strip=True)
                    if tag_text and tag_text not in tags:
                        tags.append(tag_text)
            
            # 如果有课程URL，尝试获取详细扩展信息
            detailed_info = {}
            if course_url and course_id:
                try:
                    detailed_info = self.extract_course_detailed_info(course_url)
                except Exception as e:
                    logger.debug(f"获取课程详细信息失败: {e}")
            
            return {
                'course_id': course_id,
                'course_name': course_name,
                'course_type': "学银慕课",
                'level': "本科",
                'subject': "公共基础课",
                'teacher': teacher,
                'school': school,
                'students_count': students_count,
                'course_url': course_url,
                'cover_image': cover_image,
                'description': description,
                'duration': duration,
                'price': price,
                'tags': tags,
                'created_at': time.strftime('%Y-%m-%d %H:%M:%S'),
                'updated_at': time.strftime('%Y-%m-%d %H:%M:%S'),
                # 详细扩展信息
                'course_introduction': detailed_info.get('introduction', ''),
                'course_chapters': detailed_info.get('chapters', []),
                'course_period': detailed_info.get('period', ''),
                'course_hours': detailed_info.get('hours', ''),
                'course_status': detailed_info.get('status', ''),
                'course_start_date': detailed_info.get('start_date', ''),
                'course_end_date': detailed_info.get('end_date', ''),
                'course_team': detailed_info.get('team', ''),
                'course_views': detailed_info.get('views', 0),
                'course_enrollments': detailed_info.get('enrollments', 0),
                'course_interactions': detailed_info.get('interactions', 0)
            }
            
        except Exception as e:
            logger.warning(f"提取课程信息失败: {e}")
            return None
    
    def extract_course_detailed_info(self, course_url: str) -> Dict[str, Any]:
        """提取课程详细信息"""
        try:
            # 从URL中提取课程ID
            course_id_match = re.search(r'/detail/(\d+)', course_url)
            if not course_id_match:
                logger.warning(f"无法从URL中提取课程ID: {course_url}")
                return {}
            
            course_id = course_id_match.group(1)
            logger.info(f"开始提取课程详细信息: {course_url}")
            
            # 使用直接的API接口获取课程简介
            intro_url = f"https://www.xueyinonline.com/detail/introduce?courseId={course_id}&orgCourseId={course_id}&jinkeType=2&enc=4677a51c943e07211ed74909acaa13e9"
            
            try:
                self.driver.get(intro_url)
                time.sleep(3)
                
                # 提取课程简介
                intro_soup = BeautifulSoup(self.driver.page_source, 'lxml')
                course_introduction = self.extract_course_introduction(intro_soup)
                logger.info(f"成功获取课程简介，长度: {len(course_introduction)}")
                
            except Exception as e:
                logger.warning(f"获取课程简介失败: {e}")
                course_introduction = ""
            
            # 使用直接的API接口获取课程章节
            chapters_url = f"https://www.xueyinonline.com/detail/knowledge-catalog?courseId={course_id}&orgCourseId={course_id}&t=0&jinkeType=2&enc=4677a51c943e07211ed74909acaa13e9"
            
            try:
                self.driver.get(chapters_url)
                time.sleep(3)
                
                # 提取课程章节
                chapters_soup = BeautifulSoup(self.driver.page_source, 'lxml')
                course_chapters = self.extract_course_chapters_from_api(chapters_soup)
                logger.info(f"成功获取课程章节，数量: {len(course_chapters)}")
                
            except Exception as e:
                logger.warning(f"获取课程章节失败: {e}")
                course_chapters = []
            
            # 返回提取的详细信息
            detailed_info = {
                'course_introduction': course_introduction,
                'course_chapters': course_chapters,
                'course_period': '',
                'course_hours': '',
                'course_status': '',
                'course_start_date': '',
                'course_end_date': '',
                'course_team': '',
                'course_views': 0,
                'course_enrollments': 0,
                'course_interactions': 0
            }
            
            logger.info(f"成功提取课程详细信息: {course_url}")
            return detailed_info
            
        except Exception as e:
            logger.error(f"提取课程详细信息失败: {e}")
            return {}
    
    def extract_course_chapters_with_click(self) -> List[Dict[str, str]]:
        """通过点击"课程章节"按钮提取真正的章节信息"""
        chapters = []
        
        try:
            # 等待页面完全加载
            time.sleep(2)
            
            # 查找"课程章节"按钮或链接
            chapter_button_selectors = [
                'li[name="courseChapter"]',           # 实际的课程章节按钮
                'li#li_knowledge-catalog',            # 课程章节的ID
                'li:contains("课程章节")',             # 包含"课程章节"文本的li
                'a:contains("课程章节")',
                'button:contains("课程章节")',
                '.course-chapters',
                '.chapters-btn',
                '[class*="chapter"]',
                '.section-btn',
                'a[href*="chapter"]',
                'a[href*="section"]'
            ]
            
            chapter_button = None
            for selector in chapter_button_selectors:
                try:
                    elements = self.driver.find_elements(By.CSS_SELECTOR, selector)
                    for element in elements:
                        try:
                            text = element.text.strip().lower()
                            if any(keyword in text for keyword in ['课程章节', '章节', 'chapters', 'sections']):
                                if element.is_enabled() and element.is_displayed():
                                    chapter_button = element
                                    break
                        except:
                            continue
                    if chapter_button:
                        break
                except Exception as e:
                    logger.debug(f"选择器 '{selector}' 查找失败: {e}")
                    continue
            
            if chapter_button:
                try:
                    # 滚动到按钮位置
                    self.driver.execute_script("arguments[0].scrollIntoView();", chapter_button)
                    time.sleep(1)
                    
                    # 点击"课程章节"按钮
                    chapter_button.click()
                    logger.info("点击课程章节按钮")
                    
                    # 等待章节内容加载 - 增加等待时间
                    time.sleep(5)
                    
                    # 尝试滚动页面以触发更多内容加载
                    logger.info("尝试滚动页面以加载更多章节内容...")
                    for i in range(3):
                        self.driver.execute_script("window.scrollTo(0, document.body.scrollHeight);")
                        time.sleep(2)
                        self.driver.execute_script("window.scrollTo(0, 0);")
                        time.sleep(1)
                    
                    # 再次等待内容加载
                    time.sleep(3)
                    
                    # 重新获取页面源码
                    page_source = self.driver.page_source
                    soup = BeautifulSoup(page_source, 'lxml')
                    
                    # 提取章节信息
                    chapters = self.extract_chapters_from_loaded_content(soup)
                    
                except Exception as e:
                    logger.warning(f"点击课程章节按钮失败: {e}")
                    # 如果点击失败，尝试直接提取可见的章节信息
                    chapters = self.extract_course_chapters(soup)
            else:
                logger.info("未找到课程章节按钮，尝试直接提取章节信息")
                # 尝试直接提取可见的章节信息
                chapters = self.extract_course_chapters(soup)
            
            return chapters
            
        except Exception as e:
            logger.debug(f"提取课程章节失败: {e}")
            return []
    
    def extract_chapters_from_loaded_content(self, soup: BeautifulSoup) -> List[Dict[str, str]]:
        """从加载后的内容中提取章节信息"""
        chapters = []
        
        try:
            logger.info("开始分析加载后的页面内容...")
            
            # 尝试多种选择器来找到加载后的章节内容
            chapter_selectors = [
                '.course-chapters .chapter',
                '.chapters .chapter',
                '.course-sections .section',
                '.sections .section',
                '.chapter-list .chapter',
                '.section-list .section',
                '.course-outline .item',
                '.outline .item',
                'li[class*="chapter"]',
                'li[class*="section"]',
                # 排除视频播放器的章节按钮
                '[class*="chapter"]:not([class*="vjs-chapters"])',
                '[class*="section"]:not([class*="vjs-chapters"])'
            ]
            
            for selector in chapter_selectors:
                try:
                    elements = soup.select(selector)
                    if elements:
                        logger.info(f"使用选择器 '{selector}' 找到 {len(elements)} 个元素")
                        for i, element in enumerate(elements[:3]):  # 只显示前3个
                            try:
                                # 排除视频播放器的章节按钮
                                if 'vjs-chapters' in str(element):
                                    logger.info(f"  跳过视频播放器章节按钮: {i+1}")
                                    continue
                                
                                # 输出元素的HTML结构用于调试
                                element_html = str(element)[:500]  # 限制长度
                                logger.info(f"  元素 {i+1} HTML: {element_html}")
                                
                                # 提取章节标题
                                title_selectors = ['.title', '.name', 'h3', 'h4', 'h5', 'strong', 'b']
                                title = ""
                                for title_selector in title_selectors:
                                    title_elem = element.select_one(title_selector)
                                    if title_elem and title_elem.get_text(strip=True):
                                        title = title_elem.get_text(strip=True)
                                        break
                                
                                if not title:
                                    # 如果没有找到标题元素，使用整个元素的文本
                                    title = element.get_text(strip=True)
                                
                                # 提取章节内容
                                content_selectors = ['.content', '.description', '.desc', 'p', '.text']
                                content = ""
                                for content_selector in content_selectors:
                                    content_elem = element.select_one(content_selector)
                                    if content_elem and content_elem.get_text(strip=True):
                                        content = content_elem.get_text(strip=True)
                                        break
                                
                                # 如果章节标题有意义且不是空内容，且不是视频播放器相关
                                if (title and len(title) > 2 and len(title) < 100 and 
                                    'vjs' not in title.lower() and '节目段落' not in title):
                                    chapters.append({
                                        'title': title,
                                        'content': content[:300] if content else ''  # 限制内容长度
                                    })
                                    logger.info(f"  提取章节: {title[:50]}...")
                                    
                            except Exception as e:
                                logger.debug(f"提取单个章节信息失败: {e}")
                                continue
                        
                        if chapters:
                            logger.info(f"使用选择器 '{selector}' 找到 {len(chapters)} 个章节")
                            break
                            
                except Exception as e:
                    logger.debug(f"选择器 '{selector}' 查找失败: {e}")
                    continue
            
            # 如果没有找到章节，尝试查找列表项
            if not chapters:
                logger.info("使用选择器未找到章节，尝试查找列表项...")
                try:
                    list_items = soup.select('ul li, ol li')
                    logger.info(f"找到 {len(list_items)} 个列表项")
                    
                    for i, item in enumerate(list_items[:10]):  # 显示前10个
                        try:
                            text = item.get_text(strip=True)
                            # 检查是否包含章节相关信息
                            if (len(text) > 5 and len(text) < 200 and 
                                any(keyword in text for keyword in ['第', '章', '节', '单元', '模块', '课', '讲'])):
                                
                                logger.info(f"  列表项 {i+1}: {text[:100]}...")
                                chapters.append({
                                    'title': text,
                                    'content': ''
                                })
                                
                        except Exception as e:
                            logger.debug(f"处理列表项失败: {e}")
                            continue
                            
                except Exception as e:
                    logger.debug(f"查找列表项失败: {e}")
            
            # 如果还是没有找到，尝试查找所有可能的章节相关元素
            if not chapters:
                logger.info("尝试查找所有可能的章节相关元素...")
                try:
                    # 查找包含特定关键词的元素
                    keywords = ['章节', '课程', '单元', '模块', '课时', '讲']
                    for keyword in keywords:
                        elements = soup.find_all(text=lambda text: text and keyword in text)
                        if elements:
                            logger.info(f"找到包含 '{keyword}' 的文本元素: {len(elements)} 个")
                            for i, elem in enumerate(elements[:5]):
                                parent = elem.parent
                                if parent:
                                    text = parent.get_text(strip=True)
                                    if len(text) > 10 and len(text) < 200:
                                        logger.info(f"  相关元素 {i+1}: {text[:100]}...")
                                        chapters.append({
                                            'title': text,
                                            'content': ''
                                        })
                                        if len(chapters) >= 10:  # 限制数量
                                            break
                        if len(chapters) >= 10:
                            break
                            
                except Exception as e:
                    logger.debug(f"查找关键词元素失败: {e}")
            
            # 限制章节数量
            if len(chapters) > 50:
                chapters = chapters[:50]
                logger.info(f"章节数量过多，限制为前50个")
            
            logger.info(f"总共提取到 {len(chapters)} 个章节")
            
            # 输出前几个章节的详细信息用于调试
            for i, chapter in enumerate(chapters[:3]):
                logger.info(f"章节 {i+1}: 标题='{chapter['title']}', 内容='{chapter['content'][:100]}...'")
            
            return chapters
            
        except Exception as e:
            logger.debug(f"从加载内容中提取章节失败: {e}")
            return []
    
    def extract_course_introduction(self, soup: BeautifulSoup) -> str:
        """提取课程简介"""
        try:
            # 尝试多种选择器来找到课程简介
            intro_selectors = [
                '.course-introduction',
                '.course-desc',
                '.course-summary',
                '[class*="introduction"]',
                '[class*="description"]',
                '.content',
                'p'
            ]
            
            for selector in intro_selectors:
                elements = soup.select(selector)
                for element in elements:
                    text = element.get_text(strip=True)
                    if len(text) > 50 and any(keyword in text for keyword in ['计算', '思维', '人工智能', '课程', '学习', '教学']):
                        return text[:1000]  # 限制长度
            
            return ""
            
        except Exception as e:
            logger.debug(f"提取课程简介失败: {e}")
            return ""
    
    def extract_course_chapters(self, soup: BeautifulSoup) -> List[Dict[str, str]]:
        """提取课程章节信息"""
        chapters = []
        
        try:
            # 尝试多种选择器来找到课程章节
            chapter_selectors = [
                '.course-chapters',
                '.chapters',
                '[class*="chapter"]',
                '.section',
                '.unit',
                'li'
            ]
            
            for selector in chapter_selectors:
                elements = soup.select(selector)
                for element in elements:
                    try:
                        # 检查是否包含章节相关信息
                        text = element.get_text(strip=True)
                        if any(keyword in text for keyword in ['第', '章', '节', '单元', '模块']):
                            # 尝试提取章节标题和内容
                            title = text
                            content = ""
                            
                            # 查找子元素中的内容
                            sub_elements = element.find_all(['p', 'div', 'span'])
                            if sub_elements:
                                content = ' '.join([elem.get_text(strip=True) for elem in sub_elements if elem.get_text(strip=True)])
                            
                            chapters.append({
                                'title': title,
                                'content': content[:200] if content else ''  # 限制内容长度
                            })
                            
                            # 限制章节数量
                            if len(chapters) >= 20:
                                break
                    except Exception as e:
                        logger.debug(f"提取章节信息失败: {e}")
                        continue
                
                if chapters:
                    break
            
            return chapters
            
        except Exception as e:
            logger.debug(f"提取课程章节失败: {e}")
            return []
    
    def extract_course_basic_info(self, soup: BeautifulSoup) -> Dict[str, str]:
        """提取课程基本信息"""
        basic_info = {}
        
        try:
            # 课程期次
            period_selectors = ['.period', '[class*="period"]', '.term']
            for selector in period_selectors:
                element = soup.select_one(selector)
                if element:
                    basic_info['period'] = element.get_text(strip=True)
                    break
            
            # 课程学时
            hours_selectors = ['.hours', '[class*="hours"]', '.duration']
            for selector in hours_selectors:
                element = soup.select_one(selector)
                if element:
                    basic_info['hours'] = element.get_text(strip=True)
                    break
            
            # 课程状态
            status_selectors = ['.status', '[class*="status"]', '.progress']
            for selector in status_selectors:
                element = soup.select_one(selector)
                if element:
                    basic_info['status'] = element.get_text(strip=True)
                    break
            
            # 起止日期
            date_selectors = ['.date', '[class*="date"]', '.time']
            for selector in date_selectors:
                element = soup.select_one(selector)
                if element:
                    text = element.get_text(strip=True)
                    if '至' in text or '-' in text:
                        basic_info['start_date'] = text.split('至')[0].split('-')[0].strip()
                        basic_info['end_date'] = text.split('至')[-1].split('-')[-1].strip()
                        break
            
            # 教师团队
            team_selectors = ['.teacher-team', '.team', '[class*="teacher"]']
            for selector in team_selectors:
                element = soup.select_one(selector)
                if element:
                    basic_info['team'] = element.get_text(strip=True)
                    break
            
        except Exception as e:
            logger.debug(f"提取课程基本信息失败: {e}")
        
        return basic_info
    
    def extract_course_statistics(self, soup: BeautifulSoup) -> Dict[str, int]:
        """提取课程统计信息"""
        stats = {}
        
        try:
            # 页面浏览量
            views_selectors = ['.views', '[class*="views"]', '.page-views']
            for selector in views_selectors:
                element = soup.select_one(selector)
                if element:
                    text = element.get_text(strip=True)
                    stats['views'] = self.extract_number(text)
                    break
            
            # 选课人数
            enrollments_selectors = ['.enrollments', '[class*="enrollment"]', '.students']
            for selector in enrollments_selectors:
                element = soup.select_one(selector)
                if element:
                    text = element.get_text(strip=True)
                    stats['enrollments'] = self.extract_number(text)
                    break
            
            # 互动次数
            interactions_selectors = ['.interactions', '[class*="interaction"]', '.activities']
            for selector in interactions_selectors:
                element = soup.select_one(selector)
                if element:
                    text = element.get_text(strip=True)
                    stats['interactions'] = self.extract_number(text)
                    break
            
        except Exception as e:
            logger.debug(f"提取课程统计信息失败: {e}")
        
        return stats
    
    def extract_number(self, text: str) -> int:
        """从文本中提取数字"""
        try:
            import re
            numbers = re.findall(r'\d+', text)
            return int(numbers[0]) if numbers else 0
        except:
            return 0
    
    def crawl_current_page(self) -> tuple[bool, List[Dict[str, Any]]]:
        """爬取当前页面的课程信息"""
        try:
            # 等待页面加载
            time.sleep(2)
            
            # 查找课程元素
            course_elements = self.find_course_elements()
            
            if not course_elements:
                logger.warning("当前页面未找到课程元素")
                return False, []
            
            logger.info(f"找到 {len(course_elements)} 个课程元素")
            
            # 提取课程信息
            courses = []
            for i in range(len(course_elements)):
                try:
                    # 重新查找元素，避免Stale Element Reference
                    current_elements = self.find_course_elements()
                    if i < len(current_elements):
                        element = current_elements[i]
                        course_info = self.extract_course_info_from_element(element)
                        if course_info:
                            courses.append(course_info)
                            logger.debug(f"成功提取第 {i+1} 个课程信息")
                        else:
                            logger.debug(f"第 {i+1} 个课程信息提取失败")
                    else:
                        logger.debug(f"第 {i+1} 个元素已不存在，跳过")
                except Exception as e:
                    logger.warning(f"提取第 {i+1} 个课程信息时出错: {e}")
                    continue
            
            if courses:
                logger.info(f"成功提取 {len(courses)} 门课程信息")
                return True, courses
            else:
                logger.warning("未成功提取任何课程信息")
                return False, []
                
        except Exception as e:
            logger.error(f"爬取当前页面失败: {e}")
            return False, []
    
    def go_to_next_page(self) -> bool:
        """跳转到下一页"""
        try:
            current_page = getattr(self, 'current_page', 1)
            self.current_page = current_page + 1
            
            logger.info(f"当前页码: {current_page}, 尝试跳转到第 {self.current_page} 页")
            
            # 策略1: 尝试使用JavaScript changePage函数翻页
            try:
                # 等待页面加载完成
                time.sleep(2)
                
                # 调用JavaScript changePage函数
                next_page_num = self.current_page
                js_code = f"changePage({next_page_num});"
                self.driver.execute_script(js_code)
                logger.info(f"使用JavaScript changePage({next_page_num})函数翻页")
                
                # 等待页面内容加载
                time.sleep(5)
                
                # 检查是否有新的课程内容
                new_course_elements = self.find_course_elements()
                if len(new_course_elements) > 0:
                    logger.info(f"JavaScript翻页成功，找到 {len(new_course_elements)} 个课程元素")
                    return True
                else:
                    logger.info("JavaScript翻页后未找到新内容，尝试其他策略")
                    
            except Exception as e:
                logger.debug(f"JavaScript翻页失败: {e}")
            
            # 策略2: 尝试查找并点击分页按钮
            try:
                # 查找分页相关的元素
                page_selectors = [
                    '.pagination a[href*="page"]',
                    '.pagination .next',
                    '.pagination .page-next',
                    'a[href*="page"]',
                    '.page-nav .next',
                    '[class*="next"]',
                    'button[onclick*="page"]',
                    'a[onclick*="page"]'
                ]
                
                for selector in page_selectors:
                    try:
                        elements = self.driver.find_elements(By.CSS_SELECTOR, selector)
                        for element in elements:
                            try:
                                text = element.text.strip().lower()
                                onclick = element.get_attribute('onclick') or ''
                                
                                # 检查是否是下一页按钮
                                if (any(keyword in text for keyword in ['下一页', 'next', '>', '»']) or
                                    'page' in onclick.lower() or 'next' in onclick.lower()):
                                    
                                    if element.is_enabled() and element.is_displayed():
                                        # 滚动到按钮位置
                                        self.driver.execute_script("arguments[0].scrollIntoView();", element)
                                        time.sleep(1)
                                        
                                        # 点击下一页按钮
                                        element.click()
                                        logger.info(f"点击下一页按钮: {text}")
                                        
                                        # 等待页面加载
                                        time.sleep(5)
                                        
                                        # 检查是否有新内容
                                        new_course_elements = self.find_course_elements()
                                        if len(new_course_elements) > 0:
                                            logger.info(f"点击翻页成功，找到 {len(new_course_elements)} 个课程元素")
                                            return True
                                        
                                        break
                            except Exception as e:
                                logger.debug(f"处理分页元素失败: {e}")
                                continue
                        
                        if len(new_course_elements) > 0:
                            break
                            
                    except Exception as e:
                        logger.debug(f"选择器 '{selector}' 查找失败: {e}")
                        continue
                        
            except Exception as e:
                logger.debug(f"查找分页按钮失败: {e}")
            
            # 策略3: 尝试直接修改URL参数
            try:
                current_url = self.driver.current_url
                
                # 使用正确的API接口进行分页
                base_url = "https://www.xueyinonline.com/mooc/categorycourselist"
                params = {
                    'categoryid': '0',
                    'coursetype': '0',
                    'page': str(self.current_page),
                    'pagesize': '20'
                }
                
                # 构建完整的URL
                query_string = '&'.join([f"{k}={v}" for k, v in params.items()])
                new_url = f"{base_url}?{query_string}"
                
                logger.info(f"尝试直接访问API接口: {new_url}")
                self.driver.get(new_url)
                time.sleep(5)
                
                # 检查是否有新内容
                new_course_elements = self.find_course_elements()
                if len(new_course_elements) > 0:
                    logger.info(f"API接口翻页成功，找到 {len(new_course_elements)} 个课程元素")
                    return True
                    
            except Exception as e:
                logger.debug(f"API接口翻页失败: {e}")
            
            # 策略4: 尝试查找页码输入框
            try:
                page_input_selectors = [
                    'input[name="page"]',
                    'input[id="pageNum"]',
                    'input[class*="page"]',
                    '.page-input input',
                    'input[placeholder*="页"]'
                ]
                
                for selector in page_input_selectors:
                    try:
                        elements = self.driver.find_elements(By.CSS_SELECTOR, selector)
                        for element in elements:
                            try:
                                if element.is_enabled() and element.is_displayed():
                                    # 清空并输入新页码
                                    element.clear()
                                    element.send_keys(str(self.current_page))
                                    
                                    # 查找提交按钮或按回车键
                                    submit_selectors = [
                                        'button[type="submit"]',
                                        'input[type="submit"]',
                                        '.submit-btn',
                                        'button:contains("确定")',
                                        'button:contains("跳转")'
                                    ]
                                    
                                    submitted = False
                                    for submit_selector in submit_selectors:
                                        try:
                                            submit_btn = self.driver.find_element(By.CSS_SELECTOR, submit_selector)
                                            if submit_btn.is_enabled() and submit_btn.is_displayed():
                                                submit_btn.click()
                                                submitted = True
                                                break
                                        except:
                                            continue
                                    
                                    if not submitted:
                                        # 按回车键
                                        element.send_keys(Keys.RETURN)
                                    
                                    logger.info(f"通过页码输入框翻页到第 {self.current_page} 页")
                                    
                                    # 等待页面加载
                                    time.sleep(5)
                                    
                                    # 检查是否有新内容
                                    new_course_elements = self.find_course_elements()
                                    if len(new_course_elements) > 0:
                                        logger.info(f"页码输入框翻页成功，找到 {len(new_course_elements)} 个课程元素")
                                        return True
                                    
                                    break
                            except Exception as e:
                                logger.debug(f"处理页码输入框失败: {e}")
                                continue
                        
                        if len(new_course_elements) > 0:
                            break
                            
                    except Exception as e:
                        logger.debug(f"选择器 '{selector}' 查找失败: {e}")
                        continue
                        
            except Exception as e:
                logger.debug(f"查找页码输入框失败: {e}")
            
            # 如果所有策略都失败，记录日志
            logger.info("所有翻页策略都失败，已到达最后一页")
            return False
            
        except Exception as e:
            logger.error(f"翻页过程中发生错误: {e}")
            return False
    
    def crawl_all_courses(self, max_pages: int = 100) -> List[Dict[str, Any]]:
        """爬取所有课程信息"""
        all_courses = []
        page = 1
        
        try:
            # 访问课程列表页面
            logger.info(f"开始访问课程列表页面: {self.course_list_url}")
            self.driver.get(self.course_list_url)
            
            while page <= max_pages:
                logger.info(f"正在爬取第 {page} 页")
                
                # 爬取当前页面
                courses = self.crawl_current_page()
                if courses:
                    all_courses.extend(courses)
                    logger.info(f"第 {page} 页爬取完成，获取 {len(courses)} 门课程，累计 {len(all_courses)} 门")
                else:
                    logger.warning(f"第 {page} 页未获取到课程信息")
                
                # 尝试跳转到下一页
                if not self.go_to_next_page():
                    logger.info("已到达最后一页，爬取完成")
                    break
                
                page += 1
                
                # 随机延迟
                delay = random.uniform(2, 5)
                time.sleep(delay)
            
        except Exception as e:
            logger.error(f"爬取过程中发生错误: {e}")
        
        logger.info(f"课程爬取完成，总共获取 {len(all_courses)} 门课程信息")
        return all_courses
    
    def save_courses_to_file(self, courses: List[Dict[str, Any]]):
        """保存课程数据到文件"""
        if not courses:
            logger.warning("没有课程数据需要保存")
            return
        
        # 确保输出目录存在
        os.makedirs(self.output_dir, exist_ok=True)
        
        # 生成时间戳
        timestamp = time.strftime('%Y%m%d_%H%M%S')
        
        try:
            if self.output_format.lower() == "json":
                self.save_to_json(courses, f"xueyin_courses_{timestamp}.json")
            elif self.output_format.lower() == "csv":
                self.save_to_csv(courses, f"xueyin_courses_{timestamp}.csv")
            elif self.output_format.lower() == "excel":
                self.save_to_excel(courses, f"xueyin_courses_{timestamp}.xlsx")
            else:
                # 保存所有格式
                self.save_to_json(courses, f"xueyin_courses_{timestamp}.json")
                self.save_to_csv(courses, f"xueyin_courses_{timestamp}.csv")
                self.save_to_excel(courses, f"xueyin_courses_{timestamp}.xlsx")
            
            logger.info(f"课程数据已保存到 {self.output_dir} 目录")
            
        except Exception as e:
            logger.error(f"保存课程数据到文件失败: {e}")
    
    def save_to_json(self, courses: List[Dict[str, Any]], filename: str):
        """保存为JSON格式"""
        try:
            import json
            filepath = os.path.join(self.output_dir, filename)
            with open(filepath, 'w', encoding='utf-8') as f:
                json.dump(courses, f, ensure_ascii=False, indent=2)
            logger.info(f"JSON文件保存成功: {filepath}")
        except Exception as e:
            logger.error(f"保存JSON文件失败: {e}")
    
    def save_to_csv(self, courses: List[Dict[str, Any]], filename: str):
        """保存为CSV格式"""
        try:
            import pandas as pd
            filepath = os.path.join(self.output_dir, filename)
            
            # 处理tags字段
            df_data = []
            for course in courses:
                course_copy = course.copy()
                if 'tags' in course_copy and isinstance(course_copy['tags'], list):
                    course_copy['tags'] = ', '.join(course_copy['tags'])
                df_data.append(course_copy)
            
            df = pd.DataFrame(df_data)
            df.to_csv(filepath, index=False, encoding='utf-8-sig')
            logger.info(f"CSV文件保存成功: {filepath}")
        except Exception as e:
            logger.error(f"保存CSV文件失败: {e}")
    
    def save_to_excel(self, courses: List[Dict[str, Any]], filename: str):
        """保存为Excel格式"""
        try:
            import pandas as pd
            filepath = os.path.join(self.output_dir, filename)
            
            # 处理tags字段
            df_data = []
            for course in courses:
                course_copy = course.copy()
                if 'tags' in course_copy and isinstance(course_copy['tags'], list):
                    course_copy['tags'] = ', '.join(course_copy['tags'])
                df_data.append(course_copy)
            
            df = pd.DataFrame(df_data)
            df.to_excel(filepath, index=False, engine='openpyxl')
            logger.info(f"Excel文件保存成功: {filepath}")
        except Exception as e:
            logger.error(f"保存Excel文件失败: {e}")
    
    def run(self) -> bool:
        """运行爬虫"""
        try:
            logger.info("开始运行智能学银在线课程爬虫")
            
            # 创建数据库会话
            if self.use_database and self.db_manager:
                self.session_id = f"crawl_{int(time.time())}"
                success = self.db_manager.create_crawl_session(self.session_id, "智能爬虫")
                if success:
                    logger.info(f"数据库会话创建成功: {self.session_id}")
                else:
                    logger.warning("数据库会话创建失败，继续运行")
            
            # 设置WebDriver
            if not self.setup_driver():
                logger.error("WebDriver设置失败")
                return False
            
            # 访问课程列表页面
            try:
                self.driver.get(self.base_url)
                time.sleep(3)  # 等待页面加载
                logger.info(f"成功访问页面: {self.base_url}")
            except Exception as e:
                logger.error(f"访问页面失败: {e}")
                return False
            
            # 执行筛选操作，获取更多课程
            self.perform_filtering()
            
            # 开始爬取课程
            page_num = 1
            total_courses = 0
            success_pages = 0
            failed_pages = 0
            
            while page_num <= self.max_pages:
                logger.info(f"开始爬取第 {page_num} 页")
                
                # 爬取当前页面
                page_success, page_courses = self.crawl_current_page()
                
                if page_success and page_courses:
                    # 保存到数据库
                    if self.use_database and self.db_manager:
                        success_count = self.db_manager.insert_courses_batch(page_courses)
                        logger.info(f"第 {page_num} 页数据保存到数据库: {success_count}/{len(page_courses)} 成功")
                        
                        # 记录页面爬取日志
                        if self.use_database and self.db_manager:
                            self.db_manager.log_crawl_page(
                                self.session_id, 
                                page_num, 
                                self.driver.current_url,  # 添加page_url参数
                                len(page_courses), 
                                success_count,
                                "success"
                            )
                    
                    # 保存到文件
                    self.save_courses_to_file(page_courses)
                    
                    total_courses += len(page_courses)
                    success_pages += 1
                    logger.info(f"第 {page_num} 页爬取成功，发现 {len(page_courses)} 门课程")
                    
                    # 随机延迟
                    delay = random.uniform(self.min_delay, self.max_delay)
                    time.sleep(delay)
                    
                else:
                    failed_pages += 1
                    logger.warning(f"第 {page_num} 页爬取失败")
                    
                    # 记录失败日志
                    if self.use_database and self.db_manager:
                        self.db_manager.log_crawl_page(
                            self.session_id, 
                            page_num, 
                            self.driver.current_url,  # 添加page_url参数
                            0, 
                            0,
                            "failed"
                        )
                
                # 尝试跳转到下一页
                if not self.go_to_next_page():
                    logger.info("已到达最后一页，爬取完成")
                    break
                
                page_num += 1
                
                # 页面间延迟
                time.sleep(self.page_delay)
            
            # 更新数据库会话状态
            if self.use_database and self.db_manager:
                self.db_manager.update_crawl_session(
                    self.session_id,
                    total_pages=page_num-1,
                    total_courses=total_courses,
                    success_pages=success_pages,
                    failed_pages=failed_pages,
                    status='completed',
                    end_time=time.strftime('%Y-%m-%d %H:%M:%S')
                )
                logger.info("数据库会话状态更新完成")
            
            # 保存所有课程数据到文件
            if hasattr(self, 'all_courses') and self.all_courses:
                self.save_courses_to_file(self.all_courses)
            
            logger.info(f"爬取完成！总共爬取 {total_courses} 门课程，成功页数: {success_pages}，失败页数: {failed_pages}")
            return True
            
        except Exception as e:
            logger.error(f"爬虫运行失败: {e}")
            
            # 更新数据库会话状态为失败
            if self.use_database and self.db_manager and hasattr(self, 'session_id'):
                self.db_manager.update_crawl_session(
                    self.session_id, 
                    status='failed',
                    end_time=time.strftime('%Y-%m-%d %H:%M:%S')
                )
            
            return False
        
        finally:
            self.cleanup()
    
    def perform_filtering(self):
        """执行筛选操作，获取更多课程"""
        try:
            logger.info("开始执行筛选操作...")
            
            # 等待页面完全加载
            time.sleep(3)
            
            # 方法1: 尝试点击不同的课程类型
            category_selectors = [
                '#coursecategory li',           # 课程类型列表
                '.course-category li',          # 课程分类列表
                '[class*="category"] li',       # 包含category的类名
                '.filter-option li',            # 筛选选项
                '.category-item'                # 分类项
            ]
            
            categories_found = []
            for selector in category_selectors:
                try:
                    elements = self.driver.find_elements(By.CSS_SELECTOR, selector)
                    if elements:
                        for element in elements:
                            try:
                                text = element.text.strip()
                                if text and len(text) > 1 and len(text) < 20:
                                    # 排除空文本和过长的文本
                                    categories_found.append((element, text))
                            except:
                                continue
                        if categories_found:
                            break
                except Exception as e:
                    logger.debug(f"选择器 '{selector}' 查找失败: {e}")
                    continue
            
            if categories_found:
                logger.info(f"找到 {len(categories_found)} 个课程类型选项")
                
                # 尝试点击前几个选项
                for i, (element, text) in enumerate(categories_found[:5]):  # 限制前5个
                    try:
                        if element.is_enabled() and element.is_displayed():
                            # 滚动到元素位置
                            self.driver.execute_script("arguments[0].scrollIntoView();", element)
                            time.sleep(1)
                            
                            # 点击选项
                            element.click()
                            logger.info(f"点击课程类型: {text}")
                            
                            # 等待页面加载
                            time.sleep(3)
                            
                            # 检查是否有更多课程
                            course_elements = self.find_course_elements()
                            if len(course_elements) > 1:  # 如果找到多个课程
                                logger.info(f"课程类型 '{text}' 包含 {len(course_elements)} 门课程")
                                break
                            
                    except Exception as e:
                        logger.debug(f"点击课程类型 '{text}' 失败: {e}")
                        continue
            
            # 方法2: 尝试点击"全部"或"所有"选项
            all_selectors = [
                'a:contains("全部")',
                'a:contains("所有")',
                'a:contains("all")',
                'li:contains("全部")',
                'li:contains("所有")',
                '.all-courses',
                '.show-all'
            ]
            
            for selector in all_selectors:
                try:
                    elements = self.driver.find_elements(By.CSS_SELECTOR, selector)
                    for element in elements:
                        try:
                            text = element.text.strip().lower()
                            if any(keyword in text for keyword in ['全部', '所有', 'all']):
                                if element.is_enabled() and element.is_displayed():
                                    element.click()
                                    logger.info(f"点击显示全部课程: {text}")
                                    time.sleep(3)
                                    break
                        except:
                            continue
                except Exception as e:
                    logger.debug(f"选择器 '{selector}' 查找失败: {e}")
                    continue
            
            # 方法3: 尝试滚动页面加载更多内容
            try:
                logger.info("尝试滚动页面加载更多内容...")
                for i in range(3):  # 滚动3次
                    self.driver.execute_script("window.scrollTo(0, document.body.scrollHeight);")
                    time.sleep(2)
                    
                    # 检查是否有"加载更多"按钮
                    load_more_selectors = [
                        'button:contains("加载更多")',
                        'a:contains("加载更多")',
                        '.load-more',
                        '[class*="load-more"]'
                    ]
                    
                    for selector in load_more_selectors:
                        try:
                            elements = self.driver.find_elements(By.CSS_SELECTOR, selector)
                            for element in elements:
                                if element.is_enabled() and element.is_displayed():
                                    element.click()
                                    logger.info("点击加载更多按钮")
                                    time.sleep(3)
                                    break
                        except:
                            continue
                    
                    # 检查课程数量是否增加
                    course_elements = self.find_course_elements()
                    if len(course_elements) > 1:
                        logger.info(f"滚动后找到 {len(course_elements)} 门课程")
                        break
                        
            except Exception as e:
                logger.debug(f"滚动页面失败: {e}")
            
            logger.info("筛选操作完成")
            
        except Exception as e:
            logger.warning(f"执行筛选操作失败: {e}")

    def extract_course_chapters_from_api(self, soup: BeautifulSoup) -> List[Dict[str, str]]:
        """从API接口返回的页面中提取课程章节信息"""
        chapters = []
        
        try:
            logger.info("开始分析API接口返回的章节页面...")
            
            # 查找章节相关的元素
            chapter_selectors = [
                '.chapter-item',
                '.section-item',
                '.knowledge-item',
                '.catalog-item',
                'li[class*="chapter"]',
                'li[class*="section"]',
                '.chapter',
                '.section'
            ]
            
            for selector in chapter_selectors:
                try:
                    elements = soup.select(selector)
                    if elements:
                        logger.info(f"使用选择器 '{selector}' 找到 {len(elements)} 个章节元素")
                        
                        for element in elements:
                            try:
                                # 提取章节标题
                                title_selectors = ['.title', '.name', 'h3', 'h4', 'h5', 'strong', 'b', 'span']
                                title = ""
                                for title_selector in title_selectors:
                                    title_elem = element.select_one(title_selector)
                                    if title_elem and title_elem.get_text(strip=True):
                                        title = title_elem.get_text(strip=True)
                                        break
                                
                                if not title:
                                    # 如果没有找到标题元素，使用整个元素的文本
                                    title = element.get_text(strip=True)
                                
                                # 提取章节内容
                                content_selectors = ['.content', '.description', '.desc', 'p', '.text']
                                content = ""
                                for content_selector in content_selectors:
                                    content_elem = element.select_one(content_selector)
                                    if content_elem and content_elem.get_text(strip=True):
                                        content = content_elem.get_text(strip=True)
                                        break
                                
                                # 如果章节标题有意义且不是空内容
                                if (title and len(title) > 2 and len(title) < 200 and 
                                    'vjs' not in title.lower() and '节目段落' not in title):
                                    chapters.append({
                                        'title': title,
                                        'content': content[:300] if content else ''  # 限制内容长度
                                    })
                                    logger.info(f"提取章节: {title[:50]}...")
                                    
                            except Exception as e:
                                logger.debug(f"提取单个章节信息失败: {e}")
                                continue
                        
                        if chapters:
                            logger.info(f"使用选择器 '{selector}' 找到 {len(chapters)} 个章节")
                            break
                            
                except Exception as e:
                    logger.debug(f"选择器 '{selector}' 查找失败: {e}")
                    continue
            
            # 如果没有找到章节，尝试查找所有可能的章节相关元素
            if not chapters:
                logger.info("使用选择器未找到章节，尝试查找所有可能的章节相关元素...")
                try:
                    # 查找包含特定关键词的元素
                    keywords = ['章节', '课程', '单元', '模块', '课时', '讲']
                    for keyword in keywords:
                        elements = soup.find_all(text=lambda text: text and keyword in text)
                        if elements:
                            logger.info(f"找到包含 '{keyword}' 的文本元素: {len(elements)} 个")
                            for i, elem in enumerate(elements[:10]):
                                parent = elem.parent
                                if parent:
                                    text = parent.get_text(strip=True)
                                    if len(text) > 10 and len(text) < 200:
                                        logger.info(f"  相关元素 {i+1}: {text[:100]}...")
                                        chapters.append({
                                            'title': text,
                                            'content': ''
                                        })
                                        if len(chapters) >= 20:  # 限制数量
                                            break
                            if len(chapters) >= 20:
                                break
                                
                except Exception as e:
                    logger.debug(f"查找关键词元素失败: {e}")
            
            # 限制章节数量
            if len(chapters) > 50:
                chapters = chapters[:50]
                logger.info(f"章节数量过多，限制为前50个")
            
            logger.info(f"总共提取到 {len(chapters)} 个章节")
            
            # 输出前几个章节的详细信息用于调试
            for i, chapter in enumerate(chapters[:3]):
                logger.info(f"章节 {i+1}: 标题='{chapter['title']}', 内容='{chapter['content'][:100]}...'")
            
            return chapters
            
        except Exception as e:
            logger.debug(f"从API接口提取章节失败: {e}")
            return []


def main():
    """主函数"""
    # 配置日志
    logger.add("smart_xueyin_spider.log", rotation="1 day", retention="7 days", level="INFO")
    
    # 创建爬虫实例
    spider = SmartXueyinSpider(headless=True, wait_timeout=15)
    
    try:
        # 运行爬虫
        spider.run(output_format="all", max_pages=50)
    except KeyboardInterrupt:
        logger.info("用户中断爬虫运行")
    except Exception as e:
        logger.error(f"爬虫运行异常: {e}")


if __name__ == "__main__":
    main()
