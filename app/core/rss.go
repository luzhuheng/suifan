package core

import (
	"anime-rss-downloader/app/models"
	"github.com/mmcdole/gofeed"
	"io"
	"net/http"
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

		pubDate := *item.PublishedParsed
		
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
