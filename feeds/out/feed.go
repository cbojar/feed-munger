package out

import (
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

func NewAtomFeed(filters EntryFilter) Feed {
	return &feed{format: NewAtomFormat(), filters: filters}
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
