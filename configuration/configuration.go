package configuration

import (
	"flag"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

type Options struct {
	inputs          []string
	output          string
	outputFormat    string
	id              string
	name            string
	alternate       string
	self            string
	deduplicateByID bool
	limit           uint
	titleFilter     *regexp.Regexp
	noOlderThan     *time.Time
}

func Read(args []string) (*Options, error) {
	flags := flag.NewFlagSet("", flag.ContinueOnError)
	output := flags.String("output", "-", "The destination to write the output feed to, or - for stdout")
	outputFormat := flags.String("output-format", "atom", "The format to write out the output feed in")
	id := flags.String("id", "", "The ID for the processed feed, or use the current ID of the feed if blank")
	name := flags.String("name", "", "The name for the processed feed, or use the current name of the feed if blank")
	alternate := flags.String("alternate", "", "The URL for the alternate representation of this feed, or use the current if left blank")
	self := flags.String("self", "", "The URL for this feed, or nothing if left blank")
	deduplicateByID := flags.Bool("deduplicate-by-id", false, "Remove duplicate entries based on entry ID")
	limit := flags.Uint("limit", 0, "Limit the number of entries output")
	titleFilterString := flags.String("filter-title", "", "Filter out entries where the title matches the given regular expression")
	noOlderTimestamp := flags.Int64("no-older-than", math.MinInt64, "Filter out entries older than the given unix timestamp in seconds")

	if err := flags.Parse(args); err != nil {
		return nil, err
	}

	var titleFilter *regexp.Regexp
	if titleFilterString != nil && *titleFilterString != "" {
		var err error
		if titleFilter, err = regexp.Compile(*titleFilterString); err != nil {
			return nil, fmt.Errorf("Failed to compile title fitler: %e", err)
		}
	}

	var noOlderThan *time.Time
	if noOlderTimestamp != nil && *noOlderTimestamp > math.MinInt64 {
		noOlderThanDirect := time.Unix(*noOlderTimestamp, 0)
		noOlderThan = &noOlderThanDirect
	}

	inputs := flags.Args()
	if len(inputs) == 0 {
		return nil, fmt.Errorf("No input files given")
	}

	return &Options{
		inputs:          inputs,
		output:          *output,
		outputFormat:    strings.ToLower(*outputFormat),
		id:              *id,
		name:            *name,
		alternate:       *alternate,
		self:            *self,
		deduplicateByID: *deduplicateByID,
		limit:           *limit,
		titleFilter:     titleFilter,
		noOlderThan:     noOlderThan,
	}, nil
}

func (options *Options) Inputs() []string {
	return options.inputs
}

func (options *Options) Output() string {
	return options.output
}

func (options *Options) OutputFormat() string {
	return options.outputFormat
}

func (options *Options) ID() string {
	return options.id
}

func (options *Options) Name() string {
	return options.name
}

func (options *Options) Alternate() string {
	return options.alternate
}

func (options *Options) Self() string {
	return options.self
}

func (options *Options) DeduplicateByID() bool {
	return options.deduplicateByID
}

func (options *Options) Limit() uint {
	return options.limit
}

func (options *Options) TitleFilter() *regexp.Regexp {
	return options.titleFilter
}

func (options *Options) NoOlderThan() *time.Time {
	return options.noOlderThan
}

func (options *Options) String() string {
	return fmt.Sprintf(
		"Configuration{output: %s, output format: %s, id: %s, name: %s, alternate: %s, self: %s, deduplicate by id: %t, limit: %d, title filter: %s, no older than: %s, inputs: %s}",
		options.output,
		options.outputFormat,
		options.id,
		options.name,
		options.alternate,
		options.self,
		options.deduplicateByID,
		options.limit,
		options.titleFilter,
		options.noOlderThan,
		strings.Join(options.inputs, ", "),
	)
}
