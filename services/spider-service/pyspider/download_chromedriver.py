#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
下载匹配版本的ChromeDriver脚本
"""

import os
import sys
import subprocess
import requests
import zipfile
import tarfile
from pathlib import Path

def get_chrome_version():
    """获取Chrome版本"""
    try:
        # macOS Chrome for Testing
        if os.path.exists("/Applications/Google Chrome for Testing.app"):
            result = subprocess.run([
                "defaults", "read", 
                "/Applications/Google Chrome for Testing.app/Contents/Info.plist", 
                "CFBundleShortVersionString"
            ], capture_output=True, text=True)
            if result.returncode == 0:
                version = result.stdout.strip()
                print(f"✅ 检测到Chrome for Testing版本: {version}")
                return version
        
        # macOS Chrome
        if os.path.exists("/Applications/Google Chrome.app"):
            result = subprocess.run([
                "defaults", "read", 
                "/Applications/Google Chrome.app/Contents/Info.plist", 
                "CFBundleShortVersionString"
            ], capture_output=True, text=True)
            if result.returncode == 0:
                version = result.stdout.strip()
                print(f"✅ 检测到Chrome版本: {version}")
                return version
        
        # Linux Chrome
        for cmd in ["google-chrome", "google-chrome-stable"]:
            try:
                result = subprocess.run([cmd, "--version"], capture_output=True, text=True)
                if result.returncode == 0:
                    version = result.stdout.strip().split()[-1]
                    print(f"✅ 检测到Chrome版本: {version}")
                    return version
            except FileNotFoundError:
                continue
                
    except Exception as e:
        print(f"❌ 获取Chrome版本失败: {e}")
    
    return None

def get_chromedriver_version(chrome_version):
    """根据Chrome版本获取对应的ChromeDriver版本"""
    if not chrome_version:
        return None
    
    # 提取主版本号
    major_version = chrome_version.split('.')[0]
    
    # ChromeDriver版本映射（Chrome for Testing通常兼容性更好）
    # 尝试下载一个兼容的版本
    version_mapping = {
        "134": "134.0.6998.0",  # 精确版本
        "135": "135.0.7000.0",
        "136": "136.0.7000.0",
        "137": "137.0.7000.0",
        "138": "138.0.7000.0",
        "139": "139.0.7000.0",
    }
    
    if major_version in version_mapping:
        return version_mapping[major_version]
    
    # 如果没有精确匹配，返回主版本号
    return f"{major_version}.0.7000.0"

def download_chromedriver(version, platform="mac64"):
    """下载指定版本的ChromeDriver"""
    try:
        # 尝试多个可能的版本
        possible_versions = [
            version,
            f"{version.split('.')[0]}.0.7000.0",  # 主版本.0.7000.0
            f"{version.split('.')[0]}.0.0.0",      # 主版本.0.0.0
        ]
        
        for try_version in possible_versions:
            # ChromeDriver下载URL
            base_url = "https://chromedriver.storage.googleapis.com"
            download_url = f"{base_url}/{try_version}/chromedriver_{platform}.zip"
            
            print(f"📥 尝试下载ChromeDriver {try_version}...")
            print(f"🔗 下载地址: {download_url}")
            
            try:
                # 检查URL是否可用
                response = requests.head(download_url)
                if response.status_code == 200:
                    print(f"✅ 找到可用版本: {try_version}")
                    break
                else:
                    print(f"❌ 版本 {try_version} 不可用")
                    continue
            except Exception as e:
                print(f"⚠️  检查版本 {try_version} 失败: {e}")
                continue
        else:
            print("❌ 所有尝试的版本都不可用")
            return None
        
        # 创建下载目录
        download_dir = Path.home() / ".wdm" / "drivers" / "chromedriver" / platform / try_version
        download_dir.mkdir(parents=True, exist_ok=True)
        
        # 下载文件
        response = requests.get(download_url, stream=True)
        response.raise_for_status()
        
        zip_path = download_dir / "chromedriver.zip"
        with open(zip_path, 'wb') as f:
            for chunk in response.iter_content(chunk_size=8192):
                f.write(chunk)
        
        print(f"✅ 下载完成: {zip_path}")
        
        # 解压文件
        print("📦 解压文件...")
        with zipfile.ZipFile(zip_path, 'r') as zip_ref:
            zip_ref.extractall(download_dir)
        
        # 删除zip文件
        zip_path.unlink()
        
        # 设置执行权限
        chromedriver_path = download_dir / "chromedriver"
        if platform == "mac64":
            chromedriver_path = download_dir / "chromedriver-mac-x64" / "chromedriver"
        
        if chromedriver_path.exists():
            os.chmod(chromedriver_path, 0o755)
            print(f"✅ ChromeDriver安装完成: {chromedriver_path}")
            return str(chromedriver_path)
        else:
            print(f"❌ ChromeDriver文件未找到: {chromedriver_path}")
            return None
            
    except Exception as e:
        print(f"❌ 下载ChromeDriver失败: {e}")
        return None

def test_chromedriver(chromedriver_path):
    """测试ChromeDriver是否可用"""
    try:
        print(f"🧪 测试ChromeDriver: {chromedriver_path}")
        
        # 检查版本
        result = subprocess.run([chromedriver_path, "--version"], 
                              capture_output=True, text=True)
        if result.returncode == 0:
            print(f"✅ ChromeDriver版本: {result.stdout.strip()}")
            return True
        else:
            print(f"❌ ChromeDriver测试失败: {result.stderr}")
            return False
            
    except Exception as e:
        print(f"❌ ChromeDriver测试异常: {e}")
        return False

def main():
    """主函数"""
    print("=" * 50)
    print("ChromeDriver下载脚本")
    print("=" * 50)
    
    # 获取Chrome版本
    chrome_version = get_chrome_version()
    if not chrome_version:
        print("❌ 无法获取Chrome版本")
        return False
    
    # 获取对应的ChromeDriver版本
    chromedriver_version = get_chromedriver_version(chrome_version)
    if not chromedriver_version:
        print("❌ 无法确定ChromeDriver版本")
        return False
    
    print(f"📋 需要下载ChromeDriver版本: {chromedriver_version}")
    
    # 确定平台
    platform = "mac64" if sys.platform == "darwin" else "linux64"
    print(f"🖥️  平台: {platform}")
    
    # 下载ChromeDriver
    chromedriver_path = download_chromedriver(chromedriver_version, platform)
    if not chromedriver_path:
        print("❌ ChromeDriver下载失败")
        return False
    
    # 测试ChromeDriver
    if test_chromedriver(chromedriver_path):
        print("\n🎉 ChromeDriver下载和测试成功！")
        print(f"📁 安装路径: {chromedriver_path}")
        print("\n现在可以运行爬虫了:")
        print("1. python run_spider.py --dry-run")
        print("2. ./start.sh -d")
        return True
    else:
        print("❌ ChromeDriver测试失败")
        return False

if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)
