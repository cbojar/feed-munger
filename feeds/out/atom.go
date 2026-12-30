package out

import (
	"time"

	"github.com/cbojar/feed-munger/feeds"
	x "github.com/cbojar/feed-munger/xmldocument/write"
)

type AtomFormat struct {
	document     *x.Document
	updatedIsNow bool
}

type AtomOptions interface {
	x.AdjustmentOptions
	UpdatedIsNow() bool
}

func NewAtomFormat(options AtomOptions) *AtomFormat {
	var document *x.Document = x.NewDocument("feed", x.AdjustmentsFor(options))
	document.Root().AddAttributes(x.Attributes{"xmlns": "http://www.w3.org/2005/Atom"})

	return &AtomFormat{document: document, updatedIsNow: options.UpdatedIsNow()}
}

func (format *AtomFormat) BuildMasthead(masthead *feeds.Masthead) {
	var root *x.Element = format.document.Root()

	root.AddAttributes(x.Attributes{"xml:lang": masthead.Language})

	for _, namespace := range masthead.Namespaces {
		root.AddAttributes(x.Attributes{namespace.Key(): namespace.Value()})
	}

	root.
		CreateTextChild("id", masthead.ID).
		CreateTextChild("title", masthead.Title)

	if link := masthead.AlternateLink(); link != nil {
		format.addLink(root, link)
	}

	if link := masthead.SelfLink(); link != nil {
		format.addLink(root, link)
	}

	for _, link := range masthead.Links {
		format.addLink(root, link)
	}

	for _, author := range masthead.Authors {
		format.addPerson(root, "author", author)
	}

	for _, contributor := range masthead.Contributors {
		format.addPerson(root, "contributor", contributor)
	}

	for _, category := range masthead.Categories {
		format.addCategory(root, category)
	}

	if format.updatedIsNow {
		root.CreateTextChild("updated", time.Now().Format(time.RFC3339))
	} else {
		root.CreateTextChild("updated", masthead.ModifiedFormatted(time.RFC3339))
	}
}

func (format *AtomFormat) AddEntry(entry *feeds.Entry) {
	var entryXML *x.Element = format.document.Root().CreateElement("entry")

	entryXML.
		CreateTextChild("id", entry.ID).
		CreateTextChild("title", entry.Title)

	entryXML.CreateTextChild("updated", entry.ModifiedFormatted(time.RFC3339))
	entryXML.CreateTextChild("published", entry.ReleasedFormatted(time.RFC3339))

	for _, link := range entry.Links {
		format.addLink(entryXML, link)
	}

	for _, author := range entry.Authors {
		format.addPerson(entryXML, "author", author)
	}

	for _, contributor := range entry.Contributors {
		format.addPerson(entryXML, "contributor", contributor)
	}

	entryXML.
		CreateTextChild("summary", entry.Summary).
		CreateTextChild("content", entry.Content).
		CreateTextChild("rights", entry.Rights)

	if entry.Source != "" {
		entryXML.CreateElement("source").CreateTextChild("title", entry.Source)
	}

	for _, category := range entry.Categories {
		format.addCategory(entryXML, category)
	}

	entryXML.AddChildren(entry.Extensions)
}

func (*AtomFormat) addLink(parent *x.Element, link *feeds.Link) {
	parent.CreateChild("link", x.Attributes{
		"rel":      x.ValueOrDefault(link.Relationship, "alternate"),
		"type":     link.ContentType,
		"hreflang": link.HrefLang,
		"href":     link.Href,
		"length":   link.Length,
	})
}

func (*AtomFormat) addPerson(parent *x.Element, role string, person *feeds.Person) {
	parent.CreateElement(role).
		CreateTextChild("name", person.Name).
		CreateTextChild("uri", person.URI).
		CreateTextChild("email", person.Email).
		AddChildren(person.Extensions)
}

func (*AtomFormat) addCategory(parent *x.Element, category *feeds.Category) {
	parent.CreateChild("category", x.Attributes{
		"term":   category.Term,
		"scheme": category.Scheme,
		"label":  category.Label,
	})
}

func (format *AtomFormat) Bytes() ([]byte, error) {
	return format.document.Bytes()
}
