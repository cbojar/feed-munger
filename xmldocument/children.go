package xmldocument

import (
	"iter"
	"slices"

	"github.com/beevik/etree"
)

type Children iter.Seq[*Element]

func (children Children) Filter(filter func(*Element) bool) Children {
	return func(yield func(*Element) bool) {
		for element := range children {
			if filter(element) {
				if !yield(element) {
					return
				}
			}
		}
	}
}

func (children Children) FilterOut(filter func(*Element) bool) Children {
	return children.Filter(func(element *Element) bool { return !filter(element) })
}

func (children Children) FilterOnAttribute(name string, value string) Children {
	return children.Filter(func(element *Element) bool { return element.Attribute(name) == value })
}

func (children Children) FilterOutAttribute(name string, value string) Children {
	return children.FilterOut(func(element *Element) bool { return element.Attribute(name) == value })
}

func (children Children) First() *Element {
	for child := range children {
		return child
	}

	return &Element{element: etree.NewElement("")}
}

func (children Children) IncludeNamespaces(namespaces ...string) Children {
	return children.Filter(func(element *Element) bool {
		return slices.ContainsFunc(namespaces, element.IsNamespace)
	})
}

func (children Children) ExcludeNamespaces(namespaces ...string) Children {
	return children.Filter(func(element *Element) bool {
		return !slices.ContainsFunc(namespaces, element.IsNamespace)
	})
}
