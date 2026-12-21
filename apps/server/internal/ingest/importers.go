package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/vault"
)

type ImportReport struct {
	Source  string `json:"source"`
	Total   int    `json:"total"`
	Created int    `json:"created"`
	Skipped int    `json:"skipped"`
	Errors  int    `json:"errors"`
}

// ParseYouTubeTakeout parses Google Takeout's watch-history.json into Vault CaptureInputs.
func ParseYouTubeTakeout(userID string, data []byte) ([]vault.CaptureInput, error) {
	var entries []struct {
		Header    string `json:"header"`
		Title     string `json:"title"`
		TitleURL  string `json:"titleUrl"`
		Time      string `json:"time"`
		Subtitles []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"subtitles"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parse youtube takeout json: %w", err)
	}

	inputs := make([]vault.CaptureInput, 0, len(entries))
	for _, e := range entries {
		urlStr := strings.TrimSpace(e.TitleURL)
		if urlStr == "" {
			continue
		}
		title := strings.TrimSpace(e.Title)
		title = strings.TrimPrefix(title, "Watched ")
		title = strings.TrimPrefix(title, "Viewed ")

		var channel string
		if len(e.Subtitles) > 0 {
			channel = strings.TrimSpace(e.Subtitles[0].Name)
		}

		var recTime *time.Time
		if t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(e.Time)); err == nil {
			utc := t.UTC()
			recTime = &utc
		}

		meta := map[string]any{
			"import_source": "youtube_takeout",
		}
		if channel != "" {
			meta["channel"] = channel
		}

		var rawSummary strings.Builder
		rawSummary.WriteString("Watched YouTube video: ")
		rawSummary.WriteString(title)
		if channel != "" {
			rawSummary.WriteString(" by ")
			rawSummary.WriteString(channel)
		}

		inputs = append(inputs, vault.CaptureInput{
			UserID:        userID,
			Modality:      vault.ModalityYouTube,
			OriginSurface: "import_youtube",
			Title:         title,
			RawText:       rawSummary.String(),
			SourceURL:     urlStr,
			Metadata:      meta,
			RecordedAt:    recTime,
			OccurredAt:    recTime,
		})
	}
	return inputs, nil
}

// ParseInstagramSaved parses Meta's Instagram Data Export JSON
// (supports both saved_posts.json `saved_saved_media` and saved_collections.json `saved_saved_collections`).
func ParseInstagramSaved(userID string, data []byte) ([]vault.CaptureInput, error) {
	var root struct {
		SavedMedia []struct {
			Title         string `json:"title"`
			StringMapData map[string]struct {
				Href      string `json:"href"`
				Value     string `json:"value"`
				Timestamp int64  `json:"timestamp"`
			} `json:"string_map_data"`
		} `json:"saved_saved_media"`
		SavedCollections []struct {
			Title         string `json:"title"`
			StringMapData map[string]struct {
				Href      string `json:"href"`
				Value     string `json:"value"`
				Timestamp int64  `json:"timestamp"`
			} `json:"string_map_data"`
		} `json:"saved_saved_collections"`
	}
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse instagram export json: %w", err)
	}

	var inputs []vault.CaptureInput

	for _, item := range root.SavedMedia {
		href := ""
		var ts int64
		for _, field := range item.StringMapData {
			if field.Href != "" {
				href = strings.TrimSpace(field.Href)
			}
			if field.Timestamp > 0 {
				ts = field.Timestamp
			}
		}
		if href == "" {
			continue
		}
		creator := strings.TrimSpace(item.Title)
		var recTime *time.Time
		if ts > 0 {
			t := time.Unix(ts, 0).UTC()
			recTime = &t
		}
		title := "Instagram save"
		if creator != "" {
			title = "Instagram post by @" + creator
		}
		inputs = append(inputs, vault.CaptureInput{
			UserID:        userID,
			Modality:      vault.ModalityInstagram,
			OriginSurface: "import_instagram",
			Title:         title,
			RawText:       title + " (" + href + ")",
			SourceURL:     href,
			Metadata: map[string]any{
				"import_source": "instagram_export",
				"creator":       creator,
			},
			RecordedAt: recTime,
			OccurredAt: recTime,
		})
	}

	currentCollection := ""
	for _, item := range root.SavedCollections {
		if nameField, ok := item.StringMapData["Name"]; ok && strings.TrimSpace(nameField.Value) != "" {
			currentCollection = strings.TrimSpace(nameField.Value)
		}
		href := ""
		var ts int64
		for _, field := range item.StringMapData {
			if field.Href != "" {
				href = strings.TrimSpace(field.Href)
			}
			if field.Timestamp > 0 {
				ts = field.Timestamp
			}
		}
		if href == "" {
			continue
		}
		var recTime *time.Time
		if ts > 0 {
			t := time.Unix(ts, 0).UTC()
			recTime = &t
		}
		title := "Instagram save"
		if currentCollection != "" {
			title = fmt.Sprintf("Instagram save [%s]", currentCollection)
		}
		inputs = append(inputs, vault.CaptureInput{
			UserID:        userID,
			Modality:      vault.ModalityInstagram,
			OriginSurface: "import_instagram",
			Title:         title,
			RawText:       title + " (" + href + ")",
			SourceURL:     href,
			Metadata: map[string]any{
				"import_source": "instagram_collections_export",
				"collection":    currentCollection,
			},
			RecordedAt: recTime,
			OccurredAt: recTime,
		})
	}

	return inputs, nil
}

// ImportBatch captures parsed items idempotently into the Vault (duplicates are safely skipped).
func ImportBatch(ctx context.Context, svc *vault.Service, source string, inputs []vault.CaptureInput) ImportReport {
	report := ImportReport{
		Source: source,
		Total:  len(inputs),
	}
	for _, in := range inputs {
		_, created, err := svc.Capture(ctx, in)
		if err != nil {
			report.Errors++
			continue
		}
		if created {
			report.Created++
		} else {
			report.Skipped++
		}
	}
	return report
}
