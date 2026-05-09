package main

import (
	"crypto/sha256"
	"database/sql"
	"context"
	"fmt"
	"time"
	"github.com/google/uuid"
	"github.com/kaiserkimguin/feedr/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	feedURL := s.cfg.FeedURL
	if feedURL == "" {
		return fmt.Errorf("feed_url not set in config")
	}
scrapeFeed(s, feedURL)
	if s.cfg.Interval != "" {
		duration, err := time.ParseDuration(s.cfg.Interval)
		if err != nil {
			return fmt.Errorf("invalid interval %q: %w", s.cfg.Interval, err)
			}
		fmt.Printf("Polling feed every %v\n", duration)
		ticker := time.NewTicker(duration)
		for range ticker.C {
			scrapeFeed(s, feedURL)
			}
	}
	return nil
}

func scrapeFeed(s *state, feedURL string) error {
	RF, err := fetchFeed(context.Background(), feedURL)
	if err != nil {
		fmt.Println("error fetching feed:", err)
		return err
	}
	feed, err := s.db.GetOrCreateFeed(context.Background(), database.GetOrCreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      RF.Channel.Title,
		Url:       feedURL,
	})
	if err != nil {
		return err
	}
	fetched := 0
	skipped := 0
	for _, item := range RF.Channel.Item {
		content, err := extractText(context.Background(), item.Link, item.Content)
		if err != nil {
			fmt.Printf("warning: failed to extract text from %s: %v\n", item.Link, err)
			content = item.Description
		}
		hashBytes := sha256.Sum256([]byte(content))
		contentHash := fmt.Sprintf("%x", hashBytes)
		_, err = s.db.GetPostByHash(context.Background(), sql.NullString{
			String: contentHash,
			Valid:  true,
		})
		if err == nil {
			skipped++
			continue
		}
		parsedTime, timeErr := time.Parse(time.RFC1123Z, item.PubDate)
		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Content:     sql.NullString{String: content, Valid: true},
			ContentHash: sql.NullString{String: contentHash, Valid: true},
			PublishedAt: sql.NullTime{
				Time:  parsedTime,
				Valid: timeErr == nil,
			},
			FeedID: feed.ID,
		})
		if err != nil {
			return err
		}
		fetched++
	}
	fmt.Printf("Fetched %d new posts, skipped %d duplicates\n", fetched, skipped)
	return nil
}
