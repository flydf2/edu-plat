package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("🔍 分析易教网页面内容...")

	url := "https://www.eduease.com/teacher_info-id-26341.htm"

	// 获取页面内容
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("创建请求失败: %v\n", err)
		return
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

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

	// 查找标题
	fmt.Println("\n📋 页面标题:")
	if strings.Contains(html, "<title>") {
		start := strings.Index(html, "<title>")
		end := strings.Index(html, "</title>")
		if start != -1 && end != -1 {
			title := html[start+7 : end]
			fmt.Printf("标题: %s\n", title)
		}
	}

	// 查找包含"老师"的文本
	fmt.Println("\n👨‍🏫 包含'老师'的文本:")
	lines := strings.Split(html, "\n")
	for i, line := range lines {
		if strings.Contains(line, "老师") {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("第%d行: %s\n", i+1, cleanLine)
			}
		}
	}

	// 查找包含"张"的文本
	fmt.Println("\n🔍 包含'张'的文本:")
	for i, line := range lines {
		if strings.Contains(line, "张") && !strings.Contains(line, "张老师") {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("第%d行: %s\n", i+1, cleanLine)
			}
		}
	}

	// 查找包含"北京"的文本
	fmt.Println("\n🏙️ 包含'北京'的文本:")
	for i, line := range lines {
		if strings.Contains(line, "北京") {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("第%d行: %s\n", i+1, cleanLine)
			}
		}
	}

	// 查找包含"师范大学"的文本
	fmt.Println("\n🎓 包含'师范大学'的文本:")
	for i, line := range lines {
		if strings.Contains(line, "师范大学") {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("第%d行: %s\n", i+1, cleanLine)
			}
		}
	}

	// 查找包含"数学"的文本
	fmt.Println("\n📐 包含'数学'的文本:")
	for i, line := range lines {
		if strings.Contains(line, "数学") {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("第%d行: %s\n", i+1, cleanLine)
			}
		}
	}

	// 查找包含"元/小时"的文本
	fmt.Println("\n💰 包含'元/小时'的文本:")
	for i, line := range lines {
		if strings.Contains(line, "元/小时") {
			cleanLine := strings.TrimSpace(line)
			if len(cleanLine) > 0 {
				fmt.Printf("第%d行: %s\n", i+1, cleanLine)
			}
		}
	}
}
