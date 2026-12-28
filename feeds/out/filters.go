package out

import (
	"regexp"
	"time"

	"github.com/cbojar/feed-munger/feeds"
	"github.com/hashicorp/go-set"
)

type EntryFilter interface {
	ShouldAdd(*feeds.Entry) bool
}

type FilterOptions interface {
	DeduplicateByID() bool
	Limit() uint
	TitleFilter() *regexp.Regexp
	NoOlderThan() *time.Time
}

func filtersFor(options FilterOptions) EntryFilter {
	var filters EntryFilter = &AlwaysEntryFilter{}
	if options.DeduplicateByID() {
		filters = FilterByUniqueIDs(filters)
	}

	if limit := options.Limit(); limit > 0 {
		filters = FilterByMaxEntries(limit, filters)
	}

	if titleFilter := options.TitleFilter(); titleFilter != nil {
		filters = FilterOutByTitle(titleFilter, filters)
	}

	if noOlderThan := options.NoOlderThan(); noOlderThan != nil {
		filters = FilterModifiedOlderThan(noOlderThan, filters)
	}

	return filters
}

type AlwaysEntryFilter struct{}

func (*AlwaysEntryFilter) ShouldAdd(*feeds.Entry) bool {
	return true
}

type UniqueIDEntryFilter struct {
	ids  *set.Set[string]
	next EntryFilter
}

func FilterByUniqueIDs(next EntryFilter) *UniqueIDEntryFilter {
	return &UniqueIDEntryFilter{
		ids:  set.New[string](16),
		next: next,
	}
}

func (filter *UniqueIDEntryFilter) ShouldAdd(entry *feeds.Entry) bool {
	if entry.ID == "" {
		return filter.next.ShouldAdd(entry)
	} else if filter.ids.Contains(entry.ID) {
		return false
	} else if !filter.next.ShouldAdd(entry) {
		return false
	} else {
		filter.ids.Insert(entry.ID)
		return true
	}
}

type CountLimitFilter struct {
	count uint
	limit uint
	next  EntryFilter
}

func FilterByMaxEntries(limit uint, next EntryFilter) *CountLimitFilter {
	return &CountLimitFilter{
		count: 0,
		limit: limit,
		next:  next,
	}
}

func (filter *CountLimitFilter) ShouldAdd(entry *feeds.Entry) bool {
	if filter.count >= filter.limit {
		return false
	} else if !filter.next.ShouldAdd(entry) {
		return false
	} else {
		filter.count += 1
		return true
	}
}

type TitleFilter struct {
	pattern *regexp.Regexp
	next    EntryFilter
}

func FilterOutByTitle(pattern *regexp.Regexp, next EntryFilter) *TitleFilter {
	return &TitleFilter{
		pattern: pattern,
		next:    next,
	}
}

func (filter *TitleFilter) ShouldAdd(entry *feeds.Entry) bool {
	return !filter.pattern.MatchString(entry.Title) && filter.next.ShouldAdd(entry)
}

type ModifiedNoOlderThanFilter struct {
	threshold *time.Time
	next      EntryFilter
}

func FilterModifiedOlderThan(threshold *time.Time, next EntryFilter) *ModifiedNoOlderThanFilter {
	return &ModifiedNoOlderThanFilter{
		threshold: threshold,
		next:      next,
	}
}

func (filter *ModifiedNoOlderThanFilter) ShouldAdd(entry *feeds.Entry) bool {
	return !entry.Modified().Before(*filter.threshold) && filter.next.ShouldAdd(entry)
}
