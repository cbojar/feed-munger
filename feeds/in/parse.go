package in

import (
	"fmt"
	"io"

	x "github.com/cbojar/feed-munger/xmldocument/read"
)

func ParseAll(datas []io.ReadCloser) (*Feeds, error) {
	documents := &Feeds{feeds: make([]*Feed, 0, len(datas))}

	for _, data := range datas {
		if document, err := parse(data); err != nil {
			return nil, err
		} else {
			documents.append(document)
		}
	}

	return documents, nil
}

func parse(data io.ReadCloser) (*Feed, error) {
	if document, err := x.DocumentFrom(data); err != nil {
		return nil, err
	} else if root := document.Root(); root.IsNamed("rss") {
		return NewFeed(NewRSSFormat(document)), nil
	} else if root.IsNamed("feed") {
		return NewFeed(NewAtomFormat(document)), nil
	} else {
		return nil, fmt.Errorf("Unknown feed type: %s", root.Name())
	}
}
