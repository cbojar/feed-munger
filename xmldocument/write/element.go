package write

import (
	"time"

	"github.com/beevik/etree"
)

type Element struct {
	element *etree.Element
}

func (element *Element) SetText(value string) *Element {
	element.element.SetText(value)
	return element
}

func (element *Element) AddAttribute(name string, value string) *Element {
	element.element.CreateAttr(name, value)
	return element
}

func (element *Element) AddAttributeIfValue(name string, value string) *Element {
	if value != "" {
		return element.AddAttribute(name, value)
	} else {
		return element
	}
}

func (element *Element) AddAttributeOrDefault(name string, value string, defaultValue string) *Element {
	if value != "" {
		return element.AddAttribute(name, value)
	} else {
		return element.AddAttribute(name, defaultValue)
	}
}

func (element *Element) AddAttributes(attributes Attributes) *Element {
	for name, value := range attributes {
		element.element.CreateAttr(name, value)
	}

	return element
}

func (element *Element) CreateElement(name string) *Element {
	var newElement *etree.Element = element.element.CreateElement(name)
	return &Element{element: newElement}
}

func (element *Element) CreateTextElement(name string, value string) *Element {
	return element.CreateElement(name).SetText(value)
}

func (element *Element) CreateTextElementIfValue(name string, value string) *Element {
	if value != "" {
		return element.CreateTextElement(name, value)
	} else {
		return element.nilElement()
	}
}

func (element *Element) CreateDateElement(name string, format string, value *time.Time) *Element {
	return element.CreateTextElement(name, value.Format(format))
}

func (element *Element) CreateDateElementIfValue(name string, format string, value *time.Time) *Element {
	if value != nil {
		return element.CreateDateElement(name, format, value)
	} else {
		return element.nilElement()
	}
}

func (element *Element) CreateDateElementFromFirstValue(name string, format string, values ...*time.Time) *Element {
	for _, value := range values {
		if value != nil {
			return element.CreateDateElement(name, format, value)
		}
	}

	return element.nilElement()
}

func (element *Element) AddChildren(children []*etree.Element) *Element {
	for _, child := range children {
		element.element.AddChild(child)
	}

	return element
}

func (element *Element) nilElement() *Element {
	return &Element{element: etree.NewElement("")}
}
