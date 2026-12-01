// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package shared

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	// columnPadding is the horizontal padding every cell gets, one column on each side
	columnPadding = 2
	// breakpoints are the extra characters a cell may wrap on. lipgloss only ever breaks on whitespace and hyphens, which chops a path like /var/lib/grendel/images/rocky9/vmlinuz mid-name
	breakpoints = "/"
)

// tableBorder is the border the tables are drawn with, borderCells assumes its runes are a single cell wide
var tableBorder = lipgloss.ASCIIBorder()

// Column describes a single column of a list command's table output
type Column struct {
	// Name is the header text. The --columns and --filter flags match it ignoring case, spaces, hyphens and underscores
	Name string
	// Width pins the column to a fixed width, padding included, instead of letting the table size it. Zero lets the table pick the width
	Width int
	// MinWidth keeps the column from being squeezed below this width, padding included, while leaving it free to grow. Without one a column can be squeezed down to a single character, which is only reached once every other column is that narrow too
	MinWidth int
	// Hidden leaves the column out unless --columns asks for it. --filter still matches against it
	Hidden bool
}

// TableOptions are the display flags the list commands share, see RegisterTableFlags
type TableOptions struct {
	// Width fits the table to this many columns instead of to the terminal. It takes precedence over NoWrap and applies to piped output too, where there is no terminal width to go by
	Width int
	// NoWrap leaves the columns at their natural width instead of fitting them to the terminal, long rows run past the edge
	NoWrap bool
	// NoBorder drops the box around the table and the rules between the columns
	NoBorder bool
	// BorderRows draws a rule between every row even when none of them wrap. By default the rules appear only once a row spans more than one line, where they are what tells the rows apart
	BorderRows bool
	// Format is one of formats, empty means table. Width, NoWrap, NoBorder and BorderRows only apply to table
	Format string
	// NoHeaders drops the header row from plain, csv and tsv output
	NoHeaders bool
}

var formats = []string{"table", "plain", "csv", "tsv", "json"}

// placeholder is what TableFlags tables show in an empty cell, and what --filter accepts for one
const placeholder = "-"

type TableFlags struct {
	columns columnsValue
	filters filterValue
	options TableOptions
}

// RegisterTableFlags adds the shared table flags to a list command: the display flags, --columns, which picks the columns, --filter, which picks the rows, and --format. Their values are checked as pflag parses them, so a typo fails before a slow request rather than after it
func RegisterTableFlags(command *cobra.Command, columns []Column) *TableFlags {
	flags := &TableFlags{columns: columnsValue{all: columns}, filters: filterValue{columns: columns}}
	flags.options.Format = "table"

	command.Flags().IntVar(&flags.options.Width, "width", 0, "fit the table to this many columns instead of the terminal width")
	command.Flags().BoolVar(&flags.options.NoWrap, "no-wrap", false, "don't fit the table to the terminal width")
	command.Flags().BoolVar(&flags.options.NoBorder, "no-border", false, "don't draw the table border")
	command.Flags().BoolVar(&flags.options.BorderRows, "border-rows", false, "always draw a rule between rows, not just when a row wraps")
	command.Flags().Var(&flags.columns, "columns", "columns to show in this order, or +column and -column to add to or remove from the defaults")
	command.RegisterFlagCompletionFunc("columns", ColumnCompletion(columns))
	command.Flags().Var(&flags.filters, "filter", "only show rows where COLUMN=VALUE, COLUMN!=VALUE, COLUMN=~REGEX or COLUMN!~REGEX, repeat to require all of them. An empty VALUE or - matches an empty cell")
	command.RegisterFlagCompletionFunc("filter", FilterCompletion(columns))
	command.Flags().Var((*formatValue)(&flags.options.Format), "format", "output format: "+strings.Join(formats, ", "))
	command.RegisterFlagCompletionFunc("format", cobra.FixedCompletions(formats, cobra.ShellCompDirectiveNoFileComp))
	command.Flags().BoolVar(&flags.options.NoHeaders, "no-headers", false, "don't print the header row in plain, csv and tsv output")

	return flags
}

// Table builds the command's table as its flags ask for it, with a dash in the cells that have no value
func (f *TableFlags) Table() *Table {
	t := NewTable(f.columns.all).Options(f.options).Empty(placeholder)
	t.filters = f.filters.filters

	if f.columns.order != nil {
		t.order = f.columns.order
	}

	return t
}

type formatValue string

func (v *formatValue) String() string { return string(*v) }
func (v *formatValue) Type() string   { return "string" }

func (v *formatValue) Set(value string) error {
	if !slices.Contains(formats, value) {
		return fmt.Errorf("expected one of: %s", strings.Join(formats, ", "))
	}

	*v = formatValue(value)

	return nil
}

// columnsValue is the --columns flag. Like a pflag string slice it splits on commas and a repeated flag adds to the list, and the order is worked out on every Set so a bad name fails while the flags are parsed
type columnsValue struct {
	all     []Column
	entries []string
	order   []int
}

func (v *columnsValue) String() string { return strings.Join(v.entries, ",") }

// Type is what pflag shows in the help, stringSlice reads as "strings" there
func (v *columnsValue) Type() string { return "stringSlice" }

func (v *columnsValue) Set(value string) error {
	for _, entry := range strings.Split(value, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			v.entries = append(v.entries, entry)
		}
	}

	order, err := columnOrder(v.all, v.entries)
	if err != nil {
		return err
	}

	v.order = order

	return nil
}

// filterValue is the --filter flag. Unlike a pflag string slice it never splits on commas, which belong to the value as often as not
type filterValue struct {
	columns []Column
	exprs   []string
	filters []rowFilter
}

func (v *filterValue) String() string { return strings.Join(v.exprs, ",") }
func (v *filterValue) Type() string   { return "stringArray" }

func (v *filterValue) Set(value string) error {
	filter, err := parseFilter(v.columns, value)
	if err != nil {
		return err
	}

	v.exprs = append(v.exprs, value)
	v.filters = append(v.filters, filter)

	return nil
}

// slug lowercases a column name and joins its words with sep. With an empty sep it is what --columns and --filter match on, so "Boot Image", "boot-image" and "bootimage" are the same column
func slug(name, sep string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	return strings.Join(words, sep)
}

func columnIndex(columns []Column, name string) (int, error) {
	key := slug(name, "")

	for i, column := range columns {
		if slug(column.Name, "") == key {
			return i, nil
		}
	}

	names := make([]string, 0, len(columns))
	for _, column := range columns {
		names = append(names, slug(column.Name, "-"))
	}

	return -1, fmt.Errorf("unknown column %q, expected one of: %s", name, strings.Join(names, ", "))
}

func defaultOrder(columns []Column) []int {
	order := make([]int, 0, len(columns))

	for i, column := range columns {
		if !column.Hidden {
			order = append(order, i)
		}
	}

	return order
}

// columnOrder returns the indexes of the columns to show, in display order. A bare list replaces the defaults, a list of +column and -column edits them
func columnOrder(columns []Column, show []string) ([]int, error) {
	if len(show) == 0 {
		return defaultOrder(columns), nil
	}

	signed := 0
	for _, entry := range show {
		if strings.HasPrefix(entry, "+") || strings.HasPrefix(entry, "-") {
			signed++
		}
	}

	if signed != 0 && signed != len(show) {
		return nil, errors.New("give either a list of columns to show or a list of +column and -column changes to the defaults, not both")
	}

	var order []int

	if signed == 0 {
		for _, name := range show {
			i, err := columnIndex(columns, name)
			if err != nil {
				return nil, err
			}

			if !slices.Contains(order, i) {
				order = append(order, i)
			}
		}

		return order, nil
	}

	visible := make([]bool, len(columns))
	for _, i := range defaultOrder(columns) {
		visible[i] = true
	}

	for _, entry := range show {
		i, err := columnIndex(columns, entry[1:])
		if err != nil {
			return nil, err
		}

		visible[i] = entry[0] == '+'
	}

	// added columns keep their place in the definition rather than going to the end, so +ip lands beside the columns it belongs with
	for i := range columns {
		if visible[i] {
			order = append(order, i)
		}
	}

	if len(order) == 0 {
		return nil, errors.New("that removes every column, there would be nothing to show")
	}

	return order, nil
}

type rowFilter struct {
	column int
	negate bool
	match  func(string) bool
}

const filterSyntax = "expected COLUMN=VALUE, COLUMN!=VALUE, COLUMN=~REGEX or COLUMN!~REGEX"

func parseFilter(columns []Column, expr string) (rowFilter, error) {
	i := strings.IndexAny(expr, "=!")
	if i < 0 {
		if _, err := columnIndex(columns, expr); err == nil {
			return rowFilter{}, fmt.Errorf("%s. --filter picks rows, to hide a column use --columns -%s", filterSyntax, slug(expr, "-"))
		}

		return rowFilter{}, errors.New(filterSyntax)
	}

	name, rest := strings.TrimSpace(expr[:i]), expr[i:]

	var op string
	for _, candidate := range []string{"!=", "!~", "=~", "="} {
		if strings.HasPrefix(rest, candidate) {
			op = candidate
			break
		}
	}

	if op == "" || name == "" {
		return rowFilter{}, errors.New(filterSyntax)
	}

	column, err := columnIndex(columns, name)
	if err != nil {
		return rowFilter{}, err
	}

	value := strings.TrimSpace(rest[len(op):])
	filter := rowFilter{column: column, negate: op[0] == '!'}

	switch {
	case op == "=~" || op == "!~":
		re, err := regexp.Compile("(?i)" + value)
		if err != nil {
			return rowFilter{}, err
		}

		filter.match = re.MatchString
	// filters run before the placeholder is filled in, so the dash the table shows has to be matched as the empty cell it stands for
	case value == "" || value == placeholder:
		filter.match = func(line string) bool { return line == "" || line == placeholder }
	default:
		filter.match = func(line string) bool { return strings.EqualFold(line, value) }
	}

	return filter, nil
}

// accepts tests each line of the cell with its color codes stripped, so a node matches whichever interface holds the IP. The negated operators accept only when no line matches
func (f rowFilter) accepts(cell string) bool {
	matched := false

	for _, line := range strings.Split(ansi.Strip(cell), "\n") {
		if f.match(line) {
			matched = true
			break
		}
	}

	return matched != f.negate
}

// Table renders the output of a list command, sizing the columns to the terminal when stdout is a tty
type Table struct {
	columns []Column
	// order holds the indexes into columns of the columns that are shown, in display order
	order   []int
	filters []rowFilter
	rows    [][]string
	// appended counts every row offered to AppendRow, including the ones the filters dropped
	appended int
	options  TableOptions
	empty    string
}

// NewTable builds a table from the full column list, showing the columns that are not hidden
func NewTable(columns []Column) *Table {
	return &Table{columns: columns, order: defaultOrder(columns)}
}

// Options applies the display flags of a list command
func (t *Table) Options(options TableOptions) *Table {
	t.options = options

	return t
}

// Empty sets the string a cell with no value falls back to. It is substituted before the columns are measured, so a column that is empty all the way down is still sized and kept readable rather than collapsing
func (t *Table) Empty(value string) *Table {
	t.empty = value

	return t
}

// fillEmpty substitutes the placeholder into the cells that have no value
func (t *Table) fillEmpty() {
	if t.empty == "" {
		return
	}

	for _, row := range t.rows {
		for i, cell := range row {
			if cell == "" {
				row[i] = t.empty
			}
		}
	}
}

// AppendRow adds a row to the table unless a filter rejects it. Cells line up with the full column list passed to NewTable, so the filters see the hidden columns too, and only the shown ones are kept. A cell without a column is dropped, since the table can only size the columns it was told about and lipgloss would draw the surplus as an unnamed column past the right edge
func (t *Table) AppendRow(cells ...string) {
	t.appended++

	for _, filter := range t.filters {
		cell := ""
		if filter.column < len(cells) {
			cell = cells[filter.column]
		}

		if !filter.accepts(cell) {
			return
		}
	}

	row := make([]string, 0, len(t.order))

	for _, i := range t.order {
		cell := ""
		if i < len(cells) {
			cell = cells[i]
		}

		row = append(row, cell)
	}

	t.rows = append(t.rows, row)
}

// visible returns the columns that are actually rendered, the index into it is what the table hands to StyleFunc
func (t *Table) visible() []Column {
	columns := make([]Column, 0, len(t.order))

	for _, i := range t.order {
		columns = append(columns, t.columns[i])
	}

	return columns
}

// ColumnCompletion completes the --columns flag of a list command with the names of its columns, leaving out the ones already given.
//
// --columns is a string slice, so the shell hands over the whole comma separated word and matches what comes back against all of it. Every suggestion has to carry the values already typed, otherwise nothing matches from the first comma on
func ColumnCompletion(columns []Column) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		var prefix string
		if i := strings.LastIndex(toComplete, ","); i >= 0 {
			prefix = toComplete[:i+1]
		}

		var sign string
		if current := toComplete[len(prefix):]; strings.HasPrefix(current, "+") || strings.HasPrefix(current, "-") {
			sign = current[:1]
		}

		chosen := []string{}
		for _, entry := range strings.Split(prefix, ",") {
			chosen = append(chosen, slug(entry, ""))
		}

		names := make([]string, 0, len(columns))
		for _, column := range columns {
			if slices.Contains(chosen, slug(column.Name, "")) {
				continue
			}

			names = append(names, prefix+sign+slug(column.Name, "-"))
		}

		return names, cobra.ShellCompDirectiveNoFileComp
	}
}

// FilterCompletion completes the --filter flag of a list command with its column names, leaving the cursor after the = for the value
func FilterCompletion(columns []Column) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		names := make([]string, 0, len(columns))
		for _, column := range columns {
			names = append(names, slug(column.Name, "-")+"=")
		}

		return names, cobra.ShellCompDirectiveNoFileComp | cobra.ShellCompDirectiveNoSpace
	}
}

// naturalWidths returns the width of the widest cell of each visible column, the header included
func (t *Table) naturalWidths(columns []Column) []int {
	widths := make([]int, len(columns))

	for i, column := range columns {
		widths[i] = lipgloss.Width(column.Name)
	}

	for _, row := range t.rows {
		for i, cell := range row {
			if i < len(widths) {
				widths[i] = max(widths[i], lipgloss.Width(cell))
			}
		}
	}

	return widths
}

// floor is the width a column is never squeezed below, padding included
func floor(column Column) int {
	return max(column.MinWidth, columnPadding+1)
}

// distribute returns the width of each column, padding included. Every column starts at the width its content wants and the widest one gives a cell back until the table fits, which levels the squeezed columns off at a common width and leaves the ones already narrower than that untouched.
//
// lipgloss does this by shrinking whichever column sits furthest above its own median cell instead, so a column that is empty in most rows and long in one gets flattened while a uniformly wide column keeps its space.
func (t *Table) distribute(columns []Column, width int) []int {
	natural := t.naturalWidths(columns)

	widths := make([]int, len(columns))
	total := 0

	for i, column := range columns {
		widths[i] = natural[i] + columnPadding
		if column.Width > 0 {
			widths[i] = column.Width
		}

		total += widths[i]
	}

	if width <= 0 {
		return widths
	}

	available := width
	if !t.options.NoBorder {
		available -= borderCells(len(columns))
	}

	for total > available {
		widest, index := 0, -1

		for i, column := range columns {
			// a column given an explicit width keeps it, the rest of the table absorbs the squeeze
			if column.Width > 0 || widths[i] <= floor(column) {
				continue
			}

			if widths[i] > widest {
				widest, index = widths[i], i
			}
		}

		// everything left is at its floor, the table cannot get any narrower
		if index < 0 {
			break
		}

		widths[index]--
		total--
	}

	return widths
}

func (t *Table) build(columns []Column) *table.Table {
	headers := make([]string, 0, len(columns))
	for _, column := range columns {
		headers = append(headers, column.Name)
	}

	return table.New().
		Headers(headers...).
		Rows(t.rows...).
		Border(tableBorder).
		BorderRow(false).
		StyleFunc(func(row, col int) lipgloss.Style {
			style := lipgloss.NewStyle().Padding(0, 1)

			if col < len(columns) && columns[col].Width > 0 {
				style = style.Width(columns[col].Width)
			}

			if row == table.HeaderRow {
				return style.Bold(true)
			}

			return style
		})
}

// multiline reports whether any cell spans more than one line, which is when a rule between the rows earns the line it costs
func (t *Table) multiline() bool {
	for _, row := range t.rows {
		for _, cell := range row {
			if strings.Contains(cell, "\n") {
				return true
			}
		}
	}

	return false
}

// borderCells is what the border costs a row: the two outer edges plus a separator between each pair of columns
func borderCells(columns int) int {
	return columns + 1
}

// finish wraps the cells to the widths distribute settled on, so that long paths break on their separators instead of mid-name, then draws the table with the borders the command asked for. lipgloss hardcodes an empty breakpoint set, so wrapping the cells ourselves is the only way in
func (t *Table) finish(columns []Column, widths []int) string {
	// t.rows already holds only the shown cells, so this skips AppendRow
	wrapped := &Table{columns: t.columns, options: t.options, rows: make([][]string, 0, len(t.rows))}

	for _, row := range t.rows {
		cells := make([]string, len(row))

		for i, cell := range row {
			if i < len(widths) && widths[i] > columnPadding {
				cell = ansi.Wrap(cell, widths[i]-columnPadding, breakpoints)
			}

			cells[i] = cell
		}

		wrapped.rows = append(wrapped.rows, cells)
	}

	sized := make([]Column, len(columns))
	copy(sized, columns)

	for i := range sized {
		sized[i].Width = widths[i]
	}

	final := wrapped.build(sized)

	switch {
	case t.options.NoBorder:
		final = final.BorderTop(false).BorderBottom(false).BorderLeft(false).BorderRight(false).BorderColumn(false).BorderHeader(false).BorderRow(false)
	case t.options.BorderRows || wrapped.multiline():
		final = final.BorderRow(true)
	}

	return final.Render()
}

// Format is the output format the table was built for, table unless --format says otherwise
func (t *Table) Format() string {
	if t.options.Format == "" {
		return "table"
	}

	return t.options.Format
}

// strippedRows returns the rows with their color codes stripped, the values a script reads rather than what a terminal draws
func (t *Table) strippedRows() [][]string {
	rows := make([][]string, 0, len(t.rows))

	for _, row := range t.rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = ansi.Strip(cell)
		}

		rows = append(rows, cells)
	}

	return rows
}

// oneLine joins the lines of a multi line cell with a semicolon, so that a row of the flat formats stays on one line for grep
func oneLine(cell string) string {
	return strings.ReplaceAll(cell, "\n", ";")
}

func (t *Table) headers() []string {
	headers := make([]string, 0, len(t.order))
	for _, column := range t.visible() {
		headers = append(headers, column.Name)
	}

	return headers
}

func (t *Table) renderCSV() string {
	var b strings.Builder
	w := csv.NewWriter(&b)

	if !t.options.NoHeaders {
		w.Write(t.headers())
	}

	for _, row := range t.strippedRows() {
		for i, cell := range row {
			row[i] = oneLine(cell)
		}

		w.Write(row)
	}

	w.Flush()

	return strings.TrimSuffix(b.String(), "\n")
}

// renderTSV joins the cells with tabs and quotes nothing, so a tab inside a value becomes a space or it would split the field for cut and awk
func (t *Table) renderTSV() string {
	lines := []string{}

	if !t.options.NoHeaders {
		lines = append(lines, strings.Join(t.headers(), "\t"))
	}

	for _, row := range t.strippedRows() {
		for i, cell := range row {
			row[i] = strings.ReplaceAll(oneLine(cell), "\t", " ")
		}

		lines = append(lines, strings.Join(row, "\t"))
	}

	return strings.Join(lines, "\n")
}

// plainGap is the space between the columns of plain output
const plainGap = "   "

// renderPlain lines the columns up with spaces, one row per line and no wrapping. The cells keep their colors, so widths are measured with lipgloss.Width rather than text/tabwriter, which counts the escape codes as text
func (t *Table) renderPlain() string {
	rows := [][]string{}

	if !t.options.NoHeaders {
		headers := t.headers()
		for i, header := range headers {
			headers[i] = strings.ToUpper(header)
		}

		rows = append(rows, headers)
	}

	for _, row := range t.rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = oneLine(cell)
		}

		rows = append(rows, cells)
	}

	widths := make([]int, len(t.order))
	for _, row := range rows {
		for i, cell := range row {
			widths[i] = max(widths[i], lipgloss.Width(cell))
		}
	}

	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		var b strings.Builder

		for i, cell := range row {
			b.WriteString(cell)

			// no padding after the last column, it would only leave trailing spaces
			if i < len(row)-1 {
				b.WriteString(strings.Repeat(" ", widths[i]-lipgloss.Width(cell)))
				b.WriteString(plainGap)
			}
		}

		lines = append(lines, b.String())
	}

	return strings.Join(lines, "\n")
}

// renderJSON writes an array with an object per row, keyed by the snake case column name so jq can address it as .boot_image. Every value is a string, a multi line cell keeps its newlines, so a field has the same type whether a node has one interface or three
func (t *Table) renderJSON() string {
	columns := t.visible()
	rows := make([]map[string]string, 0, len(t.rows))

	for _, row := range t.strippedRows() {
		object := make(map[string]string, len(row))
		for i, cell := range row {
			object[slug(columns[i].Name, "_")] = cell
		}

		rows = append(rows, object)
	}

	var b strings.Builder

	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	// a message reading <none> stays readable rather than turning into \u003cnone\u003e
	enc.SetEscapeHTML(false)
	enc.Encode(rows)

	return strings.TrimSuffix(b.String(), "\n")
}

// Render returns the table, wrapped to the terminal width only when it would otherwise overflow. Piped output is never constrained since term.GetSize fails on anything that isn't a tty
func (t *Table) Render() string {
	switch t.Format() {
	case "plain":
		// the placeholder keeps a column that is empty in some rows from shifting the fields awk counts
		t.fillEmpty()

		return t.renderPlain()
	case "csv":
		return t.renderCSV()
	case "tsv":
		return t.renderTSV()
	case "json":
		return t.renderJSON()
	}

	// an explicit width is honoured whether or not stdout is a terminal
	if t.options.Width > 0 {
		return t.render(t.options.Width)
	}

	// --no-wrap asks for the natural widths, which is what a width of zero means here
	if t.options.NoWrap {
		return t.render(0)
	}

	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width = 0
	}

	return t.render(width)
}

// render lays out the table within width, a width of zero or less leaves the columns at their natural size
func (t *Table) render(width int) string {
	// ahead of every measurement, an empty cell and its placeholder are not the same width
	t.fillEmpty()

	columns := t.visible()

	return t.finish(columns, t.distribute(columns, width))
}

// Print writes the table to stdout, downsampling the colors to what the terminal supports. When --filter is in use, a count goes to stderr so a short table is not mistaken for the whole result
func (t *Table) Print() {
	// csv and tsv with no headers and no rows render nothing, and a lone newline would count as a line for wc -l
	if out := t.Render(); out != "" {
		lipgloss.Println(out)
	}

	if len(t.filters) > 0 {
		fmt.Fprintf(os.Stderr, "%d of %d rows matched\n", len(t.rows), t.appended)
	}
}
