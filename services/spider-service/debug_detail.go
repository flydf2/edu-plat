package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

func main() {
	fmt.Println("🔍 深度分析易教网教师详情页结构...")

	// 测试一个具体的教师详情页
	url := "https://www.eduease.com/teacher_info-id-26341.htm"

	// 获取页面内容
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("创建请求失败: %v\n", err)
		return
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.8,en-US;q=0.5,en;q=0.3")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("读取响应失败: %v\n", err)
		return
	}

	html := string(body)

	fmt.Printf("页面大小: %d 字节\n", len(html))
	fmt.Printf("页面标题: %s\n", extractTitle(html))

	// 分析页面编码
	fmt.Println("\n🔤 页面编码分析:")
	if strings.Contains(html, "charset=utf-8") {
		fmt.Println("   ✅ 检测到UTF-8编码")
	} else if strings.Contains(html, "charset=gbk") {
		fmt.Println("   ✅ 检测到GBK编码")
	} else if strings.Contains(html, "charset=gb2312") {
		fmt.Println("   ✅ 检测到GB2312编码")
	} else {
		fmt.Println("   ⚠️  未检测到明确编码")
	}

	// 查找所有可能的教师信息
	fmt.Println("\n👨‍🏫 查找教师相关信息:")

	// 1. 查找包含"老师"的文本
	fmt.Println("   1. 包含'老师'的文本:")
	lines := strings.Split(html, "\n")
	teacherLines := 0
	for i, line := range lines {
		if strings.Contains(line, "老师") && len(line) < 200 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				teacherLines++
				if teacherLines >= 10 {
					break
				}
			}
		}
	}

	// 2. 查找包含"姓名"的行
	fmt.Println("   2. 包含'姓名'的行:")
	nameLines := 0
	for i, line := range lines {
		if strings.Contains(line, "姓名") && len(line) < 300 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				nameLines++
				if nameLines >= 5 {
					break
				}
			}
		}
	}

	// 3. 查找包含"性别"的行
	fmt.Println("   3. 包含'性别'的行:")
	genderLines := 0
	for i, line := range lines {
		if strings.Contains(line, "性别") && len(line) < 300 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				genderLines++
				if genderLines >= 5 {
					break
				}
			}
		}
	}

	// 4. 查找包含"毕业"的行
	fmt.Println("   4. 包含'毕业'的行:")
	universityLines := 0
	for i, line := range lines {
		if strings.Contains(line, "毕业") && len(line) < 300 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				universityLines++
				if universityLines >= 5 {
					break
				}
			}
		}
	}

	// 5. 查找包含"专业"的行
	fmt.Println("   5. 包含'专业'的行:")
	majorLines := 0
	for i, line := range lines {
		if strings.Contains(line, "专业") && len(line) < 300 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				majorLines++
				if majorLines >= 5 {
					break
				}
			}
		}
	}

	// 6. 查找包含"科目"的行
	fmt.Println("   6. 包含'科目'的行:")
	subjectLines := 0
	for i, line := range lines {
		if strings.Contains(line, "科目") && len(line) < 300 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				subjectLines++
				if subjectLines >= 5 {
					break
				}
			}
		}
	}

	// 7. 查找包含"薪资"的行
	fmt.Println("   7. 包含'薪资'的行:")
	salaryLines := 0
	for i, line := range lines {
		if strings.Contains(line, "薪资") && len(line) < 300 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				salaryLines++
				if salaryLines >= 5 {
					break
				}
			}
		}
	}

	// 8. 查找包含"地点"的行
	fmt.Println("   8. 包含'地点'的行:")
	locationLines := 0
	for i, line := range lines {
		if strings.Contains(line, "地点") && len(line) < 300 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				locationLines++
				if locationLines >= 5 {
					break
				}
			}
		}
	}

	// 9. 查找包含"元/小时"的行
	fmt.Println("   9. 包含'元/小时'的行:")
	hourlyLines := 0
	for i, line := range lines {
		if strings.Contains(line, "元/小时") && len(line) < 300 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				hourlyLines++
				if hourlyLines >= 5 {
					break
				}
			}
		}
	}

	// 10. 分析页面结构
	fmt.Println("\n🏗️  页面结构分析:")

	// 查找常见的HTML标签
	tags := []string{"div", "span", "p", "td", "th", "h1", "h2", "h3", "h4", "h5", "h6"}
	for _, tag := range tags {
		count := strings.Count(html, "<"+tag)
		if count > 0 {
			fmt.Printf("   %s标签: %d个\n", tag, count)
		}
	}

	// 查找表格结构
	if strings.Contains(html, "<table") {
		fmt.Println("   ✅ 检测到表格结构")
		tableCount := strings.Count(html, "<table")
		fmt.Printf("   表格数量: %d个\n", tableCount)
	}

	// 查找表单结构
	if strings.Contains(html, "<form") {
		fmt.Println("   ✅ 检测到表单结构")
		formCount := strings.Count(html, "<form")
		fmt.Printf("   表单数量: %d个\n", formCount)
	}

	// 查找JavaScript
	if strings.Contains(html, "<script") {
		fmt.Println("   ✅ 检测到JavaScript代码")
		scriptCount := strings.Count(html, "<script")
		fmt.Printf("   脚本数量: %d个\n", scriptCount)
	}

	// 查找CSS
	if strings.Contains(html, "<style") || strings.Contains(html, "style=") {
		fmt.Println("   ✅ 检测到CSS样式")
	}

	// 11. 查找所有包含class的行
	fmt.Println("\n🎨 查找包含class的行:")
	classLines := 0
	for i, line := range lines {
		if strings.Contains(line, "class=") && len(line) < 400 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				classLines++
				if classLines >= 10 {
					break
				}
			}
		}
	}

	// 12. 查找所有包含id的行
	fmt.Println("\n🆔 查找包含id的行:")
	idLines := 0
	for i, line := range lines {
		if strings.Contains(line, "id=") && len(line) < 400 {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("      第%d行: %s\n", i+1, cleanLine)
				idLines++
				if idLines >= 10 {
					break
				}
			}
		}
	}

	fmt.Println("\n🔍 分析完成！")
}

func extractTitle(html string) string {
	re := regexp.MustCompile(`<title[^>]*>([^<]+)</title>`)
	if matches := re.FindStringSubmatch(html); len(matches) > 1 {
		return matches[1]
	}
	return "未找到标题"
}
