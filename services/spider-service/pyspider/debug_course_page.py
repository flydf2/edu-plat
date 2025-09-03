#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
调试课程详情页面结构脚本
"""

import os
import sys
import time
from selenium import webdriver
from selenium.webdriver.chrome.service import Service
from selenium.webdriver.chrome.options import Options
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
from bs4 import BeautifulSoup
import json

def setup_driver():
    """设置WebDriver"""
    chrome_options = Options()
    chrome_options.add_argument('--headless')
    chrome_options.add_argument('--no-sandbox')
    chrome_options.add_argument('--disable-dev-shm-usage')
    chrome_options.add_argument('--disable-gpu')
    chrome_options.add_argument('--window-size=1920,1080')
    
    # 使用系统ChromeDriver
    service = Service('/usr/local/bin/chromedriver')
    driver = webdriver.Chrome(service=service, options=chrome_options)
    return driver

def analyze_course_page(course_url):
    """分析课程详情页面结构"""
    driver = setup_driver()
    
    try:
        print(f"正在分析页面: {course_url}")
        driver.get(course_url)
        time.sleep(3)
        
        # 获取初始页面源码
        initial_source = driver.page_source
        print("初始页面加载完成")
        
        # 查找课程章节按钮
        chapter_button = None
        selectors = [
            'li[name="courseChapter"]',
            'li#li_knowledge-catalog',
            'li:contains("课程章节")'
        ]
        
        for selector in selectors:
            try:
                if ':contains' in selector:
                    # 处理:contains选择器
                    elements = driver.find_elements(By.TAG_NAME, 'li')
                    for elem in elements:
                        if '课程章节' in elem.text:
                            chapter_button = elem
                            break
                else:
                    elements = driver.find_elements(By.CSS_SELECTOR, selector)
                    if elements:
                        chapter_button = elements[0]
                        break
            except Exception as e:
                print(f"选择器 {selector} 失败: {e}")
                continue
        
        if chapter_button:
            print(f"找到课程章节按钮: {chapter_button.text}")
            print(f"按钮HTML: {chapter_button.get_attribute('outerHTML')}")
            
            # 点击前截图保存
            driver.save_screenshot('before_click.png')
            print("已保存点击前截图: before_click.png")
            
            # 点击课程章节按钮
            driver.execute_script("arguments[0].scrollIntoView();", chapter_button)
            time.sleep(1)
            chapter_button.click()
            print("已点击课程章节按钮")
            
            # 等待内容加载
            time.sleep(5)
            
            # 点击后截图保存
            driver.save_screenshot('after_click.png')
            print("已保存点击后截图: after_click.png")
            
            # 获取点击后的页面源码
            after_click_source = driver.page_source
            
            # 分析页面变化
            print("\n=== 页面变化分析 ===")
            
            # 查找可能的章节内容
            soup = BeautifulSoup(after_click_source, 'lxml')
            
            # 尝试多种选择器
            chapter_selectors = [
                '.course-chapters',
                '.chapters',
                '.course-sections',
                '.sections',
                '[class*="chapter"]',
                '[class*="section"]',
                '.course-outline',
                '.outline',
                '.knowledge-catalog',
                '.catalog'
            ]
            
            for selector in chapter_selectors:
                elements = soup.select(selector)
                if elements:
                    print(f"\n选择器 '{selector}' 找到 {len(elements)} 个元素:")
                    for i, elem in enumerate(elements[:3]):  # 只显示前3个
                        print(f"  元素 {i+1}: {elem.get_text(strip=True)[:100]}...")
                        print(f"  HTML: {elem.get_attribute('outerHTML')[:200]}...")
            
            # 查找所有列表项
            list_items = soup.find_all(['li', 'div'], class_=lambda x: x and any(keyword in x.lower() for keyword in ['chapter', 'section', 'lesson', 'unit']))
            if list_items:
                print(f"\n找到 {len(list_items)} 个可能的章节元素:")
                for i, item in enumerate(list_items[:5]):  # 只显示前5个
                    print(f"  章节 {i+1}: {item.get_text(strip=True)[:100]}...")
                    print(f"  HTML: {item.get_attribute('outerHTML')[:200]}...")
            
            # 保存页面源码
            with open('course_page_after_click.html', 'w', encoding='utf-8') as f:
                f.write(after_click_source)
            print("已保存点击后页面源码: course_page_after_click.html")
            
            # 查找JavaScript事件
            scripts = soup.find_all('script')
            print(f"\n找到 {len(scripts)} 个脚本标签")
            for i, script in enumerate(scripts):
                if script.string and ('chapter' in script.string.lower() or 'catalog' in script.string.lower()):
                    print(f"  脚本 {i+1} 包含章节相关代码: {script.string[:200]}...")
            
        else:
            print("未找到课程章节按钮")
            
    except Exception as e:
        print(f"分析失败: {e}")
        import traceback
        traceback.print_exc()
    
    finally:
        driver.quit()

def main():
    """主函数"""
    print("=" * 50)
    print("课程详情页面结构分析脚本")
    print("=" * 50)
    
    # 测试课程URL
    course_url = "https://www.xueyinonline.com/detail/250661279"
    
    analyze_course_page(course_url)
    
    print("\n分析完成！请查看生成的截图和HTML文件。")

if __name__ == "__main__":
    main()
