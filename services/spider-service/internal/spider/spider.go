package spider

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"spider-service/internal/config"
	"spider-service/internal/database"

	"gorm.io/gorm"
)

// Platform 平台接口，定义爬取规则
type Platform interface {
	// GetListURLs 获取列表页URLs
	GetListURLs(baseURL string, maxPages int) []string
	// ParseListPage 解析列表页，提取详情页URLs
	ParseListPage(html string) ([]string, error)
	// ParseDetailPage 解析详情页，提取教师信息
	ParseDetailPage(html string, url string) (*database.Teacher, error)
	// GetName 获取平台名称
	GetName() string
}

// Spider 爬虫主结构
type Spider struct {
	db         *gorm.DB
	config     *config.Config
	httpClient *HTTPClient
}

// NewSpider 创建新的爬虫实例
func NewSpider(db *gorm.DB, cfg *config.Config) *Spider {
	return &Spider{
		db:         db,
		config:     cfg,
		httpClient: NewHTTPClient(),
	}
}

// Start 开始爬取
func (s *Spider) Start(platform Platform) error {
	log.Printf("Starting spider for platform: %s", platform.GetName())

	// 获取列表页URLs
	listURLs := platform.GetListURLs(s.config.Platform.URL, s.config.Spider.MaxPages)
	log.Printf("Found %d list pages to crawl", len(listURLs))

	// 创建详情页URL通道
	detailURLChan := make(chan string, 100)
	var wg sync.WaitGroup

	// 启动列表页爬取协程
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动列表页爬取
	for _, listURL := range listURLs {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			if err := s.crawlListPage(url, platform, detailURLChan); err != nil {
				log.Printf("Error crawling list page %s: %v", url, err)
			}
		}(listURL)

		// 延迟避免请求过快
		time.Sleep(time.Duration(s.config.Spider.Delay) * time.Millisecond)
	}

	// 启动详情页爬取协程
	for i := 0; i < s.config.Spider.MaxConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case detailURL, ok := <-detailURLChan:
					if !ok {
						return
					}
					if err := s.crawlDetailPage(detailURL, platform); err != nil {
						log.Printf("Error crawling detail page %s: %v", detailURL, err)
					}
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	// 等待所有列表页爬取完成
	wg.Wait()
	close(detailURLChan)

	log.Println("Spider finished")
	return nil
}

// crawlListPage 爬取列表页
func (s *Spider) crawlListPage(url string, platform Platform, detailURLChan chan<- string) error {
	log.Printf("Crawling list page: %s", url)

	// 获取页面HTML
	html, err := s.fetchPage(url)
	if err != nil {
		return fmt.Errorf("failed to fetch page: %w", err)
	}

	// 解析详情页URLs
	detailURLs, err := platform.ParseListPage(html)
	if err != nil {
		return fmt.Errorf("failed to parse list page: %w", err)
	}

	log.Printf("Found %d detail URLs in list page", len(detailURLs))

	// 发送详情页URL到通道
	for _, detailURL := range detailURLs {
		detailURLChan <- detailURL
	}

	return nil
}

// crawlDetailPage 爬取详情页
func (s *Spider) crawlDetailPage(url string, platform Platform) error {
	log.Printf("Crawling detail page: %s", url)

	// 检查是否已经爬取过
	var existingTeacher database.Teacher
	if err := s.db.Where("url = ?", url).First(&existingTeacher).Error; err == nil {
		log.Printf("Detail page already crawled: %s", url)
		return nil
	}

	// 获取页面HTML
	html, err := s.fetchPage(url)
	if err != nil {
		return fmt.Errorf("failed to fetch page: %w", err)
	}

	// 解析教师信息
	teacher, err := platform.ParseDetailPage(html, url)
	if err != nil {
		return fmt.Errorf("failed to parse detail page: %w", err)
	}

	// 设置平台信息
	teacher.Platform = platform.GetName()

	// 保存到数据库
	if err := s.db.Create(teacher).Error; err != nil {
		return fmt.Errorf("failed to save teacher: %w", err)
	}

	log.Printf("Successfully saved teacher: %s", teacher.Name)

	// 延迟避免请求过快
	time.Sleep(time.Duration(s.config.Spider.Delay) * time.Millisecond)

	return nil
}

// fetchPage 获取页面内容
func (s *Spider) fetchPage(url string) (string, error) {
	return s.httpClient.FetchPage(url)
}
