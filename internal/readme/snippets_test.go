package readme

// This file holds every ```go block of README.md, each in a function whose parameters
// supply the names the snippet uses. TestSnippetsMatchREADME checks that the README
// and this file agree. When you change a snippet, change it in both places. The other
// modules' READMEs are checked by the same test in their own internal/readme.

import (
	"context"
	"strings"

	"github.com/t1sk3/go-utils/core/pair"
)

import "github.com/t1sk3/go-utils/stream"

// The types the snippets assume.

type (
	Row   struct{}
	Image struct{}
	Page  struct{}
)

type store interface{ InsertMany([]Row) error }

// Getting started.

func gettingStarted(lines []string) {
	// The ten most common words of more than three letters.
	counts := stream.FromSlice(lines).
		FlatMap(func(line string) stream.Stream[string] { return stream.FromSlice(strings.Fields(line)) }).
		Map(strings.ToLower).
		Filter(func(w string) bool { return len(w) > 3 }).
		CountBy(stream.Identity)
	top := stream.FromMap(counts).
		Sorted(stream.Reversed(stream.Comparing(func(e pair.Pair[string, int]) int { return e.Second }))).
		Limit(10).
		ToSlice()
	_ = top
}

// One function per package section, in README order.

func streamSection(ctx context.Context, rows stream.Stream[Row], db store, images []Image, resize func(Image) Image,
	urls []string, fetch func(context.Context, string) (Page, error)) error {
	for batch := range rows.Chunk(500).All() {
		if err := db.InsertMany(batch); err != nil {
			return err
		}
	}
	thumbnails := stream.FromSlice(images).MapConcurrent(8, resize).ToSlice()
	pages, err := stream.FromSlice(urls).TryMapConcurrent(ctx, 8, fetch) // fetch(ctx, url) (Page, error)
	_, _ = thumbnails, pages
	return err
}

var _ = []any{gettingStarted, streamSection}
