package main

import (
	"bytes"
	"context"
	"net/http"
	"regexp"
	"strings"
	"github.com/PuerkitoBio/goquery"
)

func extractText(ctx context.Context, url string, htmlSnippet string) (string, error) {
	if htmlSnippet != "" {
		return htmlToText(htmlSnippet), nil
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "gator")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return "", err
	}
	var textBuf bytes.Buffer
	sel := "article, .post, .entry, #article-body, .article-body, #article-content, .article-content"
	doc.Find(sel).Each(func(i int, s *goquery.Selection) {
		text := s.Find("p, h1, h2, h3, li").Text()
		if text != "" {
			textBuf.WriteString(htmlToText(text))
			textBuf.WriteString("\n")
		}
	})
	result := textBuf.String()
	if result == "" {
		doc.Find("p").Each(func(i int, s *goquery.Selection) {
			textBuf.WriteString(s.Text() + "\n")
		})
		result = textBuf.String()
	}
	return strings.TrimSpace(result), nil
}

func htmlToText(htmlStr string) string {
	tagRe := regexp.MustCompile(`<[^>]+>`)
	text := tagRe.ReplaceAllString(htmlStr, "\n")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&quot;", "\"")
	text = strings.ReplaceAll(text, "&#39;", "'")
	var buf bytes.Buffer
	seen := ""
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && trimmed != seen {
			buf.WriteString(trimmed + "\n")
			seen = trimmed
		}
	}
	return strings.TrimSpace(buf.String())
}

func countWords(text string) int {
	return len(strings.Fields(text))
}
