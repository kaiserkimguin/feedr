package main

import (
	"context"
	"fmt"
	"strconv"
)

func handlerBrowse(s *state, cmd command) error {
	limit := 10
	if len(cmd.args) >= 1 {
		var err error
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
	}
	posts, err := s.db.GetPosts(context.Background(), int32(limit))
	if err != nil {
		return err
	}
	for _, post := range posts {
		fmt.Println("## " + post.Title)
		if post.PublishedAt.Valid {
			fmt.Println("Published: " + post.PublishedAt.Time.Format("2006-01-02 15:04:05"))
		}
		fmt.Println("Source: " + post.Url)
		fmt.Println("---")
		if post.Content.Valid {
			fmt.Println(post.Content.String)
		}
		fmt.Println("")
	}
	return nil
}
