package write

import "strings"

type Adjustment interface {
	Adjust(tag string, text string) string
}

type Adjustments []Adjustment

func (adjustments Adjustments) Adjust(tag string, text string) string {
	var adjusted string = text

	for _, adjustment := range adjustments {
		adjusted = adjustment.Adjust(tag, text)
	}

	return adjusted
}

type AdjustmentOptions interface {
	TrimWhitespace() bool
}

var TrimAdjustment Adjustment = trimAdjustment{}

func AdjustmentsFor(options AdjustmentOptions) Adjustments {
	var adjustments Adjustments = Adjustments{}

	if options.TrimWhitespace() {
		adjustments = append(adjustments, TrimAdjustment)
	}

	return adjustments
}

type trimAdjustment struct{}

func (adjustment trimAdjustment) Adjust(tag string, text string) string {
	return strings.TrimSpace(text)
}
