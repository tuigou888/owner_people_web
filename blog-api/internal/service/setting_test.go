package service

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeHeaderNav(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:  "accepts internal and external links",
			input: `[{"label":"  文章 ","href":"/posts"},{"label":"GitHub","href":"https://github.com/example"}]`,
		},
		{
			name:    "rejects unsupported schemes",
			input:   `[{"label":"坏链接","href":"javascript:alert(1)"}]`,
			wantErr: true,
		},
		{
			name:    "rejects protocol relative links",
			input:   `[{"label":"外链","href":"//example.com"}]`,
			wantErr: true,
		},
		{
			name:    "rejects empty labels",
			input:   `[{"label":" ","href":"/posts"}]`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeHeaderNav(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalizeHeaderNav() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			var items []HeaderNavItem
			if err := json.Unmarshal([]byte(got), &items); err != nil {
				t.Fatalf("normalized JSON is invalid: %v", err)
			}
			if len(items) != 2 || items[0].Label != "文章" {
				t.Fatalf("unexpected normalized navigation: %#v", items)
			}
		})
	}

	tooMany := make([]HeaderNavItem, 11)
	for i := range tooMany {
		tooMany[i] = HeaderNavItem{Label: "标签", Href: "/posts"}
	}
	payload, err := json.Marshal(tooMany)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := normalizeHeaderNav(string(payload)); err == nil || !strings.Contains(err.Error(), "最多 10 项") {
		t.Fatalf("normalizeHeaderNav() should reject more than 10 items, got %v", err)
	}
}
