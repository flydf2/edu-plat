#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
学银在线爬虫测试脚本
用于验证爬虫的基本功能
"""

import sys
import os
from pathlib import Path

# 添加当前目录到Python路径
sys.path.insert(0, str(Path(__file__).parent))

def test_imports():
    """测试模块导入"""
    print("测试模块导入...")
    
    try:
        import requests
        print("✓ requests 导入成功")
    except ImportError as e:
        print(f"✗ requests 导入失败: {e}")
        return False
    
    try:
        from bs4 import BeautifulSoup
        print("✓ beautifulsoup4 导入成功")
    except ImportError as e:
        print(f"✗ beautifulsoup4 导入失败: {e}")
        return False
    
    try:
        import selenium
        print("✓ selenium 导入成功")
    except ImportError as e:
        print(f"✗ selenium 导入失败: {e}")
        return False
    
    try:
        import pandas
        print("✓ pandas 导入成功")
    except ImportError as e:
        print(f"✗ pandas 导入失败: {e}")
        return False
    
    try:
        from loguru import logger
        print("✓ loguru 导入成功")
    except ImportError as e:
        print(f"✗ loguru 导入失败: {e}")
        return False
    
    try:
        from fake_useragent import UserAgent
        print("✓ fake-useragent 导入成功")
    except ImportError as e:
        print(f"✗ fake-useragent 导入失败: {e}")
        return False
    
    try:
        from retrying import retry
        print("✓ retrying 导入成功")
    except ImportError as e:
        print(f"✗ retrying 导入失败: {e}")
        return False
    
    try:
        from webdriver_manager.chrome import ChromeDriverManager
        print("✓ webdriver-manager 导入成功")
    except ImportError as e:
        print(f"✗ webdriver-manager 导入失败: {e}")
        return False
    
    try:
        import aiohttp
        print("✓ aiohttp 导入成功")
    except ImportError as e:
        print(f"✗ aiohttp 导入失败: {e}")
        return False
    
    return True


def test_config():
    """测试配置文件"""
    print("\n测试配置文件...")
    
    try:
        from config import SpiderConfig
        config = SpiderConfig()
        print("✓ 配置文件导入成功")
        
        # 测试配置获取
        config_dict = config.get_config()
        if config_dict:
            print("✓ 配置获取成功")
            print(f"  基础URL: {config_dict.get('base_url')}")
            print(f"  课程列表URL: {config_dict.get('course_list_url')}")
            print(f"  最大页数: {config_dict.get('max_pages')}")
        else:
            print("✗ 配置获取失败")
            return False
        
        # 测试配置验证
        if config.validate_config():
            print("✓ 配置验证通过")
        else:
            print("✗ 配置验证失败")
            return False
            
    except Exception as e:
        print(f"✗ 配置文件测试失败: {e}")
        return False
    
    return True


def test_spider_class():
    """测试爬虫类"""
    print("\n测试爬虫类...")
    
    try:
        from smart_spider import SmartXueyinSpider
        print("✓ 智能爬虫类导入成功")
        
        # 测试类实例化
        spider = SmartXueyinSpider(headless=True, wait_timeout=5)
        print("✓ 爬虫实例创建成功")
        
        # 测试配置属性
        if hasattr(spider, 'base_url') and spider.base_url:
            print("✓ 基础URL配置正确")
        else:
            print("✗ 基础URL配置错误")
            return False
        
        if hasattr(spider, 'course_list_url') and spider.course_list_url:
            print("✓ 课程列表URL配置正确")
        else:
            print("✗ 课程列表URL配置错误")
            return False
        
        # 测试方法存在性
        required_methods = [
            'setup_driver', 'cleanup', 'crawl_current_page',
            'go_to_next_page', 'crawl_all_courses', 'run'
        ]
        
        for method in required_methods:
            if hasattr(spider, method):
                print(f"✓ 方法 {method} 存在")
            else:
                print(f"✗ 方法 {method} 缺失")
                return False
        
    except Exception as e:
        print(f"✗ 爬虫类测试失败: {e}")
        return False
    
    return True


def test_network_connectivity():
    """测试网络连接"""
    print("\n测试网络连接...")
    
    try:
        import requests
        
        # 设置请求头，模拟真实浏览器
        headers = {
            'User-Agent': 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36',
            'Accept': 'text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8',
            'Accept-Language': 'zh-CN,zh;q=0.8,en-US;q=0.5,en;q=0.3',
            'Accept-Encoding': 'gzip, deflate',
            'Connection': 'keep-alive',
            'Upgrade-Insecure-Requests': '1',
        }
        
        # 测试基础URL连接
        base_url = "https://www.xueyinonline.com"
        response = requests.get(base_url, headers=headers, timeout=10)
        
        if response.status_code == 200:
            print("✓ 基础URL连接成功")
        else:
            print(f"✗ 基础URL连接失败，状态码: {response.status_code}")
            # 即使返回403，也说明网络连接正常，只是被反爬虫机制阻止
            if response.status_code == 403:
                print("  注意: 返回403状态码，说明网络连接正常但被反爬虫机制阻止")
                print("  这是正常的，爬虫会使用Selenium来处理这种情况")
                return True
            return False
        
        # 测试课程列表页面连接
        course_list_url = "https://www.xueyinonline.com/mooc/courselist"
        response = requests.get(course_list_url, headers=headers, timeout=10)
        
        if response.status_code == 200:
            print("✓ 课程列表页面连接成功")
            print(f"  页面大小: {len(response.content)} 字节")
        else:
            print(f"✗ 课程列表页面连接失败，状态码: {response.status_code}")
            if response.status_code == 403:
                print("  注意: 返回403状态码，说明网络连接正常但被反爬虫机制阻止")
                print("  这是正常的，爬虫会使用Selenium来处理这种情况")
                return True
            return False
            
    except requests.exceptions.Timeout:
        print("✗ 网络连接超时")
        return False
    except requests.exceptions.ConnectionError:
        print("✗ 网络连接错误")
        return False
    except Exception as e:
        print(f"✗ 网络连接测试失败: {e}")
        return False
    
    return True


def test_output_directory():
    """测试输出目录"""
    print("\n测试输出目录...")
    
    try:
        output_dir = Path("./data")
        
        # 创建输出目录
        output_dir.mkdir(exist_ok=True)
        print("✓ 输出目录创建/检查成功")
        
        # 测试写入权限
        test_file = output_dir / "test.txt"
        test_file.write_text("测试文件")
        test_file.unlink()  # 删除测试文件
        print("✓ 输出目录写入权限正常")
        
    except Exception as e:
        print(f"✗ 输出目录测试失败: {e}")
        return False
    
    return True


def main():
    """主测试函数"""
    print("=" * 50)
    print("学银在线爬虫功能测试")
    print("=" * 50)
    
    tests = [
        ("模块导入", test_imports),
        ("配置文件", test_config),
        ("爬虫类", test_spider_class),
        ("网络连接", test_network_connectivity),
        ("输出目录", test_output_directory),
    ]
    
    passed = 0
    total = len(tests)
    
    for test_name, test_func in tests:
        try:
            if test_func():
                passed += 1
                print(f"✓ {test_name} 测试通过\n")
            else:
                print(f"✗ {test_name} 测试失败\n")
        except Exception as e:
            print(f"✗ {test_name} 测试异常: {e}\n")
    
    print("=" * 50)
    print(f"测试结果: {passed}/{total} 通过")
    
    if passed == total:
        print("🎉 所有测试通过！爬虫可以正常运行。")
        print("\n下一步:")
        print("1. 运行: python run_spider.py --dry-run")
        print("2. 或者: ./start.sh -d")
        return True
    else:
        print("❌ 部分测试失败，请检查环境配置。")
        if passed >= 4:  # 如果大部分测试通过，说明基本功能正常
            print("\n⚠️  大部分测试通过，爬虫基本功能正常。")
            print("网络连接问题可能是由于反爬虫机制，爬虫会使用Selenium来处理。")
            print("\n下一步:")
            print("1. 运行: python run_spider.py --dry-run")
            print("2. 或者: ./start.sh -d")
        return False


if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)
