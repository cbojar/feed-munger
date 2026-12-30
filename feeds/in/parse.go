package in

import (
	"fmt"
	"io"

	"github.com/cbojar/feed-munger/feeds/sort"
	x "github.com/cbojar/feed-munger/xmldocument/read"
)

type FeedOptions interface {
	RSSOptions
	PreSort() (string, string)
}

func ParseAll(options FeedOptions, datas []io.ReadCloser) (*Feeds, error) {
	var entrySort sort.EntrySort
	var err error
	if entrySort, err = sort.SortFor(options.PreSort()); err != nil {
		return nil, err
	}

	documents := &Feeds{feeds: make([]*Feed, 0, len(datas)), sort: entrySort}

	for _, data := range datas {
		if document, err := parse(options, data); err != nil {
			return nil, err
		} else {
			documents.append(document)
		}
	}

	return documents, nil
}

func parse(options FeedOptions, data io.ReadCloser) (*Feed, error) {
	if document, err := x.DocumentFrom(data); err != nil {
		return nil, err
	} else if root := document.Root(); root.IsNamed("rss") {
		return NewFeed(NewRSSFormat(options, document)), nil
	} else if root.IsNamed("feed") {
		return NewFeed(NewAtomFormat(document)), nil
	} else {
		return nil, fmt.Errorf("Unknown feed type: %s", root.Name())
	}
}
