# 最近7天IP访问统计报告

## 统计时间范围
从2025年8月18日至今（2025年8月25日）

## 统计内容
以下是从test_notice_api.html日志文件中提取的最近7天内的IP访问统计情况：

| IP地址 | 首次访问时间 | 最后访问时间 | 总访问次数 |
|--------|------------|------------|----------|
| 113.215.189.84 | 25/Aug/2025:09:12:47 | 25/Aug/2025:09:12:47 | 3 |
| 147.185.132.194 | 25/Aug/2025:09:22:44 | 25/Aug/2025:09:22:44 | 1 |
| 170.64.130.197 | 25/Aug/2025:08:40:50 | 25/Aug/2025:08:41:11 | 6 |
| 183.7.16.148 | 25/Aug/2025:09:48:41 | 25/Aug/2025:09:48:41 | 1 |
| 185.244.104.2 | 25/Aug/2025:09:59:48 | 25/Aug/2025:09:59:48 | 1 |
| 198.235.24.141 | 25/Aug/2025:10:16:57 | 25/Aug/2025:10:16:57 | 1 |
| 20.83.27.50 | 25/Aug/2025:10:44:15 | 25/Aug/2025:10:44:16 | 2 |
| 209.97.160.153 | 25/Aug/2025:07:26:21 | 25/Aug/2025:07:26:23 | 4 |
| 34.79.159.68 | 25/Aug/2025:10:52:03 | 25/Aug/2025:10:52:03 | 1 |
| 44.220.185.90 | 25/Aug/2025:08:05:59 | 25/Aug/2025:08:06:00 | 2 |
| 59.82.21.195 | 25/Aug/2025:09:25:26 | 25/Aug/2025:09:25:26 | 3 |
| 71.6.232.20 | 25/Aug/2025:08:17:21 | 25/Aug/2025:08:17:21 | 1 |
| 79.124.58.198 | 25/Aug/2025:10:27:42 | 25/Aug/2025:10:27:42 | 1 |

## 统计命令
使用的shell命令如下：
```bash
# 计算7天前的日期，格式为DD/MMM/YYYY
sEVEN_DAYS_AGO=$(date -v-7d '+%d/%b/%Y')

# 处理日志文件，筛选最近7天内的记录
echo "统计最近7天内的IP访问记录（从 $sEVEN_DAYS_AGO 至今）："
echo ""
awk -v date="$sEVEN_DAYS_AGO" '{split($4, time_str, ":"); date_str=substr(time_str[1], 2); if (date_str >= date) print $1, substr($4, 2, length($4)-1)}' /System/Volumes/Data/webcode/service-edt-plat/test_notice_api.html | sort -k1,1 -k2,2 | awk 'BEGIN {prev_ip=""; first_time=""; last_time=""; count=0;} {current_ip=$1; current_time=$2; if (current_ip != prev_ip) {if (prev_ip != "") {print prev_ip, "首次访问:", first_time, "最后访问:", last_time, "总访问次数:", count;} prev_ip=current_ip; first_time=current_time; last_time=current_time; count=1;} else {last_time=current_time; count++;}} END {if (prev_ip != "") {print prev_ip, "首次访问:", first_time, "最后访问:", last_time, "总访问次数:", count;}}'
```

## 说明
1. 统计基于test_notice_api.html文件中的访问日志
2. 统计包含了每个IP的首次访问时间、最后访问时间和总访问次数
3. 时间格式为：日/月/年:小时:分钟:秒
4. 由于日志文件中的所有记录都在最近7天内（2025年8月25日），所以所有记录都被包含在统计结果中