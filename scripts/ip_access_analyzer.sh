#!/bin/bash

# 脚本功能：分析nginx访问日志中的IP访问情况，包括首次访问、最后一次访问时间和总访问次数
# 使用方法：./ip_access_analyzer.sh <日志文件路径> [--recent7]

# 检查是否提供了日志文件参数
export LANG="zh_CN.UTF-8"
if [ $# -lt 1 ]; then
    echo "用法: $0 <日志文件路径> [--recent7]"
    echo "  --recent7: 可选参数，只统计最近7天内的访问记录"
    exit 1
fi

LOG_FILE=$1
RECENT7=false

# 检查第二个参数是否为--recent7
if [ $# -eq 2 ] && [ "$2" == "--recent7" ]; then
    RECENT7=true
fi

# 检查日志文件是否存在
if [ ! -f "$LOG_FILE" ]; then
    echo "错误: 日志文件 '$LOG_FILE' 不存在!"
    exit 1
fi

# 计算7天前的日期，格式为DD/MMM/YYYY
if [ "$RECENT7" = true ]; then
    SEVEN_DAYS_AGO=$(date -v-7d '+%d/%b/%Y')
    echo "统计最近7天内的IP访问记录（从 $SEVEN_DAYS_AGO 至今）："
    echo ""
    # 处理日志文件，筛选最近7天内的记录，并按访问次数倒序排序
    awk -v date="$SEVEN_DAYS_AGO" '{split($4, time_str, ":"); date_str=substr(time_str[1], 2); if (date_str >= date) print $1, substr($4, 2, length($4)-1)}' "$LOG_FILE" | sort -k1,1 -k2,2 | awk 'BEGIN {prev_ip=""; first_time=""; last_time=""; count=0;} {current_ip=$1; current_time=$2; if (current_ip != prev_ip) {if (prev_ip != "") {print prev_ip, first_time, last_time, count;} prev_ip=current_ip; first_time=current_time; last_time=current_time; count=1;} else {last_time=current_time; count++;}} END {if (prev_ip != "") {print prev_ip, first_time, last_time, count;}}' | sort -k4,4nr | awk '{print $1, "首次访问:", $2, "最后访问:", $3, "总访问次数:", $4}'
else
    echo "统计所有IP访问记录："
    echo ""
    # 处理日志文件，统计所有记录，并按访问次数倒序排序
    awk '{print $1, substr($4, 2, length($4)-1)}' "$LOG_FILE" | sort -k1,1 -k2,2 | awk 'BEGIN {prev_ip=""; first_time=""; last_time=""; count=0;} {current_ip=$1; current_time=$2; if (current_ip != prev_ip) {if (prev_ip != "") {print prev_ip, first_time, last_time, count;} prev_ip=current_ip; first_time=current_time; last_time=current_time; count=1;} else {last_time=current_time; count++;}} END {if (prev_ip != "") {print prev_ip, first_time, last_time, count;}}' | sort -k4,4nr | awk '{print $1, "首次访问:", $2, "最后访问:", $3, "总访问次数:", $4}'
fi

# 使用示例:
# 统计所有访问记录: ./ip_access_analyzer.sh /path/to/access.log
# 只统计最近7天内的访问记录: ./ip_access_analyzer.sh /path/to/access.log --recent7