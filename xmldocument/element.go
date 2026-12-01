package xmldocument

import (
	"slices"

	"github.com/beevik/etree"
)

type Element struct {
	element *etree.Element
}

func (element *Element) Namespace() string {
	return element.element.NamespaceURI()
}

func (element *Element) IsNamespace(namespace string) bool {
	return element.Namespace() == namespace
}

func (element *Element) Name() string {
	return element.element.Tag
}

func (element *Element) IsNamed(name string) bool {
	return element.Name() == name
}

func (element *Element) IsNamedAny(names ...string) bool {
	return slices.ContainsFunc(names, element.IsNamed)
}

func (element *Element) Text() string {
	return element.element.Text()
}

func (element *Element) Attribute(name string) string {
	return element.element.SelectAttrValue(name, "")
}

func (element *Element) ChildOrNil(tag string) *Element {
	if e := element.element.SelectElement(tag); e == nil {
		return nil
	} else {
		return &Element{element: element.element.SelectElement(tag)}
	}
}

func (element *Element) Child(tag string) *Element {
	return &Element{element: element.element.SelectElement(tag).NotNil()}
}

func (element *Element) ChildrenNamed(tag string) Children {
	return func(yield func(*Element) bool) {
		for e := range element.element.SelectElementsSeq(tag) {
			if !yield(&Element{element: e}) {
				return
			}
		}
	}
}

func (element *Element) Children() Children {
	return func(yield func(*Element) bool) {
		for e := range element.element.ChildElementsSeq() {
			if !yield(&Element{element: e}) {
				return
			}
		}
	}
}

func (element *Element) ChildText(tag string) string {
	return element.element.SelectElement(tag).NotNil().Text()
}

func (element *Element) Unwrap() *etree.Element {
	return element.element
}
