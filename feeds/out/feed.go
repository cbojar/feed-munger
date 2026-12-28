package out

import (
	"fmt"
	"slices"

	"github.com/cbojar/feed-munger/feeds"
	"github.com/cbojar/feed-munger/feeds/sort"
)

type Feed interface {
	BuildMasthead(*feeds.Masthead)
	AddEntries([]*feeds.Entry)
	Bytes() ([]byte, error)
}

type FeedOptions interface {
	FilterOptions
	AtomOptions
	RSSOptions
	PostSort() (string, string)
	OutputFormat() string
}

type feed struct {
	format  Format
	filters EntryFilter
	sort    sort.EntrySort
}

func NewFeed(options FeedOptions) (Feed, error) {
	var filters EntryFilter = filtersFor(options)
	var outputFormat string = options.OutputFormat()

	var entrySort sort.EntrySort
	var err error
	if entrySort, err = sort.SortFor(options.PostSort()); err != nil {
		return nil, err
	}

	var format Format
	switch outputFormat {
	case "atom":
		format = NewAtomFormat(options)
	case "rss":
		format = NewRSSFormat(options)
	default:
		return nil, fmt.Errorf("unrecognized output format: %s", outputFormat)
	}

	return &feed{format: format, filters: filters, sort: entrySort}, nil
}

func (feed *feed) BuildMasthead(masthead *feeds.Masthead) {
	feed.format.BuildMasthead(masthead)
}

func (feed *feed) AddEntries(entries []*feeds.Entry) {
	var filtered []*feeds.Entry = []*feeds.Entry{}

	for _, entry := range entries {
		if feed.filters.ShouldAdd(entry) {
			filtered = append(filtered, entry)
		}
	}

	slices.SortFunc(filtered, feed.sort)

	for _, entry := range filtered {
		feed.format.AddEntry(entry)
	}
}

func (feed *feed) Bytes() ([]byte, error) {
	return feed.format.Bytes()
}
