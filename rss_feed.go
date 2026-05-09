package main

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error){
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	RF := &RSSFeed{}
	if err = xml.Unmarshal(data, RF); err !=nil {
		return nil, err
	}
	RF.Channel.Title = html.UnescapeString(RF.Channel.Title)
	RF.Channel.Description = html.UnescapeString(RF.Channel.Description)
	for i := range RF.Channel.Item {
		RF.Channel.Item[i].Title = html.UnescapeString(RF.Channel.Item[i].Title)
		RF.Channel.Item[i].Description = html.UnescapeString(RF.Channel.Item[i].Description)
		if RF.Channel.Item[i].Content != "" {
			RF.Channel.Item[i].Content = html.UnescapeString(RF.Channel.Item[i].Content)
		}
	}
	return RF, nil
}


type RSSFeed struct {
	Channel struct {
		Title       string     `xml:"title"`
		Link        string     `xml:"link"`
		Description string     `xml:"description"`
		Item         []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	Content     string `xml:"content\\:encoded"`
}
