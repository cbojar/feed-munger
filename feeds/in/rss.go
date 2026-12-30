package in

import (
	"regexp"
	"time"

	"github.com/beevik/etree"
	"github.com/cbojar/feed-munger/feeds"
	x "github.com/cbojar/feed-munger/xmldocument/read"
)

const DublinCoreNS string = "http://purl.org/dc/elements/1.1/"
const ContentNS string = "http://purl.org/rss/1.0/modules/content/"

type RSSOptions interface {
	IgnoreLastBuild() bool
}

type RSSFormat struct {
	document        *x.Document
	ignoreLastBuild bool
}

func NewRSSFormat(options RSSOptions, document *x.Document) *RSSFormat {
	return &RSSFormat{document: document, ignoreLastBuild: options.IgnoreLastBuild()}
}

func (format *RSSFormat) channel() *x.Element {
	return format.document.Root().Child("channel")
}

func (format *RSSFormat) Namespaces() feeds.Namespaces {
	namespaces := feeds.Namespaces{}

	for attribute, value := range format.document.Namespaces() {
		if value != AtomNS && value != AtomNSS {
			namespaces = append(namespaces, feeds.NewNamespace(attribute, value))
		}
	}

	return namespaces
}

func (format *RSSFormat) ID() string {
	return format.channel().ChildText("atom:id")
}

func (format *RSSFormat) Title() string {
	return format.channel().ChildText("title")
}

func (format *RSSFormat) Alternate() string {
	return format.channel().ChildrenNamed("link").
		IncludeNamespaces("").
		First().Text()
}

func (format *RSSFormat) Self() string {
	return format.channel().ChildrenNamed("atom:link").
		FilterOnAttribute("rel", "self").
		First().Attribute("href")
}

func (format *RSSFormat) Authors() []*feeds.Person {
	authors := []*feeds.Person{}

	if editor := format.editor(format.channel().ChildOrNil("managingEditor")); editor != nil {
		authors = append(authors, editor)
	}

	authors = append(authors, format.atomPersons(format.channel().ChildrenNamed("atom:author"))...)
	authors = append(authors, format.dublinCorePersons(format.channel().ChildrenNamed("dc:creator"))...)

	return authors
}

func (format *RSSFormat) editor(editorXML *x.Element) *feeds.Person {
	if editorXML == nil {
		return nil
	}

	pattern := regexp.MustCompile(`^(.*@.*)\s+\((.*)\)\s*$`)
	if matches := pattern.FindStringSubmatch(editorXML.Text()); matches != nil {
		return &feeds.Person{
			Name:       matches[2],
			URI:        "",
			Email:      matches[1],
			Extensions: []*etree.Element{},
		}
	} else {
		return &feeds.Person{
			Name:       "",
			URI:        "",
			Email:      editorXML.Text(),
			Extensions: []*etree.Element{},
		}
	}
}

func (format *RSSFormat) Contributors() []*feeds.Person {
	// Contributors do not exist in RSS
	return []*feeds.Person{}
}

func (format *RSSFormat) Categories() []*feeds.Category {
	return format.categories(format.channel().ChildrenNamed("category"))
}

func (format *RSSFormat) Copyright() string {
	return format.channel().ChildText("copyright")
}

func (format *RSSFormat) Description() string {
	return format.channel().ChildText("description")
}

func (format *RSSFormat) Image() string {
	return format.channel().ChildText("image")
}

func (format *RSSFormat) Language() string {
	return format.channel().ChildText("language")
}

func (format *RSSFormat) Links() []*feeds.Link {
	return format.atomLinks(format.channel().ChildrenNamed("atom:link"))
}

func (format *RSSFormat) Published() *time.Time {
	return format.parseTime(format.channel().ChildText("pubDate"))
}

func (format *RSSFormat) Updated() *time.Time {
	if format.ignoreLastBuild {
		return format.Published()
	} else {
		return format.parseTime(format.channel().ChildText("lastBuildDate"))
	}
}

func (format *RSSFormat) Entries() []*feeds.Entry {
	feedTitle := format.Title()
	entries := []*feeds.Entry{}

	for entryXML := range format.channel().ChildrenNamed("item") {
		entries = append(entries, format.entry(entryXML, feedTitle))
	}

	return entries
}

func (format *RSSFormat) entry(entryXML *x.Element, feedTitle string) *feeds.Entry {
	links := []*feeds.Link{}
	if linkXML := entryXML.ChildOrNil("link"); linkXML != nil {
		link := &feeds.Link{
			Relationship: "alternate",
			ContentType:  "text/html",
			HrefLang:     "",
			Href:         linkXML.Text(),
			Length:       "",
		}
		links = append(links, link)
	}

	if linkXML := entryXML.ChildOrNil("enclosure"); linkXML != nil {
		link := &feeds.Link{
			Relationship: "enclosure",
			ContentType:  linkXML.Attribute("type"),
			HrefLang:     "",
			Href:         linkXML.Attribute("url"),
			Length:       linkXML.Attribute("length"),
		}
		links = append(links, link)
	}

	links = append(links, format.atomLinks(entryXML.ChildrenNamed("atom:link"))...)

	var authors []*feeds.Person = []*feeds.Person{}
	authors = append(authors, format.atomPersons(entryXML.ChildrenNamed("atom:author"))...)
	authors = append(authors, format.dublinCorePersons(entryXML.ChildrenNamed("dc:creator"))...)

	var contributors []*feeds.Person = []*feeds.Person{}
	contributors = append(contributors, format.atomPersons(entryXML.ChildrenNamed("atom:contributor"))...)
	contributors = append(contributors, format.dublinCorePersons(entryXML.ChildrenNamed("dc:contributor"))...)

	return &feeds.Entry{
		ID:           entryXML.ChildText("guid"),
		Title:        entryXML.ChildText("title"),
		Updated:      format.parseTime(entryXML.ChildText("atom:updated")),
		Published:    format.parseTime(entryXML.ChildText("pubDate")),
		Summary:      entryXML.ChildText("description"),
		Content:      entryXML.ChildText("content:encoded"),
		Rights:       entryXML.ChildText("copyright"),
		Source:       feedTitle,
		Links:        links,
		Authors:      authors,
		Contributors: contributors,
		Categories:   format.categories(entryXML.ChildrenNamed("category")),
		Extensions:   format.extensionsToRSSUnder(entryXML),
	}
}

func (*RSSFormat) atomLinks(elements x.Children) []*feeds.Link {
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

func (format *RSSFormat) atomPersons(elements x.Children) []*feeds.Person {
	persons := []*feeds.Person{}

	for personXML := range elements {
		person := &feeds.Person{
			Name:       personXML.ChildText("name"),
			URI:        personXML.ChildText("uri"),
			Email:      personXML.ChildText("email"),
			Extensions: format.extensionsToAtomUnder(personXML),
		}

		persons = append(persons, person)
	}

	return persons
}

func (format *RSSFormat) dublinCorePersons(elements x.Children) []*feeds.Person {
	var persons []*feeds.Person = []*feeds.Person{}

	for personXML := range elements {
		person := &feeds.Person{
			Name:       personXML.Text(),
			URI:        "",
			Email:      "",
			Extensions: []*etree.Element{},
		}

		persons = append(persons, person)
	}

	return persons
}

func (*RSSFormat) categories(elements x.Children) []*feeds.Category {
	categories := []*feeds.Category{}

	for categoryXML := range elements {
		category := &feeds.Category{
			Term:   categoryXML.Text(),
			Scheme: categoryXML.Attribute("domain"),
			Label:  "",
		}

		categories = append(categories, category)
	}

	return categories
}

func (*RSSFormat) parseTime(text string) *time.Time {
	if text == "" {
		return nil
	} else if parsed, err := time.Parse(time.RFC822, text); err == nil {
		return &parsed
	} else if parsed, err := time.Parse(time.RFC1123, text); err == nil {
		return &parsed
	} else if parsed, err := time.Parse("Mon, 02 Jan 2006 15:04 MST", text); err == nil {
		return &parsed
	} else if parsed, err := time.Parse(time.RFC850, text); err == nil {
		return &parsed
	} else if parsed, err := time.Parse(time.ANSIC, text); err == nil {
		return &parsed
	} else if parsed, err := time.Parse(time.DateTime, text); err == nil {
		return &parsed
	} else if parsed, err := time.Parse(time.Layout, text); err == nil {
		return &parsed
	} else if parsed, err := time.Parse(time.RubyDate, text); err == nil {
		return &parsed
	} else if parsed, err := time.Parse(time.UnixDate, text); err == nil {
		return &parsed
	} else {
		return nil
	}
}

func (*RSSFormat) extensionsToRSSUnder(xml *x.Element) []*etree.Element {
	elements := []*etree.Element{}

	for element := range xml.Children().ExcludeNamespaces("") {
		if element.IsNamespace(AtomNS) && element.IsNamedAny("id", "author", "contributor", "link", "updated") {
			continue
		} else if element.IsNamespace(DublinCoreNS) && element.IsNamedAny("creator", "contributor") {
			continue
		} else if element.IsNamespace(ContentNS) && element.IsNamed("encoded") {
			continue
		} else {
			elements = append(elements, element.Unwrap())
		}
	}

	return elements
}

func (*RSSFormat) extensionsToAtomUnder(xml *x.Element) []*etree.Element {
	elements := []*etree.Element{}

	for element := range xml.Children().ExcludeNamespaces(AtomNS, AtomNSS) {
		elements = append(elements, element.Unwrap())
	}

	return elements
}
