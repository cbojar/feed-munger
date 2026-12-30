package in

import (
	"slices"
	"time"

	"github.com/cbojar/feed-munger/feeds"
	"github.com/cbojar/feed-munger/feeds/sort"
)

type Feeds struct {
	feeds []*Feed
	sort  sort.EntrySort
}

func (in *Feeds) Masthead() *feeds.Masthead {
	if len(in.feeds) == 0 {
		return nil
	}

	first := in.feeds[0]

	return &feeds.Masthead{
		Namespaces:  in.Namespaces(),
		ID:          first.ID,
		Title:       first.Title,
		Alternate:   first.Alternate,
		Self:        first.Self,
		Authors:     in.authors(),
		Categories:  in.categories(),
		Copyright:   first.Copyright,
		Description: first.Description,
		Image:       first.Image,
		Language:    first.Language,
		Links:       in.links(),
		Published:   in.published(),
		Updated:     in.updated(),
	}
}

func (in *Feeds) authors() []*feeds.Person {
	return allOf(in, func(feed *Feed) []*feeds.Person { return feed.Authors })
}

func (in *Feeds) categories() []*feeds.Category {
	return allOf(in, func(feed *Feed) []*feeds.Category { return feed.Categories })
}

func (in *Feeds) links() []*feeds.Link {
	return allOf(in, func(feed *Feed) []*feeds.Link { return feed.Links })
}

func allOf[T any](in *Feeds, these func(*Feed) []T) []T {
	all := []T{}

	for _, feed := range in.feeds {
		all = append(all, these(feed)...)
	}

	return all
}

func (in *Feeds) published() *time.Time {
	var published *time.Time = nil

	for _, feed := range in.feeds {
		if published == nil {
			published = feed.Published
		} else if feed.Published != nil && feed.Published.After(*published) {
			published = feed.Published
		}
	}

	return published
}

func (in *Feeds) updated() *time.Time {
	var updated *time.Time = nil

	for _, feed := range in.feeds {
		if updated == nil {
			updated = feed.Updated
		} else if feed.Updated != nil && feed.Updated.After(*updated) {
			updated = feed.Updated
		}
	}

	return updated
}

func (in *Feeds) All() []*Feed {
	return in.feeds
}

func (in *Feeds) Namespaces() feeds.Namespaces {
	namespaces := feeds.Namespaces{}

	for _, feed := range in.feeds {
		namespaces = append(namespaces, feed.Namespaces...)
	}

	return namespaces
}

func (in *Feeds) Entries() []*feeds.Entry {
	entries := []*feeds.Entry{}
	for _, feed := range in.feeds {
		entries = append(entries, feed.Entries...)
	}

	slices.SortFunc(entries, in.sort)

	return entries
}

func (in *Feeds) append(feed *Feed) {
	in.feeds = append(in.feeds, feed)
}
