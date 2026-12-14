package logic

import (
	"encoding/json"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/askxuan/ai-service/internal/reportdoc"
)

// This is a display snapshot. The tool response supplied to the model is never
// replaced by this text, and the private contents of a report or memory stay out.
func toolSummary(name, raw string) string {
	switch name {
	case "recall_memory":
		return "已检索当前用户明确保存的记忆"
	case "read_report":
		return "已读取本会话关联的已解锁报告"
	case "search_knowledge", "search_web", "read_webpage":
		var data struct {
			Hits []struct {
				Title    string
				Citation int
				Text     string
			}
			Sources []struct {
				Title   string
				Snippet string
			}
			Text string
		}
		if json.Unmarshal([]byte(raw), &data) != nil {
			return ""
		}
		if name == "read_webpage" {
			return excerpt(data.Text, 1200)
		}
		// Do not copy graph data, document IDs, signed links, or retrieval settings.
		var lines []string
		for _, hit := range data.Hits {
			if hit.Citation > 0 && hit.Title != "" {
				lines = append(lines, hit.Title+" · "+excerpt(hit.Text, 150))
			}
		}
		for _, source := range data.Sources {
			if source.Title != "" {
				lines = append(lines, source.Title+" · "+excerpt(source.Snippet, 150))
			}
		}
		if len(lines) == 0 {
			return "没有匹配的资料"
		}
		return excerpt(strings.Join(lines, "\n\n"), 3500)
	}
	// The database caps each result at 4,000 characters. Prefer selected complete
	// calculation facts over cutting a large JSON document in the middle of a key.
	if name == "lookup_platform_catalog" {
		return raw
	}
	doc := reportdoc.New()
	doc.Add(name, raw)
	var lines []string
	for _, block := range doc.Blocks {
		if block.Title == "采用的地区坐标" || block.Title == "排盘时间核对" {
			continue
		}
		if len(block.Items)+len(block.Rows) == 0 {
			continue
		}
		lines = append(lines, block.Title)
		for _, item := range block.Items[:min(len(block.Items), 12)] {
			lines = append(lines, item.Label+"　"+item.Value)
		}
		if len(block.Columns) > 0 {
			lines = append(lines, strings.Join(block.Columns, " · "))
		}
		for _, row := range block.Rows[:min(len(block.Rows), 12)] {
			lines = append(lines, strings.Join(row, " · "))
		}
	}
	if len(lines) > 0 {
		return excerpt(strings.Join(lines, "\n"), 3900)
	}
	if i := strings.Index(raw, "\n{"); i >= 0 {
		raw = raw[:i]
	}
	if strings.HasPrefix(strings.TrimSpace(raw), "{") && (!json.Valid([]byte(raw)) || strings.Contains(raw, "placeResolutionInfo") || strings.Contains(raw, "时间校正")) {
		return ""
	}
	return excerpt(raw, 3900)
}

func excerpt(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	return string([]rune(text)[:limit]) + "…"
}

func traceInput(name, raw string) map[string]any {
	values := map[string]any{}
	if name == "read_report" || name == "recall_memory" || json.Unmarshal([]byte(raw), &values) != nil || values == nil {
		return map[string]any{}
	}
	if name == "read_webpage" {
		link, _ := values["url"].(string)
		if u, err := url.Parse(link); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" {
			return map[string]any{"domain": u.Hostname()}
		}
		return map[string]any{}
	}
	return values
}
