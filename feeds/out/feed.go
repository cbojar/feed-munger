package out

import (
	"github.com/cbojar/feed-munger/feeds"
)

type Feed interface {
	AddAllNamespaces(namespaces feeds.Namespaces)
	AddNamespace(namespace *feeds.Namespace)
	AddAllEntries(entries []*feeds.Entry)
	AddEntry(entry *feeds.Entry)
	Bytes() ([]byte, error)
}
