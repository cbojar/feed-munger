package out

import (
	"fmt"

	"github.com/cbojar/feed-munger/feeds"
)

type Feed interface {
	BuildMasthead(*feeds.Masthead)
	AddEntries([]*feeds.Entry)
	Bytes() ([]byte, error)
}

type feed struct {
	format  Format
	filters EntryFilter
}

func NewFeed(outputFormat string, filters EntryFilter) (Feed, error) {
	var format Format
	switch outputFormat {
	case "atom":
		format = NewAtomFormat()
	case "rss":
		format = NewRSSFormat()
	default:
		return nil, fmt.Errorf("unrecognized output format: %s", outputFormat)
	}

	return &feed{format: format, filters: filters}, nil
}

func (feed *feed) BuildMasthead(masthead *feeds.Masthead) {
	feed.format.BuildMasthead(masthead)
}

func (feed *feed) AddEntries(entries []*feeds.Entry) {
	for _, entry := range entries {
		if feed.filters.ShouldAdd(entry) {
			feed.format.AddEntry(entry)
		}
	}
}

func (feed *feed) Bytes() ([]byte, error) {
	return feed.format.Bytes()
}
