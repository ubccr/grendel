// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package shared

import (
	"encoding/json"
	"io"
	"maps"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"
)

var testColumns = []Column{
	{Name: "Name"},
	{Name: "Kernel"},
	{Name: "Command Line"},
	{Name: "Verify"},
}

func newTestTable() *Table {
	t := NewTable(testColumns)
	t.AppendRow("rocky9", "/var/lib/grendel/images/rocky9/vmlinuz-5.14.0-503.el9.x86_64", "console=ttyS0,115200 root=live:http://10.0.0.1/rocky9.squashfs", "true")
	t.AppendRow("rocky10", "/var/lib/grendel/images/rocky10/vmlinuz-6.12.0-55.el10.x86_64", "console=ttyS0,115200 root=live:http://10.0.0.1/rocky10.squashfs", "true")

	return t
}

func TestTableRenderUnconstrained(t *testing.T) {
	out := newTestTable().render(0)

	if lipgloss.Width(out) <= 100 {
		t.Errorf("expected the natural table to be wider than 100 columns, got %d", lipgloss.Width(out))
	}

	for _, want := range []string{"Name", "Kernel", "Command Line", "Verify", "rocky9", "rocky10"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in output:\n%s", want, out)
		}
	}
}

func TestTableRenderFitsWidth(t *testing.T) {
	for _, width := range []int{30, 40, 60, 80, 100, 120} {
		out := newTestTable().render(width)

		if got := lipgloss.Width(out); got > width {
			t.Errorf("render(%d) produced a table %d columns wide:\n%s", width, got, out)
		}

		for _, line := range strings.Split(out, "\n") {
			if got := lipgloss.Width(line); got > width {
				t.Errorf("render(%d) produced a line %d columns wide: %q", width, got, line)
			}
		}
	}
}

func TestTableKeepsNarrowHeaders(t *testing.T) {
	// Verify is no wider than its own header, so shrinking it can only truncate the header. Kernel and Command Line have room to give and should absorb the squeeze instead
	out := newTestTable().render(80)

	if !strings.Contains(out, "Verify") {
		t.Errorf("expected the Verify header to survive at 80 columns:\n%s", out)
	}

	if !strings.Contains(out, "Name") {
		t.Errorf("expected the Name header to survive at 80 columns:\n%s", out)
	}
}

func TestTableWrapsOnPathSeparators(t *testing.T) {
	// 20 wide leaves 18 for the content, so the path only fits by wrapping
	tbl := NewTable([]Column{{Name: "Kernel", Width: 20}})
	tbl.AppendRow("/var/lib/grendel/images/rocky9/vmlinuz")

	out := tbl.render(0)

	if !strings.Contains(out, "/var/lib/grendel/") {
		t.Errorf("expected the path to break after a separator:\n%s", out)
	}

	// what lipgloss does on its own, it only ever breaks on whitespace and hyphens
	if strings.Contains(out, "/var/lib/grendel/i") {
		t.Errorf("expected no break in the middle of a path element:\n%s", out)
	}
}

func TestTableRenderSkipsFittingWideTerminal(t *testing.T) {
	natural := newTestTable().render(0)

	// a terminal wider than the table must not stretch it to fill the width
	if out := newTestTable().render(500); out != natural {
		t.Errorf("expected the natural table for a 500 column terminal, got:\n%s", out)
	}
}

// cellWidths returns the rendered width of each column, padding included
func cellWidths(t *testing.T, out string) []int {
	t.Helper()

	border, _, _ := strings.Cut(out, "\n")
	border = strings.TrimPrefix(border, tableBorder.TopLeft)
	border = strings.TrimSuffix(border, tableBorder.TopRight)

	widths := []int{}
	for _, segment := range strings.Split(border, tableBorder.MiddleTop) {
		widths = append(widths, lipgloss.Width(segment))
	}

	return widths
}

func TestTableMinWidth(t *testing.T) {
	columns := []Column{{Name: "Name"}, {Name: "Kernel"}, {Name: "Command Line", MinWidth: 24}}

	tbl := NewTable(columns)
	tbl.AppendRow("rocky9", "/var/lib/grendel/images/rocky9/vmlinuz-5.14.0-503.el9.x86_64", "console=ttyS0,115200 root=live:http://10.0.0.1/rocky9.squashfs")
	tbl.AppendRow("rocky10", "/var/lib/grendel/images/rocky10/vmlinuz-6.12.0-55.el10.x86_64", "console=ttyS0,115200")

	for _, width := range []int{60, 80, 100} {
		out := tbl.render(width)

		widths := cellWidths(t, out)
		if len(widths) != len(columns) {
			t.Fatalf("render(%d): measured %d columns, want %d:\n%s", width, len(widths), len(columns), out)
		}

		if widths[2] < 24 {
			t.Errorf("render(%d): Command Line is %d wide, want at least 24:\n%s", width, widths[2], out)
		}

		if lipgloss.Width(out) > width {
			t.Errorf("render(%d): table is %d wide:\n%s", width, lipgloss.Width(out), out)
		}
	}
}

func TestTableMinWidthIsAFloor(t *testing.T) {
	// 30 columns is not enough for any of this, so everything is pushed down to what it is allowed to give
	columns := []Column{{Name: "Name"}, {Name: "Kernel"}, {Name: "Command Line"}, {Name: "Verify", MinWidth: 8}}

	tbl := NewTable(columns)
	tbl.AppendRow("rocky9", "/var/lib/grendel/images/rocky9/vmlinuz-5.14.0-503.el9.x86_64", "console=ttyS0,115200 root=live:http://10.0.0.1/rocky9.squashfs", "true")

	out := tbl.render(30)

	widths := cellWidths(t, out)
	if len(widths) != len(columns) {
		t.Fatalf("measured %d columns, want %d:\n%s", len(widths), len(columns), out)
	}

	if widths[3] != 8 {
		t.Errorf("Verify is %d wide, want its minimum of 8:\n%s", widths[3], out)
	}

	// the columns without a minimum went below it, so the minimum is what held Verify up
	if widths[1] >= widths[3] {
		t.Errorf("expected Kernel to give up more width than the column with a minimum, got %d vs %d:\n%s", widths[1], widths[3], out)
	}
}

func TestTableDistributesEvenly(t *testing.T) {
	// Initrd is empty in every row but one. lipgloss sizes on the median cell, which flattens a column like this while a uniformly wide one keeps its space
	columns := []Column{{Name: "Name"}, {Name: "Kernel"}, {Name: "Initrd"}}

	tbl := NewTable(columns).Empty("-")
	tbl.AppendRow("rocky9", "/var/lib/grendel/images/rocky9/vmlinuz-5.14.0-503.el9.x86_64", "")
	tbl.AppendRow("rocky10", "/var/lib/grendel/images/rocky10/vmlinuz-6.12.0-55.el10.x86_64", "/var/lib/grendel/images/rocky10/initramfs.img, /var/lib/grendel/images/rocky10/microcode.img")
	tbl.AppendRow("alma9", "/var/lib/grendel/images/alma9/vmlinuz-5.14.0-503.el9.x86_64", "")

	out := tbl.render(100)

	widths := cellWidths(t, out)
	if len(widths) != len(columns) {
		t.Fatalf("measured %d columns, want %d:\n%s", len(widths), len(columns), out)
	}

	// both are squeezed, so they should land within a cell of each other rather than one keeping five times the other
	if diff := widths[1] - widths[2]; diff > 1 || diff < -1 {
		t.Errorf("Kernel is %d wide and Initrd %d, want them level:\n%s", widths[1], widths[2], out)
	}
}

func TestTableNoWrap(t *testing.T) {
	natural := newTestTable().render(0)

	tbl := newTestTable().Options(TableOptions{NoWrap: true})

	// Render is what reads the option, render(width) is the fitting path it bypasses
	if out := tbl.Render(); out != natural {
		t.Errorf("expected --no-wrap to keep the natural widths:\n%s", out)
	}
}

func TestTableOptionWidth(t *testing.T) {
	// Render, not render, so this covers the option plumbing. Stdout is not a terminal under go test, which is exactly the case an explicit width has to survive
	for _, width := range []int{40, 60, 80} {
		out := newTestTable().Options(TableOptions{Width: width}).Render()

		if got := lipgloss.Width(out); got > width {
			t.Errorf("--width %d produced a table %d wide:\n%s", width, got, out)
		}

		for _, line := range strings.Split(out, "\n") {
			if got := lipgloss.Width(line); got > width {
				t.Errorf("--width %d produced a line %d wide: %q", width, got, line)
			}
		}
	}
}

func TestTableOptionWidthBeatsNoWrap(t *testing.T) {
	out := newTestTable().Options(TableOptions{Width: 60, NoWrap: true}).Render()

	if got := lipgloss.Width(out); got > 60 {
		t.Errorf("expected --width to win over --no-wrap, got a table %d wide:\n%s", got, out)
	}
}

func TestTableOptionWidthWithNoBorder(t *testing.T) {
	out := newTestTable().Options(TableOptions{Width: 80, NoBorder: true}).Render()

	if got := lipgloss.Width(out); got > 80 {
		t.Errorf("borderless table is %d wide, want at most 80:\n%s", got, out)
	}

	if got := lipgloss.Width(out); got < 80-columnPadding {
		t.Errorf("borderless table is only %d wide, want it to use the full 80:\n%s", got, out)
	}
}

func TestTableNoBorder(t *testing.T) {
	out := newTestTable().Options(TableOptions{NoBorder: true}).render(80)

	if strings.Contains(out, tableBorder.Left) || strings.Contains(out, tableBorder.TopLeft) {
		t.Errorf("expected no border runes in the output:\n%s", out)
	}

	if got := lipgloss.Width(out); got > 80 {
		t.Errorf("borderless table is %d wide, want at most 80:\n%s", got, out)
	}

	// the cells the border would have taken are spent on content instead
	if got := lipgloss.Width(out); got < 80-columnPadding {
		t.Errorf("borderless table is only %d wide, want it to use the full 80:\n%s", got, out)
	}

	for _, want := range []string{"Name", "Kernel", "rocky9", "rocky10"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in output:\n%s", want, out)
		}
	}
}

// rules counts the horizontal rules in a rendered table
func rules(out string) int {
	count := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, tableBorder.TopLeft) {
			count++
		}
	}

	return count
}

func TestTableBorderRowsFollowWrapping(t *testing.T) {
	// nothing wraps at its natural width, so the rows are single lines and need no rules: top, under the header, bottom
	natural := newTestTable().render(0)
	if got := rules(natural); got != 3 {
		t.Errorf("expected 3 rules in an unwrapped table, got %d:\n%s", got, natural)
	}

	// squeezed to 80 the rows span several lines each, so a rule goes between them
	wrapped := newTestTable().render(80)
	if got := rules(wrapped); got != 4 {
		t.Errorf("expected 4 rules once the rows wrap, got %d:\n%s", got, wrapped)
	}
}

func TestTableBorderRowsAlways(t *testing.T) {
	ruled := newTestTable().Options(TableOptions{BorderRows: true}).render(0)

	if got := rules(ruled); got != 4 {
		t.Errorf("expected --border-rows to add a rule to an unwrapped table, got %d:\n%s", got, ruled)
	}
}

func TestTableBorderRowsWidth(t *testing.T) {
	ruled := newTestTable().Options(TableOptions{BorderRows: true}).render(80)

	if got := lipgloss.Width(ruled); got > 80 {
		t.Errorf("table is %d wide, want at most 80:\n%s", got, ruled)
	}
}

// rowCells returns the trimmed cells of the first rendered row containing marker
func rowCells(t *testing.T, out, marker string) []string {
	t.Helper()

	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, marker) {
			continue
		}

		parts := strings.Split(line, tableBorder.Left)
		if len(parts) < 3 {
			t.Fatalf("row %q has no cells:\n%s", marker, out)
		}

		cells := make([]string, 0, len(parts)-2)
		for _, part := range parts[1 : len(parts)-1] {
			cells = append(cells, strings.TrimSpace(part))
		}

		return cells
	}

	t.Fatalf("no row containing %q:\n%s", marker, out)

	return nil
}

func TestTableEmpty(t *testing.T) {
	columns := []Column{{Name: "Name"}, {Name: "Kernel"}, {Name: "Live Image"}}

	tbl := NewTable(columns).Empty("-")
	tbl.AppendRow("rocky9", "/var/lib/grendel/images/rocky9/vmlinuz-5.14.0-503.el9.x86_64", "")
	tbl.AppendRow("rocky10", "/var/lib/grendel/images/rocky10/vmlinuz-6.12.0-55.el10.x86_64", "")

	out := tbl.render(0)

	if got := rowCells(t, out, "rocky9")[2]; got != "-" {
		t.Errorf("empty cell rendered as %q, want the placeholder:\n%s", got, out)
	}

	// substituting before the measuring keeps a column that is empty all the way down from collapsing
	widths := cellWidths(t, out)
	if len(widths) != len(columns) {
		t.Fatalf("measured %d columns, want %d:\n%s", len(widths), len(columns), out)
	}

	if want := lipgloss.Width("Live Image") + columnPadding; widths[2] != want {
		t.Errorf("empty column is %d wide, want %d:\n%s", widths[2], want, out)
	}

	if !strings.Contains(out, "Live Image") {
		t.Errorf("expected the empty column to keep its header:\n%s", out)
	}
}

func TestTableEmptyUnset(t *testing.T) {
	tbl := NewTable([]Column{{Name: "Name"}, {Name: "Live Image"}})
	tbl.AppendRow("rocky9", "")

	// without a placeholder the cell stays empty
	out := tbl.render(0)
	if got := rowCells(t, out, "rocky9")[1]; got != "" {
		t.Errorf("cell rendered as %q, want it left empty:\n%s", got, out)
	}
}

func TestTableRenderNoRows(t *testing.T) {
	out := NewTable(testColumns).render(80)

	for _, want := range []string{"Name", "Kernel", "Command Line", "Verify"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in the header only output:\n%s", want, out)
		}
	}
}

// headers returns the header cells of a rendered table
func headers(t *testing.T, out string) []string {
	t.Helper()

	cells := rowCells(t, out, "Name")
	for i, cell := range cells {
		cells[i] = ansi.Strip(cell)
	}

	return cells
}

// parseTableFlags registers the table flags on a fresh command and parses args the way cobra would
func parseTableFlags(columns []Column, args ...string) (*TableFlags, error) {
	command := &cobra.Command{Use: "list"}
	flags := RegisterTableFlags(command, columns)

	return flags, command.ParseFlags(args)
}

func parseTable(t *testing.T, columns []Column, args ...string) *Table {
	t.Helper()

	flags, err := parseTableFlags(columns, args...)
	if err != nil {
		t.Fatalf("%q: %v", args, err)
	}

	return flags.Table()
}

func TestColumnOrder(t *testing.T) {
	columns := []Column{{Name: "Name"}, {Name: "Boot Image"}, {Name: "IP", Hidden: true}, {Name: "Tags"}}

	for _, tc := range []struct {
		args []string
		want []string
	}{
		{nil, []string{"Name", "Boot Image", "Tags"}},
		{[]string{"--columns=tags,Name"}, []string{"Tags", "Name"}},
		{[]string{"--columns=Name,ip"}, []string{"Name", "IP"}},
		// added columns keep their defined place rather than going last
		{[]string{"--columns=+ip"}, []string{"Name", "Boot Image", "IP", "Tags"}},
		{[]string{"--columns=-tags,-boot_image"}, []string{"Name"}},
		{[]string{"--columns=+IP,-Boot Image"}, []string{"Name", "IP", "Tags"}},
		{[]string{"--columns=+ip, -tags"}, []string{"Name", "Boot Image", "IP"}},
		{[]string{"--columns=Name,name"}, []string{"Name"}},
		{[]string{"--columns", "name", "--columns", "tags"}, []string{"Name", "Tags"}},
	} {
		tbl := parseTable(t, columns, tc.args...)
		tbl.AppendRow("cpn-01", "rocky9", "10.0.0.1", "gpu")

		if got := headers(t, tbl.render(0)); !slices.Equal(got, tc.want) {
			t.Errorf("%q shows %q, want %q", tc.args, got, tc.want)
		}
	}
}

func TestColumnOrderErrors(t *testing.T) {
	for _, arg := range []string{
		"--columns=Name,+Verify",
		"--columns=nope",
		"--columns=+nope",
		"--columns=-name,-kernel,-command-line,-verify",
	} {
		if _, err := parseTableFlags(testColumns, arg); err == nil {
			t.Errorf("%s: expected an error", arg)
		}
	}
}

// filterRows returns the names of the rows that survive the filters
func filterRows(t *testing.T, filters ...string) []string {
	t.Helper()

	columns := []Column{{Name: "Name"}, {Name: "State"}, {Name: "IP", Hidden: true}, {Name: "Tags"}}

	args := []string{}
	for _, filter := range filters {
		args = append(args, "--filter", filter)
	}

	tbl := parseTable(t, columns, args...)
	tbl.AppendRow("cpn-01", "\x1b[92msuccess\x1b[0m", "10.0.0.1\n10.1.0.1", "gpu")
	tbl.AppendRow("cpn-02", "\x1b[91mfailed\x1b[0m", "10.0.0.2\n10.1.0.2", "")
	tbl.AppendRow("cpn-03", "\x1b[92msuccess\x1b[0m", "10.0.0.3", "gpu,ib")

	names := []string{}
	for _, row := range tbl.rows {
		names = append(names, row[0])
	}

	return names
}

func TestTableFilter(t *testing.T) {
	for _, tc := range []struct {
		filters []string
		want    []string
	}{
		{nil, []string{"cpn-01", "cpn-02", "cpn-03"}},
		// the color codes are not part of the value
		{[]string{"state=failed"}, []string{"cpn-02"}},
		{[]string{"State=FAILED"}, []string{"cpn-02"}},
		{[]string{"state!=failed"}, []string{"cpn-01", "cpn-03"}},
		// any line of a multi line cell matches, on a column that is not shown
		{[]string{"ip=10.1.0.2"}, []string{"cpn-02"}},
		{[]string{"ip!=10.1.0.2"}, []string{"cpn-01", "cpn-03"}},
		// = is exact, the dots are not wildcards
		{[]string{"ip=10.0.0"}, []string{}},
		{[]string{"ip=~^10\\.1\\."}, []string{"cpn-01", "cpn-02"}},
		{[]string{"ip!~^10\\.1\\."}, []string{"cpn-03"}},
		{[]string{"name=~01|03"}, []string{"cpn-01", "cpn-03"}},
		{[]string{"tags="}, []string{"cpn-02"}},
		// the dash the table shows in an empty cell matches it too
		{[]string{"tags=-"}, []string{"cpn-02"}},
		{[]string{"tags!=-"}, []string{"cpn-01", "cpn-03"}},
		{[]string{"name = cpn-01"}, []string{"cpn-01"}},
		{[]string{"name =~ 0[12]$"}, []string{"cpn-01", "cpn-02"}},
		{[]string{"tags=~gpu", "state=success"}, []string{"cpn-01", "cpn-03"}},
		{[]string{"tags=~gpu", "ip=~^10\\.1\\."}, []string{"cpn-01"}},
		// a comma belongs to the value, --filter is not split on it
		{[]string{"tags=gpu,ib"}, []string{"cpn-03"}},
	} {
		if got := filterRows(t, tc.filters...); !slices.Equal(got, tc.want) {
			t.Errorf("--filter %q kept %q, want %q", tc.filters, got, tc.want)
		}
	}
}

func TestTableFilterErrors(t *testing.T) {
	for _, tc := range []struct {
		filter string
		want   string
	}{
		{"Kernel", "--columns -kernel"},
		{"Command Line", "--columns -command-line"},
		{"nope", "expected COLUMN=VALUE"},
		{"nope=x", "unknown column"},
		{"=x", "expected COLUMN=VALUE"},
		{"kernel!x", "expected COLUMN=VALUE"},
		{"kernel=~(", "error parsing regexp"},
	} {
		_, err := parseTableFlags(testColumns, "--filter", tc.filter)
		if err == nil {
			t.Errorf("--filter %q: expected an error", tc.filter)
			continue
		}

		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("--filter %q: error %q does not mention %q", tc.filter, err, tc.want)
		}
	}
}

func TestTableFlagsRejectBeforeRunning(t *testing.T) {
	ran := false
	command := &cobra.Command{Use: "list", RunE: func(*cobra.Command, []string) error { ran = true; return nil }}
	RegisterTableFlags(command, testColumns)

	command.SetArgs([]string{"--filter", "Kernel"})
	command.SetOut(io.Discard)
	command.SetErr(io.Discard)

	if err := command.Execute(); err == nil {
		t.Error("expected a bad --filter to fail the command")
	}

	if ran {
		t.Error("expected a bad --filter to stop the command before it ran")
	}
}

func TestTableFixedWidthColumn(t *testing.T) {
	columns := []Column{{Name: "Name"}, {Name: "Kernel", Width: 20}, {Name: "Verify"}}

	tbl := NewTable(columns)
	tbl.AppendRow("rocky9", "/var/lib/grendel/images/rocky9/vmlinuz-5.14.0-503.el9.x86_64", "true")

	// the pinned column keeps its width whether the table is squeezed or not
	for _, width := range []int{0, 60} {
		out := tbl.render(width)

		found := false
		for _, line := range strings.Split(out, "\n") {
			cells := strings.Split(line, tableBorder.Left)
			if len(cells) < 4 {
				continue
			}
			if lipgloss.Width(cells[2]) != 20 {
				t.Errorf("render(%d): pinned column is %d wide, want 20:\n%s", width, lipgloss.Width(cells[2]), out)
			}
			found = true
		}

		if !found {
			t.Errorf("render(%d): no data rows found in output:\n%s", width, out)
		}
	}
}

func TestTableIgnoresSurplusCells(t *testing.T) {
	table := NewTable(testColumns)
	table.AppendRow("rocky9", "vmlinuz", "console=ttyS0", "true", "surplus")

	out := table.render(80)

	if got := lipgloss.Width(out); got > 80 {
		t.Errorf("a row with more cells than columns widened the table to %d:\n%s", got, out)
	}

	if cells := rowCells(t, out, "rocky9"); len(cells) != len(testColumns) {
		t.Errorf("expected %d cells, got %d %q:\n%s", len(testColumns), len(cells), cells, out)
	}

	if strings.Contains(out, "surplus") {
		t.Errorf("cell without a column was rendered:\n%s", out)
	}
}

func TestColumnCompletion(t *testing.T) {
	complete := ColumnCompletion(testColumns)

	for _, tc := range []struct {
		toComplete string
		want       []string
	}{
		{"", []string{"name", "kernel", "command-line", "verify"}},
		// the shell matches against the whole word, so the values already typed have to come back with every suggestion
		{"name,", []string{"name,kernel", "name,command-line", "name,verify"}},
		{"name,ker", []string{"name,kernel", "name,command-line", "name,verify"}},
		{"Name,Kernel,", []string{"Name,Kernel,command-line", "Name,Kernel,verify"}},
		{"+", []string{"+name", "+kernel", "+command-line", "+verify"}},
		{"-name,+ke", []string{"-name,+kernel", "-name,+command-line", "-name,+verify"}},
	} {
		got, directive := complete(nil, nil, tc.toComplete)

		if directive != cobra.ShellCompDirectiveNoFileComp {
			t.Errorf("complete(%q) directive = %v, want NoFileComp", tc.toComplete, directive)
		}

		if !slices.Equal(got, tc.want) {
			t.Errorf("complete(%q) = %q, want %q", tc.toComplete, got, tc.want)
		}
	}
}

func TestFilterCompletion(t *testing.T) {
	got, directive := FilterCompletion(testColumns)(nil, nil, "")

	if want := []string{"name=", "kernel=", "command-line=", "verify="}; !slices.Equal(got, want) {
		t.Errorf("completions = %q, want %q", got, want)
	}

	if directive&cobra.ShellCompDirectiveNoSpace == 0 {
		t.Error("expected no space after the =, the value follows it")
	}
}

func formatTable(t *testing.T, args ...string) *Table {
	t.Helper()

	columns := []Column{{Name: "Name"}, {Name: "State"}, {Name: "IP"}, {Name: "SHA-256", Hidden: true}, {Name: "Boot Image"}}

	tbl := parseTable(t, columns, args...)
	tbl.AppendRow("cpn-01", "\x1b[92msuccess\x1b[0m", "10.0.0.1/24\n10.1.0.1/16", "abc", "rocky9, <live>")
	tbl.AppendRow("cpn-02", "\x1b[91mfailed\x1b[0m", "10.0.0.2/24", "def", "")

	return tbl
}

func TestTableFormatCSV(t *testing.T) {
	want := "Name,State,IP,Boot Image\n" +
		"cpn-01,success,10.0.0.1/24;10.1.0.1/16,\"rocky9, <live>\"\n" +
		"cpn-02,failed,10.0.0.2/24,"

	if got := formatTable(t, "--format=csv").Render(); got != want {
		t.Errorf("csv output:\n%s\nwant:\n%s", got, want)
	}
}

func TestTableFormatJSON(t *testing.T) {
	got := formatTable(t, "--format=json").Render()

	var rows []map[string]string
	if err := json.Unmarshal([]byte(got), &rows); err != nil {
		t.Fatalf("json output does not parse: %v\n%s", err, got)
	}

	want := []map[string]string{
		{"name": "cpn-01", "state": "success", "ip": "10.0.0.1/24\n10.1.0.1/16", "boot_image": "rocky9, <live>"},
		{"name": "cpn-02", "state": "failed", "ip": "10.0.0.2/24", "boot_image": ""},
	}

	if !slices.EqualFunc(rows, want, maps.Equal) {
		t.Errorf("json rows = %q, want %q", rows, want)
	}

	if !strings.Contains(got, "<live>") {
		t.Errorf("expected <, > and & to be left unescaped:\n%s", got)
	}
}

func TestTableFormatJSONEmpty(t *testing.T) {
	if got := parseTable(t, testColumns, "--format=json").Render(); got != "[]" {
		t.Errorf("empty json output is %q, want []", got)
	}
}

func TestTableFormatUnknown(t *testing.T) {
	if _, err := parseTableFlags(testColumns, "--format=yaml"); err == nil {
		t.Error("expected an unknown format to be rejected")
	}
}

func TestSlug(t *testing.T) {
	for _, tc := range []struct {
		name, sep, want string
	}{
		{"Boot Image", "", "bootimage"},
		{"boot_image", "", "bootimage"},
		{"Boot Image", "-", "boot-image"},
		{"Boot Image", "_", "boot_image"},
		{"SHA-256", "_", "sha_256"},
		{" Set with ", "-", "set-with"},
	} {
		if got := slug(tc.name, tc.sep); got != tc.want {
			t.Errorf("slug(%q, %q) = %q, want %q", tc.name, tc.sep, got, tc.want)
		}
	}
}

func TestTableFormatTSV(t *testing.T) {
	tbl := formatTable(t, "--format=tsv")
	tbl.AppendRow("cpn-03", "ok", "10.0.0.3/24", "ghi", "has\ttab")

	want := "Name\tState\tIP\tBoot Image\n" +
		"cpn-01\tsuccess\t10.0.0.1/24;10.1.0.1/16\trocky9, <live>\n" +
		"cpn-02\tfailed\t10.0.0.2/24\t\n" +
		"cpn-03\tok\t10.0.0.3/24\thas tab"

	if got := tbl.Render(); got != want {
		t.Errorf("tsv output:\n%q\nwant:\n%q", got, want)
	}
}

func TestTableFormatPlain(t *testing.T) {
	want := "NAME     STATE     IP                        BOOT IMAGE\n" +
		"cpn-01   success   10.0.0.1/24;10.1.0.1/16   rocky9, <live>\n" +
		"cpn-02   failed    10.0.0.2/24               -"

	got := formatTable(t, "--format=plain").Render()

	// the colors stay for a terminal, the alignment is what is under test
	if stripped := ansi.Strip(got); stripped != want {
		t.Errorf("plain output:\n%s\nwant:\n%s", stripped, want)
	}

	if !strings.Contains(got, "\x1b[92msuccess") {
		t.Errorf("expected plain output to keep the cell colors:\n%q", got)
	}
}

func TestTableNoHeaders(t *testing.T) {
	for format, want := range map[string]string{
		"csv":   "cpn-01,success",
		"tsv":   "cpn-01\tsuccess",
		"plain": "cpn-01   success",
	} {
		got := ansi.Strip(formatTable(t, "--format="+format, "--no-headers").Render())

		if !strings.HasPrefix(got, want) {
			t.Errorf("--format %s --no-headers starts with %q, want the first row %q", format, strings.SplitN(got, "\n", 2)[0], want)
		}
	}
}

func TestTableNoHeadersNoRows(t *testing.T) {
	for _, format := range []string{"csv", "tsv", "plain"} {
		if got := parseTable(t, testColumns, "--format="+format, "--no-headers").Render(); got != "" {
			t.Errorf("--format %s --no-headers with no rows rendered %q, want nothing", format, got)
		}
	}
}
