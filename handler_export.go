package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func handlerExport(s *state, cmd command) error {
	limit := 10
	if len(cmd.args) >= 1 {
		var err error
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
	}
	outputDir := "."
	if len(cmd.args) >= 2 {
		outputDir = cmd.args[1]
	}
	posts, err := s.db.GetPosts(context.Background(), int32(limit))
	if err != nil {
		return err
	}
	for _, post := range posts {
		filename := sanitizeFilename(post.Title) + ".md"
		fullPath := filepath.Join(outputDir, filename)
		content := fmt.Sprintf("# %s\n\n", post.Title)
		if post.PublishedAt.Valid {
			content += fmt.Sprintf("Published: %s\n\n---\n\n", post.PublishedAt.Time.Format("2006-01-02"))
		}
		if post.Content.Valid {
			content += post.Content.String + "\n\n---\n\n"
		}
		content += fmt.Sprintf("Source: %s\n", post.Url)
		err := os.WriteFile(fullPath, []byte(content), 0644)
		if err != nil {
			fmt.Printf("error writing %s: %v\n", fullPath, err)
			continue
		}
		fmt.Println("Exported: " + fullPath)
	}
	return nil
}

func sanitizeFilename(name string) string {
	r := []rune(name)
	result := []rune{}
	for _, ch := range r {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
			result = append(result, ch)
		} else if ch == ' ' || ch == '/' || ch == '\\' {
			result = append(result, '-')
		}
	}
	s := string(result)
	if len(s) > 100 {
		s = s[:100]
	}
	return s
}
