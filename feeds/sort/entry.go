package sort

import (
	"fmt"

	"github.com/cbojar/feed-munger/feeds"
)

type EntrySort func(*feeds.Entry, *feeds.Entry) int

func SortFor(field string, direction string) (EntrySort, error) {
	if field == "" && direction == "" {
		return EntriesByUpdatedDesc(), nil
	}

	var sort EntrySort

	switch field {
	case "updated":
		sort = EntriesByUpdatedAsc()
	case "published":
		sort = EntriesByPublishedAsc()
	case "title":
		sort = EntriesByTitleAsc()
	default:
		return nil, fmt.Errorf("unrecognized sort field: %s", field)
	}

	switch direction {
	case "desc":
		sort = sort.Reverse()
	case "asc", "":
		// Nothing to do
	default:
		return nil, fmt.Errorf("unrecognized sort direction: %s", direction)
	}

	return sort, nil
}

func (entrySort EntrySort) Reverse() EntrySort {
	return func(entry1 *feeds.Entry, entry2 *feeds.Entry) int {
		return entrySort(entry2, entry1)
	}
}

func EntriesByUpdatedAsc() EntrySort {
	return func(entry1 *feeds.Entry, entry2 *feeds.Entry) int {
		return entry1.CompareModified(entry2)
	}
}

func EntriesByUpdatedDesc() EntrySort {
	return EntriesByUpdatedAsc().Reverse()
}

func EntriesByPublishedAsc() EntrySort {
	return func(entry1 *feeds.Entry, entry2 *feeds.Entry) int {
		return entry1.CompareReleased(entry2)
	}
}

func EntriesByPublishedDesc() EntrySort {
	return EntriesByPublishedAsc().Reverse()
}

func EntriesByTitleAsc() EntrySort {
	return func(entry1 *feeds.Entry, entry2 *feeds.Entry) int {
		return entry1.CompareTitle(entry2)
	}
}

func EntriesByTitleDesc() EntrySort {
	return EntriesByTitleAsc().Reverse()
}
