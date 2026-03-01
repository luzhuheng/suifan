package core

import (
	"anime-rss-downloader/app/models"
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
		// Some feeds put magnet link in Enclosures or Link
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
