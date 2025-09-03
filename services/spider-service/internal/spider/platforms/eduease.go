package platforms

import (
	"fmt"
	"regexp"
	"strings"

	"spider-service/internal/database"

	"github.com/PuerkitoBio/goquery"
)

// EduEasePlatform 易教网平台实现
type EduEasePlatform struct{}

// NewEduEasePlatform 创建易教网平台实例
func NewEduEasePlatform() *EduEasePlatform {
	return &EduEasePlatform{}
}

// GetName 获取平台名称
func (e *EduEasePlatform) GetName() string {
	return "eduease"
}

// GetListURLs 获取列表页URLs
func (e *EduEasePlatform) GetListURLs(baseURL string, maxPages int) []string {
	var urls []string

	// 从基础URL中提取页码参数
	baseURL = strings.TrimSuffix(baseURL, "&nowpage=1")

	for i := 1; i <= maxPages; i++ {
		url := fmt.Sprintf("%s&nowpage=%d", baseURL, i)
		urls = append(urls, url)
	}

	return urls
}

// ParseListPage 解析列表页，提取详情页URLs
func (e *EduEasePlatform) ParseListPage(html string) ([]string, error) {
	var detailURLs []string

	// 使用goquery解析HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// 查找详情页链接
	// 根据易教网的HTML结构，详情页链接通常在教师列表中
	doc.Find("a[href*='teacher_info-id-']").Each(func(i int, s *goquery.Selection) {
		if href, exists := s.Attr("href"); exists {
			// 转换为完整URL
			if strings.HasPrefix(href, "/") {
				href = "https://www.eduease.com" + href
			}
			detailURLs = append(detailURLs, href)
		}
	})

	return detailURLs, nil
}

// ParseDetailPage 解析详情页，提取教师信息
func (e *EduEasePlatform) ParseDetailPage(html string, url string) (*database.Teacher, error) {
	// 使用goquery解析HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	teacher := &database.Teacher{
		URL: url,
	}

	// 从URL中提取平台ID
	if re := regexp.MustCompile(`teacher_info-id-(\d+)\.htm`); re.MatchString(url) {
		matches := re.FindStringSubmatch(url)
		if len(matches) > 1 {
			teacher.PlatformID = matches[1]
		}
	}

	// 解析教师姓名
	teacher.Name = strings.TrimSpace(doc.Find("h1, .teacher-name, .name").First().Text())

	// 解析性别
	genderText := doc.Find(".gender, .sex").First().Text()
	if strings.Contains(genderText, "男") {
		teacher.Gender = "男"
	} else if strings.Contains(genderText, "女") {
		teacher.Gender = "女"
	}

	// 解析毕业院校
	teacher.University = strings.TrimSpace(doc.Find(".university, .school, .college").First().Text())

	// 解析专业
	teacher.Major = strings.TrimSpace(doc.Find(".major, .specialty").First().Text())

	// 解析教师类型
	teacher.TeacherType = strings.TrimSpace(doc.Find(".teacher-type, .type").First().Text())

	// 解析教授科目
	subjects := []string{}
	doc.Find(".subjects, .courses, .subjects-list li").Each(func(i int, s *goquery.Selection) {
		subject := strings.TrimSpace(s.Text())
		if subject != "" {
			subjects = append(subjects, subject)
		}
	})
	teacher.Subjects = strings.Join(subjects, ", ")

	// 解析教学经验
	teacher.Experience = strings.TrimSpace(doc.Find(".experience, .teaching-experience").First().Text())

	// 解析薪资要求
	teacher.Salary = strings.TrimSpace(doc.Find(".salary, .wage, .price").First().Text())

	// 解析授课地点
	teacher.Location = strings.TrimSpace(doc.Find(".location, .teaching-location, .area").First().Text())

	// 解析详细描述
	teacher.Description = strings.TrimSpace(doc.Find(".description, .intro, .profile").First().Text())

	// 解析联系方式
	teacher.Contact = strings.TrimSpace(doc.Find(".contact, .phone, .email").First().Text())

	return teacher, nil
}
