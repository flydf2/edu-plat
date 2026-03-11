#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
学银在线课程爬虫
爬取 https://www.xueyinonline.com/mooc/courselist 的所有课程信息
"""

import json
import time
import random
import asyncio
import aiohttp
from typing import Dict, List, Optional, Any
from dataclasses import dataclass, asdict
from urllib.parse import urljoin, urlparse
import pandas as pd
from loguru import logger
from fake_useragent import UserAgent
from retrying import retry
from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
from selenium.webdriver.chrome.options import Options
from selenium.webdriver.chrome.service import Service
from webdriver_manager.chrome import ChromeDriverManager
from bs4 import BeautifulSoup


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


class XueyinSpider:
    """学银在线课程爬虫"""
    
    def __init__(self, headless: bool = True, max_retries: int = 3):
        self.base_url = "https://www.xueyinonline.com"
        self.course_list_url = "https://www.xueyinonline.com/mooc/courselist"
        self.headless = headless
        self.max_retries = max_retries
        self.ua = UserAgent()
        self.driver = None
        self.session = None
        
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
        
        logger.info("学银在线爬虫初始化完成")
    
    async def __aenter__(self):
        """异步上下文管理器入口"""
        await self.setup_session()
        return self
    
    async def __aexit__(self, exc_type, exc_val, exc_tb):
        """异步上下文管理器出口"""
        await self.cleanup()
    
    async def setup_session(self):
        """设置异步HTTP会话"""
        timeout = aiohttp.ClientTimeout(total=30)
        connector = aiohttp.TCPConnector(limit=10, limit_per_host=5)
        self.session = aiohttp.ClientSession(
            timeout=timeout,
            connector=connector,
            headers={'User-Agent': self.ua.random}
        )
        logger.info("异步HTTP会话设置完成")
    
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
            chrome_options.add_argument(f"--user-agent={self.ua.random}")
            
            # 自动下载ChromeDriver
            service = Service(ChromeDriverManager().install())
            self.driver = webdriver.Chrome(service=service, options=chrome_options)
            logger.info("Selenium WebDriver设置完成")
            return True
        except Exception as e:
            logger.error(f"WebDriver设置失败: {e}")
            return False
    
    async def cleanup(self):
        """清理资源"""
        if self.session:
            await self.session.close()
        if self.driver:
            self.driver.quit()
        logger.info("资源清理完成")
    
    @retry(stop_max_attempt_number=3, wait_fixed=2000)
    async def fetch_page(self, url: str, params: Optional[Dict] = None) -> Optional[str]:
        """获取页面内容"""
        try:
            headers = {
                'User-Agent': self.ua.random,
                'Accept': 'text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8',
                'Accept-Language': 'zh-CN,zh;q=0.8,en-US;q=0.5,en;q=0.3',
                'Accept-Encoding': 'gzip, deflate',
                'Connection': 'keep-alive',
                'Upgrade-Insecure-Requests': '1',
            }
            
            async with self.session.get(url, params=params, headers=headers) as response:
                if response.status == 200:
                    content = await response.text()
                    logger.info(f"成功获取页面: {url}")
                    return content
                else:
                    logger.warning(f"页面获取失败: {url}, 状态码: {response.status}")
                    return None
        except Exception as e:
            logger.error(f"获取页面异常: {url}, 错误: {e}")
            return None
    
    def parse_course_list_page(self, html: str) -> List[Dict[str, Any]]:
        """解析课程列表页面"""
        courses = []
        try:
            soup = BeautifulSoup(html, 'lxml')
            
            # 查找课程卡片容器
            course_cards = soup.find_all('div', class_='course-card') or \
                          soup.find_all('div', class_='course-item') or \
                          soup.find_all('div', class_='course')
            
            if not course_cards:
                # 尝试其他可能的选择器
                course_cards = soup.find_all('div', attrs={'data-type': 'course'}) or \
                              soup.find_all('div', class_=lambda x: x and 'course' in x.lower())
            
            logger.info(f"找到 {len(course_cards)} 个课程卡片")
            
            for card in course_cards:
                try:
                    course_info = self.extract_course_info(card)
                    if course_info:
                        courses.append(course_info)
                except Exception as e:
                    logger.warning(f"解析课程卡片失败: {e}")
                    continue
            
        except Exception as e:
            logger.error(f"解析课程列表页面失败: {e}")
        
        return courses
    
    def extract_course_info(self, card) -> Optional[Dict[str, Any]]:
        """从课程卡片中提取课程信息"""
        try:
            # 课程名称
            name_elem = card.find('h3') or card.find('h4') or card.find('h5') or \
                        card.find('div', class_='title') or card.find('div', class_='name')
            course_name = name_elem.get_text(strip=True) if name_elem else "未知课程"
            
            # 课程链接
            link_elem = card.find('a')
            course_url = urljoin(self.base_url, link_elem.get('href', '')) if link_elem else ""
            
            # 课程ID (从URL或data属性中提取)
            course_id = ""
            if course_url:
                parsed = urlparse(course_url)
                course_id = parsed.path.split('/')[-1] if parsed.path else ""
            
            # 教师信息
            teacher_elem = card.find('div', class_='teacher') or card.find('span', class_='teacher') or \
                          card.find('div', class_='author')
            teacher = teacher_elem.get_text(strip=True) if teacher_elem else "未知教师"
            
            # 学校信息
            school_elem = card.find('div', class_='school') or card.find('span', class_='school') or \
                         card.find('div', class_='institution')
            school = school_elem.get_text(strip=True) if school_elem else "未知学校"
            
            # 学生数量
            students_elem = card.find('div', class_='students') or card.find('span', class_='students') or \
                           card.find('div', class_='enrollment')
            students_text = students_elem.get_text(strip=True) if students_elem else "0"
            students_count = self.extract_number(students_text)
            
            # 课程封面
            img_elem = card.find('img')
            cover_image = urljoin(self.base_url, img_elem.get('src', '')) if img_elem else ""
            
            # 课程描述
            desc_elem = card.find('div', class_='description') or card.find('div', class_='desc') or \
                       card.find('p', class_='summary')
            description = desc_elem.get_text(strip=True) if desc_elem else ""
            
            # 课程时长
            duration_elem = card.find('div', class_='duration') or card.find('span', class_='duration') or \
                           card.find('div', class_='time')
            duration = duration_elem.get_text(strip=True) if duration_elem else ""
            
            # 价格信息
            price_elem = card.find('div', class_='price') or card.find('span', class_='price') or \
                        card.find('div', class_='cost')
            price = price_elem.get_text(strip=True) if price_elem else "免费"
            
            # 标签
            tags = []
            tag_elems = card.find_all('span', class_='tag') or card.find_all('div', class_='tag')
            for tag_elem in tag_elems:
                tag_text = tag_elem.get_text(strip=True)
                if tag_text:
                    tags.append(tag_text)
            
            return {
                'course_id': course_id,
                'course_name': course_name,
                'course_type': "学银慕课",  # 默认值，后续可通过筛选获取
                'level': "本科",  # 默认值
                'subject': "公共基础课",  # 默认值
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
                'updated_at': time.strftime('%Y-%m-%d %H:%M:%S')
            }
            
        except Exception as e:
            logger.warning(f"提取课程信息失败: {e}")
            return None
    
    def extract_number(self, text: str) -> int:
        """从文本中提取数字"""
        try:
            import re
            numbers = re.findall(r'\d+', text)
            return int(numbers[0]) if numbers else 0
        except:
            return 0
    
    async def crawl_course_list(self, page: int = 1, page_size: int = 20) -> List[Dict[str, Any]]:
        """爬取课程列表页面"""
        try:
            params = {
                'page': page,
                'size': page_size,
                'type': 'all',
                'level': 'all',
                'subject': 'all'
            }
            
            html = await self.fetch_page(self.course_list_url, params)
            if html:
                courses = self.parse_course_list_page(html)
                logger.info(f"第 {page} 页爬取完成，获取 {len(courses)} 门课程")
                return courses
            else:
                logger.warning(f"第 {page} 页获取失败")
                return []
                
        except Exception as e:
            logger.error(f"爬取第 {page} 页失败: {e}")
            return []
    
    async def crawl_all_courses(self, max_pages: int = 100) -> List[Dict[str, Any]]:
        """爬取所有课程信息"""
        all_courses = []
        page = 1
        
        logger.info(f"开始爬取课程信息，最大页数: {max_pages}")
        
        while page <= max_pages:
            try:
                courses = await self.crawl_course_list(page)
                if not courses:
                    logger.info(f"第 {page} 页没有课程，爬取完成")
                    break
                
                all_courses.extend(courses)
                logger.info(f"累计获取 {len(all_courses)} 门课程")
                
                # 随机延迟，避免被反爬
                delay = random.uniform(1, 3)
                await asyncio.sleep(delay)
                
                page += 1
                
            except Exception as e:
                logger.error(f"爬取第 {page} 页时发生错误: {e}")
                page += 1
                continue
        
        logger.info(f"课程爬取完成，总共获取 {len(all_courses)} 门课程")
        return all_courses
    
    def save_to_json(self, courses: List[Dict[str, Any]], filename: str = "xueyin_courses.json"):
        """保存课程信息到JSON文件"""
        try:
            with open(filename, 'w', encoding='utf-8') as f:
                json.dump(courses, f, ensure_ascii=False, indent=2)
            logger.info(f"课程信息已保存到 {filename}")
        except Exception as e:
            logger.error(f"保存JSON文件失败: {e}")
    
    def save_to_csv(self, courses: List[Dict[str, Any]], filename: str = "xueyin_courses.csv"):
        """保存课程信息到CSV文件"""
        try:
            df = pd.DataFrame(courses)
            df.to_csv(filename, index=False, encoding='utf-8-sig')
            logger.info(f"课程信息已保存到 {filename}")
        except Exception as e:
            logger.error(f"保存CSV文件失败: {e}")
    
    def save_to_excel(self, courses: List[Dict[str, Any]], filename: str = "xueyin_courses.xlsx"):
        """保存课程信息到Excel文件"""
        try:
            df = pd.DataFrame(courses)
            df.to_excel(filename, index=False, engine='openpyxl')
            logger.info(f"课程信息已保存到 {filename}")
        except Exception as e:
            logger.error(f"保存Excel文件失败: {e}")
    
    async def run(self, output_format: str = "json", max_pages: int = 100):
        """运行爬虫"""
        try:
            logger.info("开始运行学银在线课程爬虫")
            
            # 爬取所有课程
            courses = await self.crawl_all_courses(max_pages)
            
            if not courses:
                logger.warning("没有获取到任何课程信息")
                return
            
            # 保存数据
            timestamp = time.strftime('%Y%m%d_%H%M%S')
            
            if output_format.lower() == "json":
                self.save_to_json(courses, f"xueyin_courses_{timestamp}.json")
            elif output_format.lower() == "csv":
                self.save_to_csv(courses, f"xueyin_courses_{timestamp}.csv")
            elif output_format.lower() == "excel":
                self.save_to_excel(courses, f"xueyin_courses_{timestamp}.xlsx")
            else:
                # 保存所有格式
                self.save_to_json(courses, f"xueyin_courses_{timestamp}.json")
                self.save_to_csv(courses, f"xueyin_courses_{timestamp}.csv")
                self.save_to_excel(courses, f"xueyin_courses_{timestamp}.xlsx")
            
            logger.info(f"爬虫运行完成，共获取 {len(courses)} 门课程信息")
            
        except Exception as e:
            logger.error(f"爬虫运行失败: {e}")


async def main():
    """主函数"""
    # 配置日志
    logger.add("xueyin_spider.log", rotation="1 day", retention="7 days", level="INFO")
    
    # 创建爬虫实例
    spider = XueyinSpider(headless=True, max_retries=3)
    
    try:
        # 运行爬虫
        await spider.run(output_format="all", max_pages=50)
    except KeyboardInterrupt:
        logger.info("用户中断爬虫运行")
    except Exception as e:
        logger.error(f"爬虫运行异常: {e}")
    finally:
        await spider.cleanup()


if __name__ == "__main__":
    asyncio.run(main())
