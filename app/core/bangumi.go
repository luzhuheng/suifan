package core

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"anime-rss-downloader/app/models"

	"github.com/PuerkitoBio/goquery"
	"gorm.io/gorm"
)

type BangumiService struct {
	db *gorm.DB
}

// NewBangumiService 创建 Bangumi 服务实例
func NewBangumiService(db *gorm.DB) *BangumiService {
	return &BangumiService{db: db}
}

// AddSubscription 添加番剧订阅
func (s *BangumiService) AddSubscription(rssURL string) error {
	// 1. 校验 URL
	if !strings.HasPrefix(rssURL, "https://mikanani.me/RSS/Bangumi") {
		return errors.New("无效的 RSS URL: 必须以 https://mikanani.me/RSS/Bangumi 开头")
	}

	// 2. 提取 bangumiId
	re := regexp.MustCompile(`bangumiId=(\d+)`)
	matches := re.FindStringSubmatch(rssURL)
	if len(matches) < 2 {
		return errors.New("无法从 URL 中提取 bangumiId")
	}
	bangumiId := matches[1]

	// 3. 检查数据库中是否存在
	var existingInfo models.AnimeInfo
	result := s.db.Where("bangumi_id = ?", bangumiId).First(&existingInfo)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 未找到，获取并解析
			info, err := s.fetchAndParseBangumi(bangumiId)
			if err != nil {
				return fmt.Errorf("获取番剧信息失败: %w", err)
			}

			// 保存到数据库
			if err := s.db.Create(info).Error; err != nil {
				return fmt.Errorf("保存番剧信息失败: %w", err)
			}
		} else {
			return fmt.Errorf("数据库错误: %w", result.Error)
		}
	} else if existingInfo.IsDelete {
		// 已存在但处于已删除状态，重新订阅时恢复
		if err := s.db.Model(&models.AnimeInfo{}).
			Where("bangumi_id = ?", bangumiId).
			Update("is_delete", false).Error; err != nil {
			return fmt.Errorf("恢复番剧信息失败: %w", err)
		}
	}

	// 4. 保存 RSS 链接
	link := strings.TrimPrefix(rssURL, "https://mikanani.me/RSS")
	rss := models.RSS{Link: link}
	// 使用 FirstOrCreate 避免重复，或者处理错误
	if err := s.db.Create(&rss).Error; err != nil {
		// 如果是唯一约束失败，说明已经存在，可以忽略
		if !strings.Contains(err.Error(), "UNIQUE constraint failed") && !strings.Contains(err.Error(), "Duplicate entry") {
			return fmt.Errorf("保存 RSS 链接失败: %w", err)
		}
	}

	return nil
}

// DeleteSubscription 删除番剧订阅
// 只是标记为删除，并不真正删除数据，以便将来恢复
func (s *BangumiService) DeleteSubscription(bangumiId string) error {
	// 1. 删除 RSS 链接 (停止更新)
	// RSS Link format: /Bangumi?bangumiId=1234&...
	prefix := "/Bangumi?bangumiId=" + bangumiId
	if err := s.db.Where("link LIKE ?", prefix+"%").Delete(&models.RSS{}).Error; err != nil {
		return fmt.Errorf("删除 RSS 链接失败: %w", err)
	}

	// 2. 标记 AnimeInfo 为已删除
	if err := s.db.Model(&models.AnimeInfo{}).Where("bangumi_id = ?", bangumiId).Update("is_delete", true).Error; err != nil {
		return fmt.Errorf("标记番剧信息为已删除失败: %w", err)
	}

	// 3. 删除自动下载任务
	// RSS Link matches the prefix
	if err := s.db.Where("rss_link LIKE ?", prefix+"%").Delete(&models.AutoDownloadTask{}).Error; err != nil {
		return fmt.Errorf("删除自动下载任务失败: %w", err)
	}

	return nil
}

// GetAnimeInfos 分页查询番剧信息
func (s *BangumiService) GetAnimeInfos(page, pageSize int) ([]models.AnimeInfo, int64, error) {
	var infos []models.AnimeInfo
	var total int64

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	// 2. 查询总数
	if err := s.db.Model(&models.AnimeInfo{}).Where("is_delete = ?", false).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 3. 分页查询
	if err := s.db.Where("is_delete = ?", false).Limit(pageSize).Offset(offset).Order("updated_at desc").Find(&infos).Error; err != nil {
		return nil, 0, err
	}
	return infos, total, nil
}

// GetAnimeInfo 根据 bangumiId 获取单个番剧信息
func (s *BangumiService) GetAnimeInfo(bangumiId string) (*models.AnimeInfo, error) {
	var info models.AnimeInfo
	if err := s.db.Where("bangumi_id = ?", bangumiId).First(&info).Error; err != nil {
		return nil, err
	}
	return &info, nil
}

// GetRSSLinks 根据 bangumiId 获取所有相关的 RSS 链接
func (s *BangumiService) GetRSSLinks(bangumiId string) ([]string, error) {
	var links []string
	prefix := "/Bangumi?bangumiId=" + bangumiId

	// 查询 link 字段以特定前缀开头的所有记录
	if err := s.db.Model(&models.RSS{}).
		Where("link LIKE ?", prefix+"%").
		Pluck("link", &links).Error; err != nil {
		return nil, err
	}

	return links, nil
}

// fetchAndParseBangumi 从 Mikan 网站抓取并解析番剧信息
func (s *BangumiService) fetchAndParseBangumi(bangumiId string) (*models.AnimeInfo, error) {
	url := fmt.Sprintf("https://mikanime.tv/Home/Bangumi/%s", bangumiId)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("received status code %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	info := &models.AnimeInfo{
		BangumiID: bangumiId,
	}

	// 解析标题
	info.Title = doc.Find(".bangumi-title").Text()

	// 解析信息节点
	// 5个class="bangumi-info"节点，信息依次为：放送日期、总集数、放送开始、官方网站、Bangumi番组计划链接
	doc.Find(".bangumi-info").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		switch i {
		case 0:
			info.BroadcastDate = text
		case 1:
			info.TotalEpisodes = text
		case 2:
			info.BroadcastStart = text
		case 3:
			info.OfficialWebsite = text
		case 4:
			info.ProjectLink = text
		}
	})

	// 解析海报
	// class="bangumi-poster" style="background-image: url('/images/Bangumi/202510/02a0fa4c.jpg?width=400&height=560&format=webp');"
	style, exists := doc.Find(".bangumi-poster").Attr("style")
	if exists {
		// 从样式中提取 URL
		re := regexp.MustCompile(`url\('([^']+)'\)`)
		matches := re.FindStringSubmatch(style)
		if len(matches) >= 2 {
			info.PosterURL = matches[1]
			// 如有必要处理相对 URL。Mikan 通常使用像 /images/... 这样的相对路径
			if strings.HasPrefix(info.PosterURL, "/") {
				info.PosterURL = "https://mikanani.me" + info.PosterURL
			}
		}
	}

	return info, nil
}

// UpdateAnimeFilters 更新番剧过滤条件
func (s *BangumiService) UpdateAnimeFilters(bangumiId string, include string, exclude string) error {
	var info models.AnimeInfo
	if err := s.db.Where("bangumi_id = ?", bangumiId).First(&info).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 如果没有找到番剧信息，可能需要创建？
			// 但一般情况下，进入详情页时已经 fetchAndParseBangumi 并保存了。
			// 如果不存在，尝试抓取并保存
			newInfo, err := s.fetchAndParseBangumi(bangumiId)
			if err != nil {
				return fmt.Errorf("未找到番剧信息且无法抓取: %w", err)
			}
			info = *newInfo
			info.IncludeKeywords = include
			info.ExcludeKeywords = exclude
			if err := s.db.Create(&info).Error; err != nil {
				return fmt.Errorf("保存番剧信息失败: %w", err)
			}
			return nil
		}
		return err
	}

	info.IncludeKeywords = include
	info.ExcludeKeywords = exclude
	if err := s.db.Save(&info).Error; err != nil {
		return fmt.Errorf("更新过滤条件失败: %w", err)
	}
	return nil
}
