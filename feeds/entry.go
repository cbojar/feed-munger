package feeds

import (
	"slices"
	"strings"
	"time"

	"github.com/beevik/etree"
)

type Entry struct {
	ID           string
	Title        string
	Updated      *time.Time
	Published    *time.Time
	Links        []*Link
	Summary      string
	Content      string
	Rights       string
	Authors      []*Person
	Contributors []*Person
	Source       string
	Categories   []*Category
	Extensions   []*etree.Element
}

func (entry *Entry) ArticleLink() *Link {
	for _, link := range entry.Links {
		if link.Relationship == "alternate" && link.ContentType == "text/html" {
			return link
		}
	}

	return nil
}

func (entry *Entry) Released() *time.Time {
	return firstOf(entry.Published, entry.Updated, &time.Time{})
}

func (entry *Entry) Modified() *time.Time {
	return firstOf(entry.Updated, entry.Published, &time.Time{})
}

func (entry *Entry) ModifiedFormatted(format string) string {
	if timestamp := firstOf(entry.Updated, entry.Published); timestamp == nil {
		return ""
	} else {
		return timestamp.Format(format)
	}
}

func (entry *Entry) ReleasedFormatted(format string) string {
	if timestamp := firstOf(entry.Published, entry.Updated); timestamp == nil {
		return ""
	} else {
		return timestamp.Format(format)
	}
}

func (entry *Entry) CompareModified(other *Entry) int {
	return entry.Modified().Compare(*other.Modified())
}

func (entry *Entry) CompareReleased(other *Entry) int {
	return entry.Released().Compare(*other.Released())
}

func (entry *Entry) CompareTitle(other *Entry) int {
	return strings.Compare(entry.comparableTitle(), other.comparableTitle())
}

func (entry *Entry) comparableTitle() string {
	return string(slices.DeleteFunc([]rune(strings.ToLower(entry.Title)), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	}))
}

func firstOf(values ...*time.Time) *time.Time {
	for _, value := range values {
		if value != nil {
			return value
		}
	}

	return nil
}
