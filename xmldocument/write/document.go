package write

import "github.com/beevik/etree"

type Document struct {
	document *etree.Document
	root     *Element
}

func NewDocument(root string) *Document {
	var document *etree.Document = etree.NewDocument()
	document.CreateProcInst("xml", `version="1.0" encoding="UTF-8"`)
	var rootElement *Element = &Element{element: document.CreateElement(root)}

	return &Document{document: document, root: rootElement}
}

func (document *Document) Root() *Element {
	return document.root
}

func (document *Document) Bytes() ([]byte, error) {
	document.document.IndentTabs()
	return document.document.WriteToBytes()
}
