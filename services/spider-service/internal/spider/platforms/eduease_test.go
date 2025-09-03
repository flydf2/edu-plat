package platforms

import (
	"testing"
)

func TestEduEasePlatform_GetName(t *testing.T) {
	platform := NewEduEasePlatform()
	expected := "eduease"
	if got := platform.GetName(); got != expected {
		t.Errorf("GetName() = %v, want %v", got, expected)
	}
}

func TestEduEasePlatform_GetListURLs(t *testing.T) {
	platform := NewEduEasePlatform()
	baseURL := "https://www.eduease.com/jiajiao.php?&nowpage=1"
	maxPages := 3

	urls := platform.GetListURLs(baseURL, maxPages)

	if len(urls) != maxPages {
		t.Errorf("Expected %d URLs, got %d", maxPages, len(urls))
	}

	expectedURLs := []string{
		"https://www.eduease.com/jiajiao.php?&nowpage=1",
		"https://www.eduease.com/jiajiao.php?&nowpage=2",
		"https://www.eduease.com/jiajiao.php?&nowpage=3",
	}

	for i, url := range urls {
		if url != expectedURLs[i] {
			t.Errorf("URL[%d] = %v, want %v", i, url, expectedURLs[i])
		}
	}
}

func TestEduEasePlatform_ParseListPage(t *testing.T) {
	platform := NewEduEasePlatform()
	
	// 模拟HTML内容
	html := `
	<html>
		<body>
			<a href="/teacher_info-id-12345.htm">教师1</a>
			<a href="/teacher_info-id-67890.htm">教师2</a>
			<a href="https://www.eduease.com/teacher_info-id-11111.htm">教师3</a>
		</body>
	</html>
	`

	urls, err := platform.ParseListPage(html)
	if err != nil {
		t.Errorf("ParseListPage() error = %v", err)
		return
	}

	expectedCount := 3
	if len(urls) != expectedCount {
		t.Errorf("Expected %d URLs, got %d", expectedCount, len(urls))
	}

	// 检查URL格式
	for _, url := range urls {
		if !contains(url, "teacher_info-id-") {
			t.Errorf("URL %s does not contain expected pattern", url)
		}
	}
}

func TestEduEasePlatform_ParseDetailPage(t *testing.T) {
	platform := NewEduEasePlatform()
	
	// 模拟HTML内容
	html := `
	<html>
		<body>
			<h1>张老师</h1>
			<div class="gender">男</div>
			<div class="university">北京大学</div>
			<div class="major">数学专业</div>
			<div class="subjects">
				<li>小学数学</li>
				<li>初中数学</li>
			</div>
			<div class="salary">200-300元/小时</div>
			<div class="location">北京</div>
		</body>
	</html>
	`

	url := "https://www.eduease.com/teacher_info-id-12345.htm"
	teacher, err := platform.ParseDetailPage(html, url)
	if err != nil {
		t.Errorf("ParseDetailPage() error = %v", err)
		return
	}

	// 检查解析结果
	if teacher.Name != "张老师" {
		t.Errorf("Expected name '张老师', got '%s'", teacher.Name)
	}

	if teacher.Gender != "男" {
		t.Errorf("Expected gender '男', got '%s'", teacher.Gender)
	}

	if teacher.University != "北京大学" {
		t.Errorf("Expected university '北京大学', got '%s'", teacher.University)
	}

	if teacher.PlatformID != "12345" {
		t.Errorf("Expected platform ID '12345', got '%s'", teacher.PlatformID)
	}
}

// 辅助函数
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || func() bool {
		for i := 0; i <= len(s)-len(substr); i++ {
			if s[i:i+len(substr)] == substr {
				return true
			}
		}
		return false
	}()))
}
