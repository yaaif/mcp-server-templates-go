package tools

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/yaaif/mcp-server-templates-go/internal/adapters/httpclient"
	"github.com/yaaif/mcp-server-templates-go/internal/platform/toolkit"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

// Item is one catalog record.
type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ItemPage is one page of items.
type ItemPage struct {
	Items      []Item `json:"items"`
	NextCursor string `json:"next_cursor,omitempty" jsonschema:"set when more items are available"`
}

// ItemStore is what the tool needs from the outside world. Keeping it small
// lets tests run without a network.
type ItemStore interface {
	List(ctx context.Context, query, cursor string, limit int) (ItemPage, error)
}

type listItemsInput struct {
	Query  string `json:"query,omitempty" jsonschema:"only return items whose name contains this text"`
	Cursor string `json:"cursor,omitempty" jsonschema:"next_cursor from the previous page"`
	Limit  int    `json:"limit,omitempty" jsonschema:"items per page, 1 to 100 (default 20)"`
}

func listItems(store ItemStore) toolkit.Handler[listItemsInput, ItemPage] {
	return func(ctx context.Context, in listItemsInput) (string, ItemPage, error) {
		if in.Limit == 0 {
			in.Limit = defaultPageSize
		}
		if in.Limit < 1 || in.Limit > maxPageSize {
			return "", ItemPage{}, toolkit.Errorf(toolkit.CodeInvalidInput, "limit must be between 1 and %d", maxPageSize)
		}
		page, err := store.List(ctx, strings.TrimSpace(in.Query), in.Cursor, in.Limit)
		if err != nil {
			return "", ItemPage{}, err
		}
		if page.Items == nil {
			page.Items = []Item{} // an empty list, not null
		}
		summary := fmt.Sprintf("Found %d item(s).", len(page.Items))
		if page.NextCursor != "" {
			summary += " More are available: call again with next_cursor."
		}
		return summary, page, nil
	}
}

// HTTPItemStore reads items from UPSTREAM_BASE_URL.
type HTTPItemStore struct {
	Client *httpclient.Client
}

// List calls GET /items on the upstream service.
func (s HTTPItemStore) List(ctx context.Context, query, cursor string, limit int) (ItemPage, error) {
	params := url.Values{"limit": {strconv.Itoa(limit)}}
	if query != "" {
		params.Set("query", query)
	}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	var page ItemPage
	err := s.Client.GetJSON(ctx, "/items", params, &page)
	return page, err
}

// MemoryItemStore serves fixed items when no upstream is configured.
type MemoryItemStore []Item

// SampleItems is the data used by a fresh clone of the template.
func SampleItems() MemoryItemStore {
	return MemoryItemStore{{ID: "1", Name: "Bearing"}, {ID: "2", Name: "Gasket"}, {ID: "3", Name: "Gear"}}
}

// List pages through the fixed items; the cursor is an offset.
func (s MemoryItemStore) List(_ context.Context, query, cursor string, limit int) (ItemPage, error) {
	offset := 0
	if cursor != "" {
		parsed, err := strconv.Atoi(cursor)
		if err != nil || parsed < 0 {
			return ItemPage{}, toolkit.Errorf(toolkit.CodeInvalidInput, "cursor is not valid")
		}
		offset = parsed
	}
	var matches []Item
	for _, item := range s {
		if strings.Contains(strings.ToLower(item.Name), strings.ToLower(query)) {
			matches = append(matches, item)
		}
	}
	offset = min(offset, len(matches))
	end := min(offset+limit, len(matches))
	page := ItemPage{Items: matches[offset:end]}
	if end < len(matches) {
		page.NextCursor = strconv.Itoa(end)
	}
	return page, nil
}
