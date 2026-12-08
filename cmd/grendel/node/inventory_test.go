// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package node

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/ubccr/grendel/pkg/client"
)

func testNIC(fqdn, ip string, bmc bool) client.HostInterfacesItem {
	return client.HostInterfacesItem{
		Fqdn: client.NewOptString(fqdn),
		IP:   client.NewOptString(ip),
		Bmc:  client.NewOptBool(bmc),
	}
}

func testNode(name string, tags []string, nics ...client.HostInterfacesItem) client.Host {
	return client.Host{
		Name:       client.NewOptString(name),
		Tags:       client.OptNilStringArray{Value: tags, Set: true, Null: tags == nil},
		Interfaces: nics,
	}
}

func TestBuildInventoryNode(t *testing.T) {
	node := testNode("cpn-f06-01", []string{"gpu", "ice-lake", "rack=f06", "dc=one", "dc=two", "all"},
		testNIC("bmc-f06-01.mgmt.example.com", "198.51.100.11/24", true),
		testNIC("cpn-f06-01.example.com", "192.0.2.11/24", false),
	)
	node.BootImage = client.NewOptString("rocky-9.5")
	node.Arch = client.NewOptString("x86_64")
	node.Firmware = client.NewOptString("snponly-x86_64.efi")
	node.Provision = client.NewOptBool(true)

	inv := buildInventory([]client.Host{node}, false)

	require.Empty(t, inv.warnings)
	require.Len(t, inv.hostvars, 1)
	vars := inv.hostvars["cpn-f06-01"]
	assert.Equal(t, "cpn-f06-01.example.com", vars["ansible_host"])
	assert.Equal(t, "rocky-9.5", vars["grendel_boot_image"])
	assert.Equal(t, "x86_64", vars["grendel_arch"])
	assert.Equal(t, "snponly-x86_64.efi", vars["grendel_firmware"])
	assert.Equal(t, true, vars["grendel_provision"])
	assert.Equal(t, []string{"gpu", "ice-lake", "rack=f06", "dc=one", "dc=two", "all"}, vars["grendel_tags"])
	assert.Equal(t, map[string]string{"rack": "f06", "dc": "two"}, vars["grendel_tag_values"])
	assert.Equal(t, "198.51.100.11", vars["grendel_bmc_address"])
	assert.Equal(t, "bmc-f06-01.mgmt.example.com", vars["grendel_bmc_fqdn"])
	assert.Len(t, vars["grendel_interfaces"], 2)

	hosts := []string{"cpn-f06-01"}
	assert.Equal(t, map[string][]string{
		"gpu":             hosts,
		"ice_lake":        hosts,
		"rack_f06":        hosts,
		"dc_one":          hosts,
		"dc_two":          hosts,
		"all":             hosts,
		"image_rocky_9_5": hosts,
		"arch_x86_64":     hosts,
		"provision_true":  hosts,
	}, inv.groups)
}

func TestBuildInventoryUntaggedNode(t *testing.T) {
	inv := buildInventory([]client.Host{testNode("cpn-f06-02", nil)}, true)

	vars := inv.hostvars["cpn-f06-02"]
	assert.NotContains(t, vars, "ansible_host")
	assert.Equal(t, map[string]string{}, vars["grendel_tag_values"])
	assert.Equal(t, "", vars["grendel_bmc_address"])
	assert.Equal(t, map[string][]string{"provision_false": {"cpn-f06-02"}}, inv.groups)

	out, err := json.Marshal(vars)
	require.NoError(t, err)
	assert.Contains(t, string(out), `"grendel_tags":[]`)
}

func TestBuildInventoryAnsibleHost(t *testing.T) {
	cases := []struct {
		name string
		nics []client.HostInterfacesItem
		want any
	}{
		{name: "fqdn wins over ip", nics: []client.HostInterfacesItem{testNIC("cpn.example.com", "192.0.2.5/24", false)}, want: "cpn.example.com"},
		{name: "ip without its prefix", nics: []client.HostInterfacesItem{testNIC("", "192.0.2.5/24", false)}, want: "192.0.2.5"},
		{name: "first non-bmc interface", nics: []client.HostInterfacesItem{
			testNIC("bmc.example.com", "198.51.100.5/24", true),
			testNIC("", "192.0.2.5/32", false),
			testNIC("second.example.com", "192.0.2.6/24", false),
		}, want: "192.0.2.5"},
		{name: "bmc only", nics: []client.HostInterfacesItem{testNIC("bmc.example.com", "198.51.100.5/24", true)}},
		{name: "interface with no address", nics: []client.HostInterfacesItem{testNIC("", "", false)}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv := buildInventory([]client.Host{testNode("cpn-f06-01", nil, tc.nics...)}, false)
			assert.Equal(t, tc.want, inv.hostvars["cpn-f06-01"]["ansible_host"])
		})
	}
}

func TestGroupName(t *testing.T) {
	cases := map[string]string{
		"gpu":             "gpu",
		"rack=f06":        "rack_f06",
		"ice-lake":        "ice_lake",
		"metrics:panel=1": "metrics_panel_1",
		"10g":             "_10g",
		"40g":             "_40g",
		"image_9.5":       "image_9_5",
		"gpü":             "gp_",
	}

	for in, want := range cases {
		assert.Equal(t, want, groupName(in), in)
	}
}

func TestBuildInventorySkippedGroups(t *testing.T) {
	nodes := []client.Host{
		testNode("cpn-f06-01", []string{"_meta", "", "cpn-f06-02", "gpu"}),
		testNode("cpn-f06-02", []string{"gpu01"}),
		testNode("gpu01", nil),
	}

	inv := buildInventory(nodes, false)

	assert.Equal(t, map[string][]string{
		"gpu":             {"cpn-f06-01"},
		"cpn_f06_02":      {"cpn-f06-01"},
		"provision_false": {"cpn-f06-01", "cpn-f06-02", "gpu01"},
	}, inv.groups)
	assert.ElementsMatch(t, []string{
		`skipped group "_meta": not a usable group name`,
		`skipped group "": not a usable group name`,
		"skipped group gpu01: a host has the same name",
	}, inv.warnings)
	assert.NotContains(t, inv.document(), "")
	assert.Contains(t, inv.document()["_meta"], "hostvars")
}

func TestBuildInventoryBMCHosts(t *testing.T) {
	nodes := []client.Host{
		testNode("cpn-f06-01", []string{"gpu", "rack=f06", "10g", "bmc"},
			testNIC("bmc-f06-01.mgmt.example.com", "198.51.100.11/24", true),
			testNIC("cpn-f06-01.example.com", "192.0.2.11/24", false),
		),
		testNode("cpn-f06-02", []string{"gpu", "bmc_gpu"}, testNIC("", "198.51.100.12/24", true)),
		testNode("cpn-f06-03", nil, testNIC("bmc-f06-03.mgmt.example.com", "", true)),
		testNode("cpn-f06-04", nil, testNIC("", "", true)),
		testNode("cpn-f06-05", []string{"gpu"}, testNIC("cpn-f06-01", "198.51.100.15/24", true)),
		testNode("cpn-f06-06", nil, testNIC("bmc-f06-01.mgmt.example.com", "198.51.100.16/24", true)),
		testNode("cpn-f06-07", nil, testNIC("cpn-f06-07.example.com", "192.0.2.17/24", false)),
	}

	inv := buildInventory(nodes, true)

	assert.Equal(t, map[string]any{"ansible_host": "198.51.100.11", "grendel_node": "cpn-f06-01"}, inv.hostvars["bmc-f06-01.mgmt.example.com"])
	assert.Equal(t, map[string]any{"ansible_host": "198.51.100.12", "grendel_node": "cpn-f06-02"}, inv.hostvars["bmc-cpn-f06-02"])
	assert.Equal(t, "bmc-f06-03.mgmt.example.com", inv.hostvars["bmc-f06-03.mgmt.example.com"]["ansible_host"])
	assert.NotContains(t, inv.hostvars, "bmc-cpn-f06-04")
	assert.Len(t, inv.hostvars, len(nodes)+3)
	assert.Equal(t, "cpn-f06-01.example.com", inv.hostvars["cpn-f06-01"]["ansible_host"])

	assert.Equal(t, []string{"bmc-f06-01.mgmt.example.com", "bmc-cpn-f06-02", "bmc-f06-03.mgmt.example.com"}, inv.groups["bmc"])
	assert.Equal(t, []string{"bmc-f06-01.mgmt.example.com", "bmc-cpn-f06-02"}, inv.groups["bmc_gpu"])
	assert.Equal(t, []string{"bmc-f06-01.mgmt.example.com"}, inv.groups["bmc_rack_f06"])
	assert.Equal(t, []string{"bmc-f06-01.mgmt.example.com"}, inv.groups["bmc_10g"])
	assert.Equal(t, []string{"bmc-f06-01.mgmt.example.com"}, inv.groups["bmc_bmc"])
	assert.Equal(t, []string{"bmc-cpn-f06-02"}, inv.groups["bmc_bmc_gpu"])
	assert.Equal(t, []string{"cpn-f06-01", "cpn-f06-02", "cpn-f06-05"}, inv.groups["gpu"])
	assert.Equal(t, []string{"cpn-f06-01"}, inv.groups["_10g"])

	assert.ElementsMatch(t, []string{
		"skipped the BMC of cpn-f06-05: a host named cpn-f06-01 already exists",
		"skipped the BMC of cpn-f06-06: a host named bmc-f06-01.mgmt.example.com already exists",
		"dropped the nodes of group bmc: it holds BMC hosts",
		"dropped the nodes of group bmc_gpu: it holds BMC hosts",
	}, inv.warnings)

	without := buildInventory(nodes, false)
	assert.Empty(t, without.warnings)
	assert.Len(t, without.hostvars, len(nodes))
	assert.Equal(t, []string{"cpn-f06-01"}, without.groups["bmc"])
	assert.Equal(t, []string{"cpn-f06-02"}, without.groups["bmc_gpu"])
}

func TestInventoryDocument(t *testing.T) {
	node := testNode("cpn-f06-01", []string{"gpu"}, testNIC("cpn-f06-01.example.com", "192.0.2.11/24", false))

	out, err := json.Marshal(buildInventory([]client.Host{node}, false).document())
	require.NoError(t, err)

	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(out, &doc))
	assert.JSONEq(t, `{"hosts":["cpn-f06-01"]}`, string(doc["gpu"]))
	assert.JSONEq(t, `{"hosts":["cpn-f06-01"]}`, string(doc["provision_false"]))

	var meta struct {
		Hostvars map[string]struct {
			AnsibleHost string `json:"ansible_host"`
			Interfaces  []struct {
				Fqdn string `json:"fqdn"`
				IP   string `json:"ip"`
			} `json:"grendel_interfaces"`
		} `json:"hostvars"`
	}
	require.NoError(t, json.Unmarshal(doc["_meta"], &meta))
	vars := meta.Hostvars["cpn-f06-01"]
	assert.Equal(t, "cpn-f06-01.example.com", vars.AnsibleHost)
	require.Len(t, vars.Interfaces, 1)
	assert.Equal(t, "cpn-f06-01.example.com", vars.Interfaces[0].Fqdn)
	assert.Equal(t, "192.0.2.11/24", vars.Interfaces[0].IP)
}
