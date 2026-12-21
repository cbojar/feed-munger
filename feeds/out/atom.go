package out

import (
	"time"

	"github.com/cbojar/feed-munger/feeds"
	x "github.com/cbojar/feed-munger/xmldocument/write"
)

type AtomFeed struct {
	document *x.Document
	filters  EntryFilter
}

func NewAtomFeed(masthead *feeds.Masthead, filters EntryFilter) *AtomFeed {
	var document *x.Document = x.NewDocument("feed")
	var root *x.Element = document.Root().AddAttributes(x.Attributes{
		"xmlns":    "http://www.w3.org/2005/Atom",
		"xml:lang": masthead.Language,
	})

	root.CreateTextElementIfValue("id", masthead.ID)
	root.CreateTextElementIfValue("title", masthead.Title)

	if masthead.Alternate != "" {
		root.CreateElement("link").AddAttributes(x.Attributes{
			"rel":  "alternate",
			"type": "text/html",
			"href": masthead.Alternate,
		})
	}

	if masthead.Self != "" {
		root.CreateElement("link").AddAttributes(x.Attributes{
			"rel":  "self",
			"type": "application/atom+xml",
			"href": masthead.Self,
		})
	}

	for _, link := range masthead.Links {
		root.CreateElement("link").
			AddAttributeOrDefault("rel", link.Relationship, "alternate").
			AddAttributes(x.Attributes{
				"type":     link.ContentType,
				"hreflang": link.HrefLang,
				"href":     link.Href,
			})
	}

	for _, author := range masthead.Authors {
		var authorXML *x.Element = root.CreateElement("author")
		authorXML.CreateTextElementIfValue("name", author.Name)
		authorXML.CreateTextElementIfValue("uri", author.URI)
		authorXML.CreateTextElementIfValue("email", author.Email)
		authorXML.AddChildren(author.Extensions)
	}

	for _, contributor := range masthead.Contributors {
		var contributorXML *x.Element = root.CreateElement("contributor")
		contributorXML.CreateTextElementIfValue("name", contributor.Name)
		contributorXML.CreateTextElementIfValue("uri", contributor.URI)
		contributorXML.CreateTextElementIfValue("email", contributor.Email)
		contributorXML.AddChildren(contributor.Extensions)
	}

	for _, category := range masthead.Categories {
		root.CreateElement("category").
			AddAttribute("term", category.Term).
			AddAttributeIfValue("scheme", category.Scheme).
			AddAttributeIfValue("label", category.Label)
	}

	var now time.Time = time.Now()
	root.CreateDateElement("updated", time.RFC3339, &now)

	return &AtomFeed{document: document, filters: filters}
}

func (feed *AtomFeed) AddAllNamespaces(namespaces feeds.Namespaces) {
	for _, namespace := range namespaces {
		feed.AddNamespace(namespace)
	}
}

func (feed *AtomFeed) AddNamespace(namespace *feeds.Namespace) {
	feed.document.Root().AddAttribute(namespace.Key(), namespace.Value())
}

func (feed *AtomFeed) AddAllEntries(entries []*feeds.Entry) {
	for _, entry := range entries {
		feed.AddEntry(entry)
	}
}

func (feed *AtomFeed) AddEntry(entry *feeds.Entry) {
	if !feed.filters.ShouldAdd(entry) {
		return
	}

	var entryXML *x.Element = feed.document.Root().CreateElement("entry")
	entryXML.CreateTextElement("id", entry.ID)
	entryXML.CreateTextElement("title", entry.Title)

	entryXML.CreateDateElementFromFirstValue("updated", time.RFC3339, entry.Updated, entry.Published)
	entryXML.CreateDateElementIfValue("published", time.RFC3339, entry.Published)

	for _, link := range entry.Links {
		entryXML.CreateElement("link").
			AddAttributeOrDefault("rel", link.Relationship, "alternate").
			AddAttributes(x.Attributes{
				"type":     link.ContentType,
				"hreflang": link.HrefLang,
				"href":     link.Href,
			})
	}

	for _, author := range entry.Authors {
		var authorXML *x.Element = entryXML.CreateElement("author")
		authorXML.CreateTextElementIfValue("name", author.Name)
		authorXML.CreateTextElementIfValue("uri", author.URI)
		authorXML.CreateTextElementIfValue("email", author.Email)
		authorXML.AddChildren(author.Extensions)
	}

	for _, contributor := range entry.Contributors {
		var contributorXML *x.Element = entryXML.CreateElement("contributor")
		contributorXML.CreateTextElementIfValue("name", contributor.Name)
		contributorXML.CreateTextElementIfValue("uri", contributor.URI)
		contributorXML.CreateTextElementIfValue("email", contributor.Email)
		contributorXML.AddChildren(contributor.Extensions)
	}

	entryXML.CreateTextElementIfValue("summary", entry.Summary)
	entryXML.CreateTextElementIfValue("content", entry.Content)
	entryXML.CreateTextElementIfValue("rights", entry.Rights)

	if entry.Source != "" {
		entryXML.CreateElement("source").CreateTextElement("title", entry.Source)
	}

	for _, category := range entry.Categories {
		entryXML.CreateElement("category").
			AddAttribute("term", category.Term).
			AddAttributeIfValue("scheme", category.Scheme).
			AddAttributeIfValue("label", category.Label)
	}

	entryXML.AddChildren(entry.Extensions)
}

func (feed *AtomFeed) Bytes() ([]byte, error) {
	return feed.document.Bytes()
}
