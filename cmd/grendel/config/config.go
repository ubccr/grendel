// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/ubccr/grendel/cmd/grendel/apiclient"
	"github.com/ubccr/grendel/cmd/shared"
	"github.com/ubccr/grendel/pkg/client"
)

var (
	configCmd = &cobra.Command{
		Use:   "config",
		Short: "Server settings stored in the database",
	}

	listSection string
	listSource  string
	listPending bool
	listChanged bool
	listJSON    bool
	listTable   *shared.TableFlags
	listColumns = []shared.Column{
		{Name: "Key"},
		{Name: "Value"},
		{Name: "Source"},
		{Name: "State"},
	}
	listCmd = &cobra.Command{
		Use:   "list",
		Short: "List settings, their values and where each value comes from",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, args []string) error {
			res, err := apiclient.API.GETV1Settings(command.Context(), client.GETV1SettingsParams{})
			if err != nil {
				return apiclient.NewApiError(err)
			}

			matched, err := inSection(res, listSection)
			if err != nil {
				return err
			}
			var shown []client.ListingSectionsItemOptionsItem
			for _, o := range matched {
				if listSource != "" && o.Source.Value != listSource {
					continue
				}
				if listPending && !o.Pending.Value {
					continue
				}
				if listChanged && !isSet(o) {
					continue
				}
				shown = append(shown, o)
			}
			if listJSON {
				return shared.OutputJSON(shown)
			}

			t := listTable.Table()
			for _, o := range shown {
				t.AppendRow(o.Key.Value, displayValue(o), o.Source.Value, state(o))
			}
			t.Print()

			warnNotPersistent(res)
			return nil
		},
	}

	describeSection string
	describeTable   *shared.TableFlags
	describeColumns = []shared.Column{
		{Name: "Key"},
		{Name: "Summary"},
		{Name: "Help", MinWidth: 24},
		{Name: "Accepts"},
		{Name: "Default"},
		{Name: "Value"},
		{Name: "Source"},
		{Name: "Applies"},
		{Name: "State"},
		{Name: "Set with"},
	}
	describeCmd = &cobra.Command{
		Use:   "describe [key]...",
		Short: "Explain settings: what they do, what they accept and how they are set",
		Long:  "Explain settings: what they do, what they accept and how they are set. With no keys and no --section, every setting is described.",
		Example: `  grendel config describe dns.ttl events.retention
  grendel config describe --section provision.beacon`,
		RunE: func(command *cobra.Command, args []string) error {
			res, err := apiclient.API.GETV1Settings(command.Context(), client.GETV1SettingsParams{})
			if err != nil {
				return apiclient.NewApiError(err)
			}

			all := options(res)
			var shown []client.ListingSectionsItemOptionsItem
			seen := map[string]bool{}
			add := func(o client.ListingSectionsItemOptionsItem) {
				if !seen[o.Key.Value] {
					seen[o.Key.Value] = true
					shown = append(shown, o)
				}
			}

			var unknown []string
			for _, key := range args {
				i := slices.IndexFunc(all, func(o client.ListingSectionsItemOptionsItem) bool { return o.Key.Value == key })
				if i < 0 {
					unknown = append(unknown, key)
					continue
				}
				add(all[i])
			}
			if len(unknown) > 0 {
				return fmt.Errorf("unknown setting %s", strings.Join(unknown, ", "))
			}
			if describeSection != "" || len(args) == 0 {
				matched, err := inSection(res, describeSection)
				if err != nil {
					return err
				}
				for _, o := range matched {
					add(o)
				}
			}

			t := describeTable.Table()
			for _, o := range shown {
				t.AppendRow(describeRow(o, res.ConfigFile.Value)...)
			}
			t.Print()
			return nil
		},
	}

	getCmd = &cobra.Command{
		Use:   "get <key>",
		Short: "Print the value of a setting",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			res, err := apiclient.API.GETV1Settings(command.Context(), client.GETV1SettingsParams{})
			if err != nil {
				return apiclient.NewApiError(err)
			}
			for _, o := range options(res) {
				if o.Key.Value != args[0] {
					continue
				}
				if o.Secret.Value {
					return fmt.Errorf("%s is a secret and is never shown", args[0])
				}
				fmt.Println(apiclient.Text(o.Value))
				return nil
			}
			return fmt.Errorf("unknown setting %s", args[0])
		},
	}

	setCmd = &cobra.Command{
		Use:   "set <key> <value> | <key>=<value>...",
		Short: "Store settings in the database",
		Long:  "Store settings in the database. A list is written with commas or as JSON, and a map as JSON. Nothing is saved unless every value is valid.",
		Example: `  grendel config set dns.forward 1.1.1.1:53
  grendel config set dns.ttl=600 events.retention=720h
  grendel config set dhcp.dns_servers 10.0.0.2,10.0.0.3
  grendel config set dhcp.subnets.rack-f.gateway=10.17.41.254/23 dhcp.subnets.rack-f.mtu=9000
  grendel config set loggers.tftp off`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			set := client.PatchSettingsRequestSet{}
			// each setting is either key=value in one argument, or a key followed by its value
			for i := 0; i < len(args); i++ {
				key, value, ok := strings.Cut(args[i], "=")
				if !ok {
					if i+1 == len(args) {
						return fmt.Errorf("%s has no value", args[i])
					}
					value = args[i+1]
					i++
				}
				// sent as text, which the server reads the way it reads a flag or the environment
				set[key], _ = json.Marshal(value)
			}

			res, err := apiclient.API.PATCHV1Settings(command.Context(), &client.PatchSettingsRequest{
				Set: client.NewOptPatchSettingsRequestSet(set),
			}, client.PATCHV1SettingsParams{})
			if err != nil {
				return refusal(err)
			}

			for _, o := range options(res) {
				if _, changed := set[o.Key.Value]; !changed {
					continue
				}
				delete(set, o.Key.Value)
				if o.Pending.Value {
					fmt.Printf("%s saved, restart grendeld to apply (running with %s)\n", o.Key.Value, apiclient.Text(o.Running))
				} else {
					fmt.Printf("%s saved, applies now\n", o.Key.Value)
				}
			}
			// what is left named an entry of a setting rather than a setting, such as dhcp.subnets.rack-f.mtu
			for _, key := range slices.Sorted(maps.Keys(set)) {
				fmt.Printf("%s saved, applies now\n", key)
			}
			warnNotPersistent(res)
			return nil
		},
	}

	unsetCmd = &cobra.Command{
		Use:   "unset <key>...",
		Short: "Remove settings from the database, returning them to their default",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			res, err := apiclient.API.PATCHV1Settings(command.Context(), &client.PatchSettingsRequest{
				Unset: args,
			}, client.PATCHV1SettingsParams{})
			if err != nil {
				return refusal(err)
			}

			known := map[string]client.ListingSectionsItemOptionsItem{}
			for _, o := range options(res) {
				known[o.Key.Value] = o
			}
			for _, key := range args {
				if o, ok := known[key]; ok {
					fmt.Printf("%s removed, now %s (%s)\n", key, orEmpty(displayValue(o)), o.Source.Value)
				} else {
					fmt.Printf("%s removed\n", key)
				}
			}
			return nil
		},
	}
)

func init() {
	listTable = shared.RegisterTableFlags(listCmd, listColumns)
	listCmd.Flags().StringVar(&listSection, "section", "", "only this section or the settings under a key, such as dhcp or provision.beacon")
	listCmd.Flags().StringVar(&listSource, "source", "", "only settings whose value comes from: default, database, file, env or flag")
	listCmd.Flags().BoolVar(&listPending, "pending", false, "only settings waiting for a restart")
	listCmd.Flags().BoolVar(&listChanged, "changed", false, "only settings that are not at their default")
	listCmd.Flags().BoolVar(&listJSON, "json", false, "print everything known about each setting as JSON")

	describeTable = shared.RegisterTableFlags(describeCmd, describeColumns, "Set with")
	describeCmd.Flags().StringVar(&describeSection, "section", "", "also describe this section or the settings under a key, such as dhcp or provision.beacon")

	configCmd.AddCommand(listCmd, getCmd, describeCmd, setCmd, unsetCmd)
	shared.Root.AddCommand(configCmd)
}

func options(res *client.Listing) []client.ListingSectionsItemOptionsItem {
	var out []client.ListingSectionsItemOptionsItem
	for _, section := range res.Sections {
		out = append(out, section.Options...)
	}
	return out
}

// inSection returns the options of the section named, or failing that the options under it as a key prefix. An empty section returns every option.
func inSection(res *client.Listing, section string) ([]client.ListingSectionsItemOptionsItem, error) {
	var out []client.ListingSectionsItemOptionsItem
	var ids []string
	for _, s := range res.Sections {
		ids = append(ids, s.ID.Value)
		whole := section == "" || strings.EqualFold(s.ID.Value, section)
		for _, o := range s.Options {
			if whole || underKey(o.Key.Value, section) {
				out = append(out, o)
			}
		}
	}
	if section != "" && len(out) == 0 {
		return nil, fmt.Errorf("no section or setting matches %s, sections are: %s", section, strings.Join(ids, ", "))
	}
	return out, nil
}

// underKey matches whole dotted segments, so provision.beacon takes in provision.beacon.dir but not provision.beacon_x.
func underKey(key, prefix string) bool {
	prefix = strings.ToLower(strings.TrimSuffix(prefix, "."))
	return key == prefix || strings.HasPrefix(key, prefix+".")
}

func isSet(o client.ListingSectionsItemOptionsItem) bool {
	return o.Source.Value != "default" && o.Source.Value != "inherited"
}

// writable reports whether the database may hold the setting, which it may not for a secret or one only read from the config file
func writable(o client.ListingSectionsItemOptionsItem) bool {
	return !o.Secret.Value && !o.External.Value
}

func displayValue(o client.ListingSectionsItemOptionsItem) string {
	if o.Secret.Value {
		if isSet(o) {
			return "(set)"
		}
		return "(not set)"
	}
	return apiclient.Text(o.Value)
}

func state(o client.ListingSectionsItemOptionsItem) string {
	var states []string
	if !writable(o) {
		states = append(states, "set outside the database")
	}
	if o.Pending.Value {
		states = append(states, fmt.Sprintf("restart pending, running with %s", apiclient.Text(o.Running)))
	}
	if o.Shadowed.Value {
		states = append(states, fmt.Sprintf("database value %s is overridden", apiclient.Text(o.Stored)))
	}
	if len(o.FileKeys) > 0 {
		states = append(states, "from the config file: "+strings.Join(o.FileKeys, ", "))
	}
	if o.Source.Value == "inherited" {
		states = append(states, "follows "+o.InheritFrom.Value)
	}
	if o.Deprecated.Value != "" {
		states = append(states, "deprecated, "+o.Deprecated.Value)
	}
	return strings.Join(states, "; ")
}

// describeRow lines up with describeColumns
func describeRow(o client.ListingSectionsItemOptionsItem, configFile string) []string {
	help := o.Help.Value
	accepts := o.Kind.Value
	if len(o.Enum) > 0 {
		accepts = "one of " + strings.Join(o.Enum, ", ")
	}
	if o.Unit.Value != "" {
		accepts += ", in " + o.Unit.Value
	}
	for _, f := range o.Fields {
		accepts += fmt.Sprintf("\n%s (%s)", f.Name.Value, f.Kind.Value)
		help += fmt.Sprintf("\n%s: %s", f.Name.Value, f.Help.Value)
	}

	def := ""
	if !o.Secret.Value {
		def = apiclient.Text(o.Default)
	}
	applies := "when saved"
	if o.Apply.Value == "restart" {
		applies = "after restart"
	}

	var ways []string
	if writable(o) {
		ways = append(ways, "grendel config set "+o.Key.Value)
	}
	if o.Flag.Value != "" {
		ways = append(ways, "--"+o.Flag.Value)
	}
	if o.Env.Value != "" {
		ways = append(ways, o.Env.Value)
	}
	if configFile == "" {
		configFile = "grendel.toml"
	}
	ways = append(ways, configFile)

	return []string{o.Key.Value, o.Summary.Value, help, accepts, def, displayValue(o), o.Source.Value, applies, state(o), strings.Join(ways, "\n")}
}

func orEmpty(s string) string {
	if s == "" {
		return "(empty)"
	}
	return s
}

func warnNotPersistent(res *client.Listing) {
	if !res.Persistent.Value {
		fmt.Println("warning: grendeld is using an in-memory database, saved settings are lost when it stops")
	}
}

// refusal turns the per-setting reasons of a rejected change into one error
func refusal(apiError error) error {
	var t *client.HTTPErrorStatusCode
	if !errors.As(apiError, &t) || len(t.GetResponse().Errors.Value) == 0 {
		return apiclient.NewApiError(apiError)
	}

	reasons := make([]string, 0, len(t.GetResponse().Errors.Value))
	for _, item := range t.GetResponse().Errors.Value {
		reasons = append(reasons, fmt.Sprintf("  %s: %s", item.Name.Value, item.Reason.Value))
	}
	return fmt.Errorf("nothing was saved:\n%s", strings.Join(reasons, "\n"))
}
