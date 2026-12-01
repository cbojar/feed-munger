package xmldocument

import (
	"io"
	"iter"
	"strings"

	"github.com/beevik/etree"
)

type Document struct {
	document *etree.Document
}

func DocumentFrom(data io.Reader) (*Document, error) {
	document := etree.NewDocument()
	if _, err := document.ReadFrom(data); err != nil {
		return nil, err
	} else {
		return DocumentOf(document), nil
	}
}

func DocumentOf(document *etree.Document) *Document {
	return &Document{document: document}
}

func (document *Document) Namespaces() iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, attr := range document.document.Root().Attr {
			if strings.HasPrefix(attr.FullKey(), "xmlns") {
				if !yield(attr.FullKey(), attr.Value) {
					return
				}
			}
		}
	}
}

func (document *Document) Root() *Element {
	return &Element{element: document.document.Root().NotNil()}
}
