package out

import (
	"github.com/cbojar/feed-munger/feeds"
)

type Format interface {
	BuildMasthead(*feeds.Masthead)
	AddEntry(entry *feeds.Entry)
	Bytes() ([]byte, error)
}
