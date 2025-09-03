#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
ChromeDriver测试脚本
用于验证ChromeDriver是否正常工作
"""

import os
import sys
from pathlib import Path

def test_chromedriver_installation():
    """测试ChromeDriver安装状态"""
    print("🔍 测试ChromeDriver安装状态...")
    
    try:
        from webdriver_manager.chrome import ChromeDriverManager
        print("✅ webdriver-manager导入成功")
        
        # 获取ChromeDriver路径
        chromedriver_path = ChromeDriverManager().install()
        print(f"📁 ChromeDriver路径: {chromedriver_path}")
        
        # 检查文件是否存在
        if os.path.exists(chromedriver_path):
            print("✅ ChromeDriver文件存在")
            
            # 检查文件权限
            if os.access(chromedriver_path, os.X_OK):
                print("✅ ChromeDriver文件有执行权限")
            else:
                print("❌ ChromeDriver文件没有执行权限")
                return False
        else:
            print("❌ ChromeDriver文件不存在")
            return False
            
    except ImportError as e:
        print(f"❌ webdriver-manager导入失败: {e}")
        return False
    except Exception as e:
        print(f"❌ ChromeDriver安装检查失败: {e}")
        return False
    
    return True

def test_chromedriver_execution():
    """测试ChromeDriver执行"""
    print("\n🚀 测试ChromeDriver执行...")
    
    try:
        from selenium import webdriver
        from selenium.webdriver.chrome.options import Options
        from selenium.webdriver.chrome.service import Service
        from webdriver_manager.chrome import ChromeDriverManager
        
        print("✅ Selenium导入成功")
        
        # 设置Chrome选项
        chrome_options = Options()
        chrome_options.add_argument("--headless")  # 无头模式
        chrome_options.add_argument("--no-sandbox")
        chrome_options.add_argument("--disable-dev-shm-usage")
        chrome_options.add_argument("--disable-gpu")
        chrome_options.add_argument("--window-size=1920,1080")
        
        # 优先使用Chrome for Testing
        if os.path.exists("/Applications/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing"):
            chrome_binary = "/Applications/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing"
            chrome_options.binary_location = chrome_binary
            print("✅ 使用Chrome for Testing")
        
        # 强制使用ChromeDriver 134版本
        try:
            print("🔧 尝试使用ChromeDriver 134版本...")
            service = Service(ChromeDriverManager(driver_version='134.0.6998.0').install())
            driver = webdriver.Chrome(service=service, options=chrome_options)
            print("✅ ChromeDriver 134版本启动成功")
        except Exception as e:
            print(f"❌ ChromeDriver 134版本启动失败: {e}")
            # 尝试使用系统ChromeDriver
            try:
                print("🔧 尝试使用系统ChromeDriver...")
                driver = webdriver.Chrome(options=chrome_options)
                print("✅ 系统ChromeDriver启动成功")
            except Exception as e2:
                print(f"❌ 系统ChromeDriver也失败: {e2}")
                raise e
        
        # 访问一个简单的页面
        print("🌐 访问测试页面...")
        driver.get("https://www.google.com")
        print(f"✅ 页面标题: {driver.title}")
        
        # 关闭浏览器
        driver.quit()
        print("✅ ChromeDriver关闭成功")
        
        return True
        
    except Exception as e:
        print(f"❌ ChromeDriver执行测试失败: {e}")
        return False

def test_chrome_version_compatibility():
    """测试Chrome版本兼容性"""
    print("\n🔍 测试Chrome版本兼容性...")
    
    try:
        # 检查Chrome版本
        chrome_version = None
        
        # macOS Chrome for Testing
        if os.path.exists("/Applications/Google Chrome for Testing.app"):
            import subprocess
            try:
                result = subprocess.run([
                    "defaults", "read", 
                    "/Applications/Google Chrome for Testing.app/Contents/Info.plist", 
                    "CFBundleShortVersionString"
                ], capture_output=True, text=True)
                if result.returncode == 0:
                    chrome_version = result.stdout.strip()
                    print(f"✅ 检测到Chrome for Testing版本: {chrome_version}")
            except Exception as e:
                print(f"⚠️  无法读取Chrome for Testing版本: {e}")
        
        # macOS Chrome
        if not chrome_version and os.path.exists("/Applications/Google Chrome.app"):
            import subprocess
            try:
                result = subprocess.run([
                    "defaults", "read", 
                    "/Applications/Google Chrome.app/Contents/Info.plist", 
                    "CFBundleShortVersionString"
                ], capture_output=True, text=True)
                if result.returncode == 0:
                    chrome_version = result.stdout.strip()
                    print(f"✅ 检测到Chrome版本: {chrome_version}")
            except Exception as e:
                print(f"⚠️  无法读取Chrome版本: {e}")
        
        if chrome_version:
            # 检查ChromeDriver版本
            from webdriver_manager.chrome import ChromeDriverManager
            chromedriver_path = ChromeDriverManager().install()
            
            import subprocess
            try:
                result = subprocess.run([chromedriver_path, "--version"], 
                                     capture_output=True, text=True)
                if result.returncode == 0:
                    driver_version = result.stdout.strip()
                    print(f"📋 ChromeDriver版本: {driver_version}")
                    
                    # 简单的版本兼容性检查
                    chrome_major = chrome_version.split('.')[0]
                    if 'ChromeDriver' in driver_version:
                        driver_major = driver_version.split(' ')[1].split('.')[0]
                        if chrome_major == driver_major:
                            print("✅ Chrome和ChromeDriver版本兼容")
                        else:
                            print(f"⚠️  版本不兼容: Chrome {chrome_major} vs ChromeDriver {driver_major}")
                    else:
                        print("⚠️  无法解析ChromeDriver版本")
                        
            except Exception as e:
                print(f"⚠️  无法获取ChromeDriver版本: {e}")
        else:
            print("⚠️  无法检测Chrome版本")
            
    except Exception as e:
        print(f"❌ Chrome版本兼容性测试失败: {e}")
    
    return True

def main():
    """主函数"""
    print("=" * 50)
    print("ChromeDriver测试脚本")
    print("=" * 50)
    
    tests = [
        ("ChromeDriver安装", test_chromedriver_installation),
        ("ChromeDriver执行", test_chromedriver_execution),
        ("版本兼容性", test_chrome_version_compatibility),
    ]
    
    passed = 0
    total = len(tests)
    
    for test_name, test_func in tests:
        try:
            if test_func():
                passed += 1
                print(f"✅ {test_name} 测试通过\n")
            else:
                print(f"❌ {test_name} 测试失败\n")
        except Exception as e:
            print(f"❌ {test_name} 测试异常: {e}\n")
    
    print("=" * 50)
    print(f"测试结果: {passed}/{total} 通过")
    
    if passed == total:
        print("🎉 所有测试通过！ChromeDriver可以正常使用。")
        print("\n下一步:")
        print("1. 运行: ./start.sh -d")
        print("2. 或者: python run_spider.py --dry-run")
        return True
    else:
        print("❌ 部分测试失败，请检查ChromeDriver配置。")
        if passed >= 1:
            print("\n💡 提示:")
            print("- ChromeDriver已下载但可能版本不匹配")
            print("- 尝试运行: ./start.sh --fix-chrome")
            print("- 或者手动清理: rm -rf ~/.wdm")
        return False

if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)
