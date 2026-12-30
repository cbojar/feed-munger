package in

import (
	"strings"
	"time"

	"github.com/beevik/etree"
	"github.com/cbojar/feed-munger/feeds"
	x "github.com/cbojar/feed-munger/xmldocument/read"
)

const AtomNS = "http://www.w3.org/2005/Atom"
const AtomNSS = "https://www.w3.org/2005/Atom"

type AtomFormat struct {
	document *x.Document
}

func NewAtomFormat(document *x.Document) *AtomFormat {
	return &AtomFormat{document: document}
}

func (format *AtomFormat) root() *x.Element {
	return format.document.Root()
}

func (format *AtomFormat) Namespaces() feeds.Namespaces {
	namespaces := feeds.Namespaces{}

	for attribute, value := range format.document.Namespaces() {
		if value != AtomNS && value != AtomNSS {
			namespaces = append(namespaces, feeds.NewNamespace(attribute, value))
		}
	}

	return namespaces
}

func (format *AtomFormat) ID() string {
	return format.root().ChildText("id")
}

func (format *AtomFormat) Title() string {
	return format.root().ChildText("title")
}

func (format *AtomFormat) Alternate() string {
	return format.root().ChildrenNamed("link").
		FilterOnAttribute("rel", "alternate").
		First().Attribute("href")
}

func (format *AtomFormat) Self() string {
	return format.root().ChildrenNamed("link").
		FilterOnAttribute("rel", "self").
		First().Attribute("href")
}

func (format *AtomFormat) Authors() []*feeds.Person {
	return format.persons(format.root().ChildrenNamed("author"))
}

func (format *AtomFormat) Contributors() []*feeds.Person {
	return format.persons(format.root().ChildrenNamed("contributor"))
}

func (format *AtomFormat) Categories() []*feeds.Category {
	return format.categories(format.root().ChildrenNamed("category"))
}

func (format *AtomFormat) Copyright() string {
	return format.root().ChildText("rights")
}

func (format *AtomFormat) Description() string {
	return format.root().ChildText("subtitle")
}

func (format *AtomFormat) Image() string {
	return format.root().ChildText("logo")
}

func (format *AtomFormat) Language() string {
	return format.root().Attribute("xml:lang")
}

func (format *AtomFormat) Links() []*feeds.Link {
	linksXML := format.root().ChildrenNamed("link").
		FilterOutAttribute("rel", "").
		FilterOutAttribute("rel", "alternate").
		FilterOutAttribute("rel", "self")

	return format.links(linksXML)
}

func (format *AtomFormat) Published() *time.Time {
	return format.parseTime(format.root().ChildText("published"))
}

func (format *AtomFormat) Updated() *time.Time {
	return format.parseTime(format.root().ChildText("updated"))
}

func (format *AtomFormat) Entries() []*feeds.Entry {
	feedTitle := format.Title()
	entries := []*feeds.Entry{}

	for entryXML := range format.root().ChildrenNamed("entry") {
		entries = append(entries, format.entry(entryXML, feedTitle))
	}

	return entries
}

func (format *AtomFormat) entry(entryXML *x.Element, feedTitle string) *feeds.Entry {
	return &feeds.Entry{
		ID:           entryXML.ChildText("id"),
		Title:        entryXML.ChildText("title"),
		Updated:      format.parseTime(entryXML.ChildText("updated")),
		Published:    format.parseTime(entryXML.ChildText("published")),
		Summary:      entryXML.ChildText("summary"),
		Content:      entryXML.ChildText("content"),
		Rights:       entryXML.ChildText("rights"),
		Source:       feedTitle,
		Links:        format.links(entryXML.ChildrenNamed("link")),
		Authors:      format.persons(entryXML.ChildrenNamed("author")),
		Contributors: format.persons(entryXML.ChildrenNamed("contributor")),
		Categories:   format.categories(entryXML.ChildrenNamed("category")),
		Extensions:   format.extensionsUnder(entryXML),
	}
}

func (*AtomFormat) links(elements x.Children) []*feeds.Link {
	links := []*feeds.Link{}

	for linkXML := range elements {
		link := &feeds.Link{
			Relationship: linkXML.Attribute("rel"),
			ContentType:  linkXML.Attribute("type"),
			HrefLang:     linkXML.Attribute("hreflang"),
			Href:         linkXML.Attribute("href"),
			Length:       linkXML.Attribute("length"),
		}

		links = append(links, link)
	}

	return links
}

func (format *AtomFormat) persons(elements x.Children) []*feeds.Person {
	persons := []*feeds.Person{}

	for personXML := range elements {
		person := &feeds.Person{
			Name:       personXML.ChildText("name"),
			URI:        personXML.ChildText("uri"),
			Email:      personXML.ChildText("email"),
			Extensions: format.extensionsUnder(personXML),
		}

		persons = append(persons, person)
	}

	return persons
}

func (*AtomFormat) categories(elements x.Children) []*feeds.Category {
	categories := []*feeds.Category{}

	for categoryXML := range elements {
		category := &feeds.Category{
			Term:   categoryXML.Attribute("term"),
			Scheme: categoryXML.Attribute("scheme"),
			Label:  categoryXML.Attribute("label"),
		}

		categories = append(categories, category)
	}

	return categories
}

func (*AtomFormat) parseTime(text string) *time.Time {
	if text == "" {
		return nil
	} else if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(text)); err != nil {
		return nil
	} else {
		return &parsed
	}
}

func (*AtomFormat) extensionsUnder(xml *x.Element) []*etree.Element {
	elements := []*etree.Element{}

	for element := range xml.Children().ExcludeNamespaces(AtomNS, AtomNSS) {
		elements = append(elements, element.Unwrap())
	}

	return elements
}
