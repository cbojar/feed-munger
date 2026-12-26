package write

import "github.com/beevik/etree"

type Document struct {
	document    *etree.Document
	root        *Element
	adjustments Adjustments
}

func NewDocument(root string, adjustments Adjustments) *Document {
	var document *etree.Document = etree.NewDocument()
	document.CreateProcInst("xml", `version="1.0" encoding="UTF-8"`)
	var rootElement *Element = &Element{element: document.CreateElement(root), adjustments: adjustments}

	return &Document{document: document, root: rootElement, adjustments: adjustments}
}

func (document *Document) Root() *Element {
	return document.root
}

func (document *Document) Bytes() ([]byte, error) {
	document.document.IndentTabs()
	return document.document.WriteToBytes()
}
