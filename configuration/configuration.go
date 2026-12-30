package configuration

import (
	"flag"
	"fmt"
	"math"
	"regexp"
	"runtime"
	"strings"
	"time"
)

var version string = "development"

type Options struct {
	inputs            []string
	output            string
	outputFormat      string
	id                string
	name              string
	alternate         string
	self              string
	deduplicateByID   bool
	limit             uint
	titleFilter       *regexp.Regexp
	noOlderThan       *time.Time
	trimWhitespace    bool
	preSortField      string
	preSortDirection  string
	postSortField     string
	postSortDirection string
	updatedIsNow      bool
	ignoreLastBuild   bool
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
	trimWhitespace := flags.Bool("trim-whitespace", false, "Trim leading and trailing whitespace of all text nodes (default: false)")
	preSortSpec := flags.String("pre-sort", "updated:desc", "Sort the entries before filtering, format is <field:updated|published|title>:<direction:asc|desc> (default: updated:desc)")
	postSortSpec := flags.String("post-sort", "updated:desc", "Sort the entries after filtering, format is <field:updated|published|title>:<direction:asc|desc> (default: updated:desc)")
	updatedIsNow := flags.Bool("updated-is-now", false, "Set the updated timestamp for the output feed to now instead of the most recently updated feed (default: false)")
	ignoreLastBuild := flags.Bool("ignore-last-build", false, "Ignore the last build date on RSS feeds as the update timestamp (default: false)")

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

	var preSortField string
	var preSortDirection string
	if field, direction, found := strings.Cut(*preSortSpec, ":"); !found {
		return nil, fmt.Errorf("Invalid pre-sort spec: %s", *preSortSpec)
	} else {
		preSortField = strings.ToLower(field)
		preSortDirection = strings.ToLower(direction)
	}

	var postSortField string
	var postSortDirection string
	if field, direction, found := strings.Cut(*postSortSpec, ":"); !found {
		return nil, fmt.Errorf("Invalid post-sort spec: %s", *preSortSpec)
	} else {
		postSortField = strings.ToLower(field)
		postSortDirection = strings.ToLower(direction)
	}

	inputs := flags.Args()
	if len(inputs) == 0 {
		return nil, fmt.Errorf("No input files given")
	}

	return &Options{
		inputs:            inputs,
		output:            *output,
		outputFormat:      strings.ToLower(*outputFormat),
		id:                *id,
		name:              *name,
		alternate:         *alternate,
		self:              *self,
		deduplicateByID:   *deduplicateByID,
		limit:             *limit,
		titleFilter:       titleFilter,
		noOlderThan:       noOlderThan,
		trimWhitespace:    *trimWhitespace,
		preSortField:      preSortField,
		preSortDirection:  preSortDirection,
		postSortField:     postSortField,
		postSortDirection: postSortDirection,
		updatedIsNow:      *updatedIsNow,
		ignoreLastBuild:   *ignoreLastBuild,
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

func (options *Options) TrimWhitespace() bool {
	return options.trimWhitespace
}

func (options *Options) PreSort() (string, string) {
	return options.preSortField, options.preSortDirection
}

func (options *Options) PostSort() (string, string) {
	return options.postSortField, options.postSortDirection
}

func (options *Options) UpdatedIsNow() bool {
	return options.updatedIsNow
}

func (options *Options) IgnoreLastBuild() bool {
	return options.ignoreLastBuild
}

func (options *Options) String() string {
	var output *strings.Builder = &strings.Builder{}
	fmt.Fprintf(output,
		"feed-munger %s-%s/%s (%s)\n",
		version, runtime.GOOS, runtime.GOARCH, runtime.Version())

	fmt.Fprintf(output, "output: %s\n", options.output)
	fmt.Fprintf(output, "output format: %s\n", options.outputFormat)

	if options.id != "" {
		fmt.Fprintf(output, "id: %s\n", options.id)
	}

	if options.name != "" {
		fmt.Fprintf(output, "name: %s\n", options.name)
	}

	if options.alternate != "" {
		fmt.Fprintf(output, "alternate: %s\n", options.alternate)
	}

	if options.self != "" {
		fmt.Fprintf(output, "self: %s\n", options.self)
	}

	fmt.Fprintf(output, "deduplicate by ID: %t\n", options.deduplicateByID)

	if options.limit > 0 {
		fmt.Fprintf(output, "limit: %d\n", options.limit)
	}

	if options.titleFilter != nil {
		fmt.Fprintf(output, "title filter: %s\n", options.titleFilter)
	}

	if options.noOlderThan != nil {
		fmt.Fprintf(output, "no older than: %s\n", options.noOlderThan)
	}

	fmt.Fprintf(output, "trim whitespace: %t\n", options.trimWhitespace)
	fmt.Fprintf(output, "pre-sort: %s:%s\n", options.preSortField, options.preSortDirection)
	fmt.Fprintf(output, "post-sort: %s:%s\n", options.postSortField, options.postSortDirection)
	fmt.Fprintf(output, "updated is now: %t\n", options.updatedIsNow)
	fmt.Fprintf(output, "ignore last build: %t\n", options.ignoreLastBuild)

	fmt.Fprintf(output, "inputs: %s\n", strings.Join(options.inputs, ", "))

	return output.String()
}
