// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package node

import (
	"cmp"
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"github.com/ubccr/grendel/cmd/grendel/apiclient"
	"github.com/ubccr/grendel/cmd/shared"
	"github.com/ubccr/grendel/pkg/client"
)

var (
	inventoryHost     string
	inventoryBMCHosts bool
	inventoryCmd      = &cobra.Command{
		Use:               "inventory [nodeset]...",
		Short:             "Print nodes as an Ansible inventory",
		Long:              "Print nodes as an Ansible inventory. See our docs for more information on how to configure it.",
		Args:              cobra.ArbitraryArgs,
		ValidArgsFunction: nodesetCompletion,
		RunE: func(command *cobra.Command, args []string) error {
			params := client.GETV1NodesFindParams{
				Nodeset: client.NewOptString(strings.Join(args, ",")),
				Tags:    client.NewOptString(strings.Join(tags, ",")),
			}
			res, err := apiclient.API.GETV1NodesFind(command.Context(), params)
			if err != nil {
				return apiclient.NewApiError(err)
			}

			inv := buildInventory(res, inventoryBMCHosts)
			for _, warning := range inv.warnings {
				log.Warn(warning)
			}

			if inventoryHost != "" {
				vars := inv.hostvars[inventoryHost]
				if vars == nil {
					vars = map[string]any{}
				}
				return shared.OutputJSON(vars)
			}

			return shared.OutputJSON(inv.document())
		},
	}

	invalidGroupChars = regexp.MustCompile(`[^A-Za-z0-9_]`)
)

func init() {
	// Ansible always passes --list, so it has to be accepted even though it changes nothing.
	inventoryCmd.Flags().Bool("list", false, "print the whole inventory (default)")
	inventoryCmd.Flags().StringVar(&inventoryHost, "host", "", "print the variables of one host")
	inventoryCmd.Flags().BoolVar(&inventoryBMCHosts, "bmc-hosts", false, "add each node's BMC as a host in the bmc group")

	nodeCmd.AddCommand(inventoryCmd)
}

type inventory struct {
	hostvars map[string]map[string]any
	groups   map[string][]string
	warnings []string
}

func buildInventory(nodes []client.Host, bmcHosts bool) *inventory {
	inv := &inventory{
		hostvars: map[string]map[string]any{},
		groups:   map[string][]string{},
	}
	bmcGroups := map[string][]string{}
	add := func(groups map[string][]string, group, host string) {
		groups[group] = append(groups[group], host)
	}

	// Nodes are named first so a BMC is never added under the name of a node later in the list.
	for _, node := range nodes {
		inv.hostvars[node.Name.Value] = nodeVars(node)
	}

	for _, node := range nodes {
		name := node.Name.Value
		for _, tag := range node.Tags.Value {
			add(inv.groups, groupName(tag), name)
		}
		if image := node.BootImage.Value; image != "" {
			add(inv.groups, groupName("image_"+image), name)
		}
		if arch := node.Arch.Value; arch != "" {
			add(inv.groups, groupName("arch_"+arch), name)
		}
		add(inv.groups, fmt.Sprintf("provision_%t", node.Provision.Value), name)

		if !bmcHosts {
			continue
		}
		bmc := inv.addBMCHost(node)
		if bmc == "" {
			continue
		}
		add(bmcGroups, "bmc", bmc)
		for _, tag := range node.Tags.Value {
			add(bmcGroups, groupName("bmc_"+tag), bmc)
		}
	}

	for group, hosts := range bmcGroups {
		if _, ok := inv.groups[group]; ok {
			inv.warnings = append(inv.warnings, fmt.Sprintf("dropped the nodes of group %s: it holds BMC hosts", group))
		}
		inv.groups[group] = hosts
	}

	for group := range inv.groups {
		// Ansible gives a group named like a host that host's variables, so the group's members would inherit its ansible_host.
		if _, ok := inv.hostvars[group]; ok {
			inv.warnings = append(inv.warnings, fmt.Sprintf("skipped group %s: a host has the same name", group))
			delete(inv.groups, group)
		} else if group == "" || group == "_meta" {
			inv.warnings = append(inv.warnings, fmt.Sprintf("skipped group %q: not a usable group name", group))
			delete(inv.groups, group)
		}
	}

	return inv
}

func nodeVars(node client.Host) map[string]any {
	// The API sends null for a node without tags, which would otherwise print as null here too.
	tags := append([]string{}, node.Tags.Value...)
	tagValues := map[string]string{}
	for _, tag := range tags {
		if key, value, ok := strings.Cut(tag, "="); ok {
			tagValues[key] = value
		}
	}

	vars := map[string]any{
		"grendel_boot_image":  node.BootImage.Value,
		"grendel_arch":        node.Arch.Value,
		"grendel_firmware":    node.Firmware.Value,
		"grendel_provision":   node.Provision.Value,
		"grendel_tags":        tags,
		"grendel_tag_values":  tagValues,
		"grendel_interfaces":  node.Interfaces,
		"grendel_bonds":       node.Bonds,
		"grendel_bmc_address": "",
		"grendel_bmc_fqdn":    "",
	}

	if nic := firstInterface(node, false); nic != nil {
		if host := cmp.Or(nic.Fqdn.Value, address(nic)); host != "" {
			vars["ansible_host"] = host
		}
	}
	if nic := firstInterface(node, true); nic != nil {
		vars["grendel_bmc_address"] = address(nic)
		vars["grendel_bmc_fqdn"] = nic.Fqdn.Value
	}

	return vars
}

// addBMCHost returns the name the node's BMC was added under, or "" when it has none or the name is taken.
func (inv *inventory) addBMCHost(node client.Host) string {
	nic := firstInterface(node, true)
	if nic == nil {
		return ""
	}

	// The IP comes first because grendel itself reaches a BMC by IP.
	host := cmp.Or(address(nic), nic.Fqdn.Value)
	if host == "" {
		return ""
	}

	name := cmp.Or(nic.Fqdn.Value, "bmc-"+node.Name.Value)
	if _, ok := inv.hostvars[name]; ok {
		inv.warnings = append(inv.warnings, fmt.Sprintf("skipped the BMC of %s: a host named %s already exists", node.Name.Value, name))
		return ""
	}

	inv.hostvars[name] = map[string]any{
		"ansible_host": host,
		"grendel_node": node.Name.Value,
	}

	return name
}

func (inv *inventory) document() map[string]any {
	doc := map[string]any{
		"_meta": map[string]any{"hostvars": inv.hostvars},
	}
	for group, hosts := range inv.groups {
		doc[group] = map[string][]string{"hosts": hosts}
	}

	return doc
}

// Ansible warns about any other character in a group name and leaves it in place.
func groupName(name string) string {
	name = invalidGroupChars.ReplaceAllString(name, "_")
	// A leading digit is invalid too, and prefixing keeps tags such as 10g and 40g in separate groups.
	if name != "" && name[0] >= '0' && name[0] <= '9' {
		name = "_" + name
	}

	return name
}

func firstInterface(node client.Host, bmc bool) *client.HostInterfacesItem {
	for i := range node.Interfaces {
		if node.Interfaces[i].Bmc.Value == bmc {
			return &node.Interfaces[i]
		}
	}

	return nil
}

func address(nic *client.HostInterfacesItem) string {
	ip, _, _ := strings.Cut(nic.IP.Value, "/")

	return ip
}
