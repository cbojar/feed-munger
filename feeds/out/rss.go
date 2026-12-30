package out

import (
	"fmt"
	"time"

	"github.com/cbojar/feed-munger/feeds"
	x "github.com/cbojar/feed-munger/xmldocument/write"
)

const rfc822 string = "Mon, 02 Jan 2006 15:04:05 -0700"

type RSSFormat struct {
	document     *x.Document
	channel      *x.Element
	updatedIsNow bool
}

type RSSOptions interface {
	x.AdjustmentOptions
	UpdatedIsNow() bool
}

func NewRSSFormat(options RSSOptions) *RSSFormat {
	var document *x.Document = x.NewDocument("rss", x.AdjustmentsFor(options))

	var root *x.Element = document.Root().AddAttributes(x.Attributes{
		"version":       "2.0",
		"xmlns:atom":    "http://www.w3.org/2005/Atom",
		"xmlns:content": "http://purl.org/rss/1.0/modules/content/",
		"xmlns:dc":      "http://purl.org/dc/elements/1.1/",
	})

	var channel *x.Element = root.CreateElement("channel")

	return &RSSFormat{
		document:     document,
		channel:      channel,
		updatedIsNow: options.UpdatedIsNow(),
	}
}

func (format *RSSFormat) BuildMasthead(masthead *feeds.Masthead) {
	format.document.Root().AddAttributes(x.Attributes{"xml:lang": masthead.Language})

	for _, namespace := range masthead.Namespaces {
		format.document.Root().AddAttributes(x.Attributes{namespace.Key(): namespace.Value()})
	}

	format.channel.
		CreateTextChild("language", masthead.Language).
		CreateTextChild("atom:id", masthead.ID).
		CreateTextChild("title", masthead.Title).
		CreateTextChild("description", masthead.Description).
		CreateTextChild("copyright", masthead.Copyright)

	if masthead.Image != "" {
		format.channel.CreateElement("image").
			CreateTextChild("url", masthead.Image).
			CreateTextChild("title", masthead.Title).
			CreateTextChild("link", masthead.Self)
	}

	format.channel.CreateTextChild("link", masthead.Alternate) // RSS link

	if link := masthead.AlternateLink(); link != nil {
		format.addAtomLink(format.channel, link) // Atom link
	}

	if link := masthead.SelfLink(); link != nil {
		format.addAtomLink(format.channel, link)
	}

	for _, link := range masthead.Links {
		format.addAtomLink(format.channel, link)
	}

	for _, author := range masthead.Authors {
		format.addPerson(format.channel, "creator", author)
	}

	for _, contributor := range masthead.Contributors {
		format.addPerson(format.channel, "contributor", contributor)
	}

	for _, category := range masthead.Categories {
		format.addCategory(format.channel, category)
	}

	format.channel.CreateTextChild("pubDate", masthead.ReleasedFormatted(rfc822))

	if format.updatedIsNow {
		var now time.Time = time.Now()
		format.channel.CreateTextChild("atom:updated", now.Format(time.RFC3339))
		format.channel.CreateTextChild("lastBuildDate", now.Format(rfc822))
	} else {
		format.channel.CreateTextChild("atom:updated", masthead.ModifiedFormatted(time.RFC3339))
		format.channel.CreateTextChild("lastBuildDate", masthead.ModifiedFormatted(rfc822))
	}
}

func (format *RSSFormat) AddEntry(entry *feeds.Entry) {
	var entryXML *x.Element = format.channel.CreateElement("item")

	entryXML.
		CreateTextChild("guid", entry.ID, x.Attributes{"isPermaLink": "false"}).
		CreateTextChild("title", entry.Title).
		CreateTextChild("atom:updated", entry.ModifiedFormatted(time.RFC3339)).
		CreateTextChild("pubDate", entry.ReleasedFormatted(rfc822))

	if link := entry.ArticleLink(); link != nil {
		entryXML.CreateTextChild("link", link.Href)
	}

	for _, link := range entry.Links {
		format.addAtomLink(entryXML, link)
	}

	for _, author := range entry.Authors {
		format.addPerson(entryXML, "creator", author)
	}

	for _, contributor := range entry.Contributors {
		format.addPerson(entryXML, "contributor", contributor)
	}

	entryXML.
		CreateTextChild("description", entry.Summary).
		CreateTextChild("content:encoded", entry.Content).
		CreateTextChild("dc:rights", entry.Rights)

	if entry.Source != "" {
		entryXML.
			CreateTextChild("source", entry.Source).
			CreateTextChild("dc:source", entry.Source)
	}

	for _, category := range entry.Categories {
		format.addCategory(entryXML, category)
	}

	entryXML.AddChildren(entry.Extensions)
}

func (*RSSFormat) addAtomLink(parent *x.Element, link *feeds.Link) {
	parent.CreateChild("atom:link", x.Attributes{
		"rel":      x.ValueOrDefault(link.Relationship, "alternate"),
		"type":     link.ContentType,
		"hreflang": link.HrefLang,
		"href":     link.Href,
		"length":   link.Length,
	})
}

func (*RSSFormat) addPerson(parent *x.Element, role string, person *feeds.Person) {
	parent.CreateTextChild(fmt.Sprintf("dc:%s", role), person.Name)
}

func (*RSSFormat) addCategory(parent *x.Element, category *feeds.Category) {
	parent.CreateTextChild("category", category.Term, x.Attributes{"domain": category.Scheme})
}

func (format *RSSFormat) Bytes() ([]byte, error) {
	return format.document.Bytes()
}
