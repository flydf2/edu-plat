#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
学银在线爬虫启动脚本
支持命令行参数和配置文件
"""

import argparse
import sys
import os
from pathlib import Path
from dotenv import load_dotenv
from loguru import logger

# 添加当前目录到Python路径
sys.path.insert(0, str(Path(__file__).parent))

from smart_spider import SmartXueyinSpider
from config import SpiderConfig


def load_environment():
    """加载环境变量"""
    # 尝试加载.env文件
    env_file = Path(__file__).parent / ".env"
    if env_file.exists():
        load_dotenv(env_file)
        logger.info(f"已加载环境配置文件: {env_file}")
    else:
        logger.info("未找到.env文件，使用默认配置")


def parse_arguments():
    """解析命令行参数"""
    parser = argparse.ArgumentParser(
        description="学银在线课程爬虫",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
使用示例:
  python run_spider.py                    # 使用默认配置运行
  python run_spider.py --max-pages 50     # 限制最大页数
  python run_spider.py --output json      # 只输出JSON格式
  python run_spider.py --headless false   # 显示浏览器窗口
  python run_spider.py --help             # 显示帮助信息
        """
    )
    
    # 基础设置
    parser.add_argument(
        '--headless', 
        type=str, 
        choices=['true', 'false'],
        help='是否使用无头模式 (默认: true)'
    )
    
    parser.add_argument(
        '--max-pages', 
        type=int, 
        help='最大爬取页数 (默认: 100)'
    )
    
    parser.add_argument(
        '--output', 
        type=str, 
        choices=['json', 'csv', 'excel', 'all'],
        help='输出格式 (默认: all)'
    )
    
    parser.add_argument(
        '--wait-timeout', 
        type=int, 
        help='页面等待超时时间(秒) (默认: 15)'
    )
    
    parser.add_argument(
        '--output-dir', 
        type=str, 
        help='输出目录 (默认: ./data)'
    )
    
    # 延迟设置
    parser.add_argument(
        '--min-delay', 
        type=float, 
        help='最小延迟时间(秒) (默认: 1.0)'
    )
    
    parser.add_argument(
        '--max-delay', 
        type=float, 
        help='最大延迟时间(秒) (默认: 3.0)'
    )
    
    # 日志设置
    parser.add_argument(
        '--log-level', 
        type=str, 
        choices=['DEBUG', 'INFO', 'WARNING', 'ERROR'],
        help='日志级别 (默认: INFO)'
    )
    
    parser.add_argument(
        '--log-file', 
        type=str, 
        help='日志文件名 (默认: xueyin_spider.log)'
    )
    
    # 其他选项
    parser.add_argument(
        '--config', 
        type=str, 
        help='配置文件路径'
    )
    
    parser.add_argument(
        '--dry-run', 
        action='store_true',
        help='试运行模式，不实际爬取数据'
    )
    
    parser.add_argument(
        '--version', 
        action='version', 
        version='学银在线爬虫 v1.0.0'
    )
    
    return parser.parse_args()


def update_config_from_args(args, config):
    """根据命令行参数更新配置"""
    if args.headless is not None:
        config.HEADLESS = args.headless.lower() == 'true'
    
    if args.max_pages is not None:
        config.MAX_PAGES = args.max_pages
    
    if args.output is not None:
        config.OUTPUT_FORMAT = args.output
    
    if args.wait_timeout is not None:
        config.WAIT_TIMEOUT = args.wait_timeout
    
    if args.output_dir is not None:
        config.OUTPUT_DIR = args.output_dir
    
    if args.min_delay is not None:
        config.MIN_DELAY = args.min_delay
    
    if args.max_delay is not None:
        config.MAX_DELAY = args.max_delay
    
    if args.log_level is not None:
        config.LOG_LEVEL = args.log_level
    
    if args.log_file is not None:
        config.LOG_FILE = args.log_file


def setup_logging(config):
    """设置日志配置"""
    # 移除默认的日志处理器
    logger.remove()
    
    # 添加控制台日志处理器
    logger.add(
        sys.stdout,
        level=config.LOG_LEVEL,
        format="<green>{time:YYYY-MM-DD HH:mm:ss}</green> | <level>{level: <8}</level> | <cyan>{name}</cyan>:<cyan>{function}</cyan>:<cyan>{line}</cyan> - <level>{message}</level>"
    )
    
    # 添加文件日志处理器
    log_file = Path(config.OUTPUT_DIR) / config.LOG_FILE
    log_file.parent.mkdir(parents=True, exist_ok=True)
    
    logger.add(
        log_file,
        level=config.LOG_LEVEL,
        rotation=config.LOG_ROTATION,
        retention=config.LOG_RETENTION,
        format="{time:YYYY-MM-DD HH:mm:ss} | {level: <8} | {name}:{function}:{line} - {message}"
    )
    
    logger.info(f"日志配置完成，日志文件: {log_file}")


def validate_config(config):
    """验证配置有效性"""
    if not config.validate_config():
        logger.error("配置验证失败，请检查配置项")
        return False
    
    # 检查输出目录
    output_dir = Path(config.OUTPUT_DIR)
    if not output_dir.exists():
        try:
            output_dir.mkdir(parents=True, exist_ok=True)
            logger.info(f"创建输出目录: {output_dir}")
        except Exception as e:
            logger.error(f"创建输出目录失败: {e}")
            return False
    
    logger.info("配置验证通过")
    return True


def main():
    """主函数"""
    try:
        # 加载环境变量
        load_environment()
        
        # 解析命令行参数
        args = parse_arguments()
        
        # 获取配置
        config = SpiderConfig()
        
        # 根据命令行参数更新配置
        update_config_from_args(args, config)
        
        # 设置日志
        setup_logging(config)
        
        # 验证配置
        if not validate_config(config):
            sys.exit(1)
        
        # 显示配置信息
        logger.info("=" * 50)
        logger.info("学银在线课程爬虫启动")
        logger.info("=" * 50)
        logger.info(f"目标网站: {config.COURSE_LIST_URL}")
        logger.info(f"无头模式: {config.HEADLESS}")
        logger.info(f"最大页数: {config.MAX_PAGES}")
        logger.info(f"输出格式: {config.OUTPUT_FORMAT}")
        logger.info(f"输出目录: {config.OUTPUT_DIR}")
        logger.info(f"等待超时: {config.WAIT_TIMEOUT}秒")
        logger.info(f"延迟范围: {config.MIN_DELAY}-{config.MAX_DELAY}秒")
        logger.info("=" * 50)
        
        # 试运行模式
        if args.dry_run:
            logger.info("试运行模式，不实际爬取数据")
            logger.info("配置验证完成，爬虫可以正常运行")
            return
        
        # 创建爬虫实例
        spider = SmartXueyinSpider(
            headless=config.HEADLESS,
            wait_timeout=config.WAIT_TIMEOUT,
            min_delay=config.MIN_DELAY,
            max_delay=config.MAX_DELAY,
            page_delay=config.PAGE_DELAY,
            max_retries=config.MAX_RETRIES,
            max_pages=config.MAX_PAGES,
            output_dir=config.OUTPUT_DIR,
            output_format=config.OUTPUT_FORMAT,
            use_database=True  # 启用数据库功能
        )
        
        # 运行爬虫
        success = spider.run()
        
        if success:
            logger.info("爬虫运行完成")
        else:
            logger.error("爬虫运行失败")
            sys.exit(1)
        
    except KeyboardInterrupt:
        logger.info("用户中断爬虫运行")
    except Exception as e:
        logger.error(f"爬虫运行失败: {e}")
        sys.exit(1)


if __name__ == "__main__":
    main()
