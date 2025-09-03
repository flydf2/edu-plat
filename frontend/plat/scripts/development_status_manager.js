#!/usr/bin/env node

// 开发状态管理工具
// 用于管理多个AI编辑器协作开发时的页面状态
// 功能：查看未锁定页面、选择页面进行开发、更新开发状态和完成率等

import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

// 获取当前文件路径和目录
const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

// 开发状态JSON文件路径
const STATUS_FILE_PATH = path.resolve(__dirname, '../docs/todo/development_status.json');
// 开发状态报告文件路径
const REPORT_FILE_PATH = path.resolve(__dirname, '../docs/todo/development_status_report.md');

// 开发AI标识（可以自定义）
const DEVELOPING_AI = 'AI-Developer-Trae';

/**
 * 读取开发状态文件
 * @returns {Object} 开发状态数据
 */
function readStatusFile() {
  try {
    const data = fs.readFileSync(STATUS_FILE_PATH, 'utf8');
    return JSON.parse(data);
  } catch (error) {
    console.error('读取开发状态文件失败:', error.message);
    process.exit(1);
  }
}

/**
 * 写入开发状态文件
 * @param {Object} data 开发状态数据
 */
function writeStatusFile(data) {
  try {
    fs.writeFileSync(STATUS_FILE_PATH, JSON.stringify(data, null, 2), 'utf8');
    console.log('开发状态文件已更新');
  } catch (error) {
    console.error('写入开发状态文件失败:', error.message);
    process.exit(1);
  }
}

/**
 * 更新开发状态报告
 * @param {Object} data 开发状态数据
 */
function updateReportFile(data) {
  try {
    const pages = data.pages;
    const totalPages = pages.length;
    const completedPages = pages.filter(page => page.is_completed).length;
    const developingPages = pages.filter(page => page.is_developing && !page.is_completed).length;
    const notStartedPages = pages.filter(page => !page.is_developing && !page.is_completed).length;
    const completionRate = totalPages > 0 ? Math.round((completedPages / totalPages) * 100) : 0;
    
    // 按模块分类
    const commonPages = pages.filter(page => page.page_path.includes('/common/'));
    const studentPages = pages.filter(page => page.page_path.includes('/student/'));
    const teacherPages = pages.filter(page => page.page_path.includes('/teacher/'));
    
    let report = `# 开发状态记录报告\n\n`;
    report += `## 概述\n`;
    report += `本文档提供了项目中待开发页面的开发状态记录，包括页面地址、开发AI、锁定状态、开发状态、完成状态、完成时间和完成率等信息，以便多AI编辑器协作开发时能按状态获取任务。\n\n`;
    
    report += `## 开发状态总览\n`;
    report += `- 总页面数: ${totalPages}\n`;
    report += `- 已完成页面数: ${completedPages}\n`;
    report += `- 正在开发页面数: ${developingPages}\n`;
    report += `- 未开始开发页面数: ${notStartedPages}\n`;
    report += `- 总体完成率: ${completionRate}%\n\n`;
    
    report += `## 页面开发状态详情\n\n`;
    
    // Common模块
    report += `### Common模块\n`;
    report += `| 页面路径 | 开发AI | 锁定状态 | 开发状态 | 完成状态 | 完成时间 | 完成率 |\n`;
    report += `|---------|--------|---------|---------|---------|---------|--------|\n`;
    commonPages.forEach(page => {
      const lockedStatus = page.is_locked ? '已锁定' : '未锁定';
      const devStatus = page.is_completed ? '已完成' : (page.is_developing ? '进行中' : '未开始');
      const completeStatus = page.is_completed ? '已完成' : '未完成';
      report += `| ${page.page_path} | ${page.developing_ai || ''} | ${lockedStatus} | ${devStatus} | ${completeStatus} | ${page.completion_time || ''} | ${page.completion_rate}% |\n`;
    });
    report += `\n`;
    
    // Student模块
    report += `### Student模块\n`;
    report += `| 页面路径 | 开发AI | 锁定状态 | 开发状态 | 完成状态 | 完成时间 | 完成率 |\n`;
    report += `|---------|--------|---------|---------|---------|---------|--------|\n`;
    studentPages.forEach(page => {
      const lockedStatus = page.is_locked ? '已锁定' : '未锁定';
      const devStatus = page.is_completed ? '已完成' : (page.is_developing ? '进行中' : '未开始');
      const completeStatus = page.is_completed ? '已完成' : '未完成';
      report += `| ${page.page_path} | ${page.developing_ai || ''} | ${lockedStatus} | ${devStatus} | ${completeStatus} | ${page.completion_time || ''} | ${page.completion_rate}% |\n`;
    });
    report += `\n`;
    
    // Teacher模块
    report += `### Teacher模块\n`;
    report += `| 页面路径 | 开发AI | 锁定状态 | 开发状态 | 完成状态 | 完成时间 | 完成率 |\n`;
    report += `|---------|--------|---------|---------|---------|---------|--------|\n`;
    teacherPages.forEach(page => {
      const lockedStatus = page.is_locked ? '已锁定' : '未锁定';
      const devStatus = page.is_completed ? '已完成' : (page.is_developing ? '进行中' : '未开始');
      const completeStatus = page.is_completed ? '已完成' : '未完成';
      report += `| ${page.page_path} | ${page.developing_ai || ''} | ${lockedStatus} | ${devStatus} | ${completeStatus} | ${page.completion_time || ''} | ${page.completion_rate}% |\n`;
    });
    report += `\n`;
    
    report += `## 使用说明\n`;
    report += `1. 开发AI列: 填写负责开发该页面的AI名称\n`;
    report += `2. 锁定状态: 若页面已被某AI锁定开发，设置为"已锁定"\n`;
    report += `3. 开发状态: 可选项为"未开始"、"进行中"、"已完成"\n`;
    report += `4. 完成状态: 可选项为"未完成"、"已完成"\n`;
    report += `5. 完成时间: 页面开发完成的时间戳\n`;
    report += `6. 完成率: 页面开发进度百分比\n\n`;
    
    const now = new Date();
    const dateStr = `${now.getFullYear()}年${now.getMonth() + 1}月${now.getDate()}日 ${now.getHours()}:${now.getMinutes()}`;
    report += `## 更新记录\n`;
    report += `- 创建时间: ${dateStr}\n`;
    
    fs.writeFileSync(REPORT_FILE_PATH, report, 'utf8');
    console.log('开发状态报告已更新');
  } catch (error) {
    console.error('更新开发状态报告失败:', error.message);
  }
}

/**
 * 显示未锁定的页面列表
 * @param {Object} data 开发状态数据
 * @returns {Array} 未锁定的页面列表
 */
function showUnlockedPages(data) {
  const unlockedPages = data.pages.filter(page => !page.is_locked && !page.is_completed);
  
  if (unlockedPages.length === 0) {
    console.log('没有未锁定且未完成的页面');
    return [];
  }
  
  console.log('未锁定且未完成的页面:');
  unlockedPages.forEach((page, index) => {
    console.log(`${index + 1}. ${page.page_path}`);
  });
  
  return unlockedPages;
}

/**
 * 选择一个页面进行开发
 * @param {Object} data 开发状态数据
 * @param {Array} unlockedPages 未锁定的页面列表
 * @param {number} choice 用户选择的页面索引
 */
function selectPageForDevelopment(data, unlockedPages, choice) {
  if (choice < 1 || choice > unlockedPages.length) {
    console.error('无效的选择');
    process.exit(1);
  }
  
  const selectedPage = unlockedPages[choice - 1];
  const pageIndex = data.pages.findIndex(page => page.page_path === selectedPage.page_path);
  
  if (pageIndex === -1) {
    console.error('找不到该页面');
    process.exit(1);
  }
  
  // 锁定页面并标记为开发中
  data.pages[pageIndex].is_locked = true;
  data.pages[pageIndex].is_developing = true;
  data.pages[pageIndex].developing_ai = DEVELOPING_AI;
  data.pages[pageIndex].completion_rate = 10; // 初始完成率设为10%
  
  writeStatusFile(data);
  updateReportFile(data);
  
  console.log(`\n已选择页面: ${selectedPage.page_path}`);
  console.log('已锁定该页面并标记为开发中');
  console.log('请开始开发该页面，开发完成后运行此脚本更新状态');
}

/**
 * 显示当前AI正在开发的页面
 * @param {Object} data 开发状态数据
 * @returns {Array} 当前AI正在开发的页面列表
 */
function showMyDevelopingPages(data) {
  const myPages = data.pages.filter(page => page.developing_ai === DEVELOPING_AI && !page.is_completed);
  
  if (myPages.length === 0) {
    console.log('当前没有正在开发的页面');
    return [];
  }
  
  console.log('当前正在开发的页面:');
  myPages.forEach((page, index) => {
    console.log(`${index + 1}. ${page.page_path} (完成率: ${page.completion_rate}%)`);
  });
  
  return myPages;
}

/**
 * 更新页面的完成率
 * @param {Object} data 开发状态数据
 * @param {Array} myPages 当前AI正在开发的页面列表
 * @param {number} choice 用户选择的页面索引
 * @param {number} rate 完成率
 */
function updateCompletionRate(data, myPages, choice, rate) {
  if (choice < 1 || choice > myPages.length) {
    console.error('无效的选择');
    process.exit(1);
  }
  
  if (rate < 0 || rate > 100) {
    console.error('完成率必须在0-100之间');
    process.exit(1);
  }
  
  const selectedPage = myPages[choice - 1];
  const pageIndex = data.pages.findIndex(page => page.page_path === selectedPage.page_path);
  
  if (pageIndex === -1) {
    console.error('找不到该页面');
    process.exit(1);
  }
  
  data.pages[pageIndex].completion_rate = rate;
  
  // 如果完成率为100%，标记为已完成
  if (rate === 100) {
    data.pages[pageIndex].is_completed = true;
    data.pages[pageIndex].completion_time = new Date().toISOString();
    console.log('页面已标记为完成，可开始开发下一个页面');
  }
  
  writeStatusFile(data);
  updateReportFile(data);
  
  console.log(`\n已更新页面完成率: ${selectedPage.page_path} -> ${rate}%`);
}

/**
 * 释放页面（取消锁定）
 * @param {Object} data 开发状态数据
 * @param {Array} myPages 当前AI正在开发的页面列表
 * @param {number} choice 用户选择的页面索引
 */
function releasePage(data, myPages, choice) {
  if (choice < 1 || choice > myPages.length) {
    console.error('无效的选择');
    process.exit(1);
  }
  
  const selectedPage = myPages[choice - 1];
  const pageIndex = data.pages.findIndex(page => page.page_path === selectedPage.page_path);
  
  if (pageIndex === -1) {
    console.error('找不到该页面');
    process.exit(1);
  }
  
  data.pages[pageIndex].is_locked = false;
  data.pages[pageIndex].is_developing = false;
  data.pages[pageIndex].developing_ai = '';
  
  writeStatusFile(data);
  updateReportFile(data);
  
  console.log(`\n已释放页面: ${selectedPage.page_path}`);
  console.log('页面已取消锁定，可被其他AI编辑器选择');
}

/**
 * 主函数
 */
function main() {
  const data = readStatusFile();
  
  // 显示命令行菜单
  console.log('\n===== 开发状态管理工具 =====');
  console.log('1. 查看未锁定的页面');
  console.log('2. 选择一个页面进行开发');
  console.log('3. 查看当前正在开发的页面');
  console.log('4. 更新页面完成率');
  console.log('5. 释放页面（取消锁定）');
  console.log('6. 退出');
  
  // 从命令行参数获取用户选择
  const args = process.argv.slice(2);
  
  if (args.length === 0) {
    console.log('\n请使用以下格式运行命令:');
    console.log('node development_status_manager.js [选项] [参数]');
    console.log('例如: node development_status_manager.js 1');
    process.exit(0);
  }
  
  const choice = parseInt(args[0]);
  
  switch (choice) {
    case 1:
      showUnlockedPages(data);
      break;
    case 2:
      {
        const unlockedPages = showUnlockedPages(data);
        if (unlockedPages.length > 0) {
          const pageChoice = parseInt(args[1]);
          if (isNaN(pageChoice)) {
            console.log('\n请指定要选择的页面编号:');
            console.log('例如: node development_status_manager.js 2 1');
          } else {
            selectPageForDevelopment(data, unlockedPages, pageChoice);
          }
        }
      }
      break;
    case 3:
      showMyDevelopingPages(data);
      break;
    case 4:
      {
        const myPages = showMyDevelopingPages(data);
        if (myPages.length > 0) {
          const pageChoice = parseInt(args[1]);
          const rate = parseInt(args[2]);
          if (isNaN(pageChoice) || isNaN(rate)) {
            console.log('\n请指定要更新的页面编号和完成率:');
            console.log('例如: node development_status_manager.js 4 1 50');
          } else {
            updateCompletionRate(data, myPages, pageChoice, rate);
          }
        }
      }
      break;
    case 5:
      {
        const myPages = showMyDevelopingPages(data);
        if (myPages.length > 0) {
          const pageChoice = parseInt(args[1]);
          if (isNaN(pageChoice)) {
            console.log('\n请指定要释放的页面编号:');
            console.log('例如: node development_status_manager.js 5 1');
          } else {
            releasePage(data, myPages, pageChoice);
          }
        }
      }
      break;
    case 6:
      console.log('已退出');
      break;
    default:
      console.log('无效的选项');
  }
}

// 运行主函数
main();