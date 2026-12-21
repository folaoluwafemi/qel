package ingest

import (
	"testing"

	"github.com/folabuilds/qel/server/internal/vault"
)

func TestParseYouTubeTakeout(t *testing.T) {
	raw := []byte(`[
		{
			"header": "YouTube",
			"title": "Watched Design in the Age of AI",
			"titleUrl": "https://www.youtube.com/watch?v=fs2GpXHE3Os",
			"subtitles": [{"name": "Design Channel", "url": "https://youtube.com/c/design"}],
			"time": "2026-10-29T20:15:00.000Z"
		},
		{
			"header": "YouTube",
			"title": "Watched a video that has been removed",
			"time": "2026-10-28T10:00:00.000Z"
		}
	]`)

	inputs, err := ParseYouTubeTakeout("owner", raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(inputs) != 1 {
		t.Fatalf("expected 1 valid video entry, got %d", len(inputs))
	}
	got := inputs[0]
	if got.Modality != vault.ModalityYouTube {
		t.Fatalf("expected youtube modality, got %s", got.Modality)
	}
	if got.Title != "Design in the Age of AI" {
		t.Fatalf("expected Watched prefix stripped, got %q", got.Title)
	}
	if got.RecordedAt == nil || got.RecordedAt.Year() != 2026 {
		t.Fatalf("expected valid recorded_at timestamp, got %v", got.RecordedAt)
	}
	if got.Metadata["channel"] != "Design Channel" {
		t.Fatalf("expected channel metadata, got %v", got.Metadata["channel"])
	}
}

func TestParseInstagramSaved(t *testing.T) {
	raw := []byte(`{
		"saved_saved_media": [
			{
				"title": "minimal_studio",
				"string_map_data": {
					"Saved on": {
						"href": "https://www.instagram.com/p/ABC123/",
						"timestamp": 1762000000
					}
				}
			}
		],
		"saved_saved_collections": [
			{
				"title": "Collection",
				"string_map_data": {
					"Name": {"value": "UI Form Factors"}
				}
			},
			{
				"title": "Saved item",
				"string_map_data": {
					"Added Time": {
						"href": "https://www.instagram.com/p/XYZ789/",
						"timestamp": 1762001000
					}
				}
			}
		]
	}`)

	inputs, err := ParseInstagramSaved("owner", raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(inputs) != 2 {
		t.Fatalf("expected 2 instagram items, got %d", len(inputs))
	}
	if inputs[0].Metadata["creator"] != "minimal_studio" {
		t.Fatalf("expected creator minimal_studio, got %v", inputs[0].Metadata["creator"])
	}
	if inputs[1].Metadata["collection"] != "UI Form Factors" {
		t.Fatalf("expected collection UI Form Factors, got %v", inputs[1].Metadata["collection"])
	}
}
