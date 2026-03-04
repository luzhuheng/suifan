package core

import (
	"anime-rss-downloader/app/models"
	"io"
	"net/http"
	"time"

	"github.com/mmcdole/gofeed"
)

type RSSService struct {
	parser *gofeed.Parser
}

func NewRSSService() *RSSService {
	return &RSSService{
		parser: gofeed.NewParser(),
	}
}

func (s *RSSService) Fetch(url string) (*models.Anime, []models.Episode, error) {
	feed, err := s.parser.ParseURL(url)
	if err != nil {
		return nil, nil, err
	}

	anime := &models.Anime{
		Title:  feed.Title,
		RssURL: url,
	}

	var episodes []models.Episode
	for _, item := range feed.Items {
		// 一些订阅源将磁力链接放在 Enclosures 或 Link 中
		link := item.Link
		if len(item.Enclosures) > 0 {
			link = item.Enclosures[0].URL
		}

		var pubDate time.Time
		if item.PublishedParsed != nil {
			pubDate = *item.PublishedParsed
		} else if item.UpdatedParsed != nil {
			pubDate = *item.UpdatedParsed
		} else {
			// 尝试解析 torrent 扩展中的 pubDate
			// 结构: <torrent><pubDate>2006-01-02T15:04:05</pubDate></torrent>
			// 1. 检查默认命名空间或无命名空间
			if exts, ok := item.Extensions[""]; ok {
				if torrents, ok := exts["torrent"]; ok && len(torrents) > 0 {
					if pubDates, ok := torrents[0].Children["pubDate"]; ok && len(pubDates) > 0 {
						if parsed, err := time.Parse("2006-01-02T15:04:05", pubDates[0].Value); err == nil {
							pubDate = parsed
						}
					}
				}
			}
			// 2. 检查 torrent 命名空间 (例如 xmlns:torrent="...")
			if pubDate.IsZero() {
				if exts, ok := item.Extensions["torrent"]; ok {
					if torrents, ok := exts["torrent"]; ok && len(torrents) > 0 {
						if pubDates, ok := torrents[0].Children["pubDate"]; ok && len(pubDates) > 0 {
							if parsed, err := time.Parse("2006-01-02T15:04:05", pubDates[0].Value); err == nil {
								pubDate = parsed
							}
						}
					}
				}
			}
		}

		if pubDate.IsZero() {
			// fmt.Printf("[RSSService] Warning: No valid pubDate for item '%s', using current time\n", item.Title)
			pubDate = time.Now()
		}

		episodes = append(episodes, models.Episode{
			Title:   item.Title,
			Link:    link,
			PubDate: pubDate,
		})
	}
	return anime, episodes, nil
}

// FetchRaw 获取原始 RSS 文本
func (s *RSSService) FetchRaw(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
