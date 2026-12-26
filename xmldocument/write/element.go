package write

import (
	"github.com/beevik/etree"
)

type Element struct {
	element     *etree.Element
	adjustments Adjustments
}

func (element *Element) SetText(value string) *Element {
	element.element.SetText(element.adjustments.Adjust(element.element.FullTag(), value))
	return element
}

func (element *Element) AddAttributes(attributes Attributes) *Element {
	for name, value := range attributes {
		if value != "" {
			element.element.CreateAttr(name, value)
		}
	}

	return element
}

func (element *Element) CreateElement(name string, attributeses ...Attributes) *Element {
	var newElement *Element = &Element{
		element:     element.element.CreateElement(name),
		adjustments: element.adjustments,
	}

	for _, attributes := range attributeses {
		newElement.AddAttributes(attributes)
	}

	return newElement
}

func (element *Element) CreateChild(name string, attributeses ...Attributes) *Element {
	var newElement *Element = element.CreateElement(name)
	for _, attributes := range attributeses {
		newElement.AddAttributes(attributes)
	}

	return element
}

func (element *Element) CreateTextChild(name string, value string, attributeses ...Attributes) *Element {
	if value != "" {
		newElement := element.CreateElement(name).SetText(value)

		for _, attributes := range attributeses {
			newElement.AddAttributes(attributes)
		}
	}

	return element
}

func (element *Element) AddChildren(children []*etree.Element) *Element {
	for _, child := range children {
		element.element.AddChild(child)
	}

	return element
}
