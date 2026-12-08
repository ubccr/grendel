# Ansible

The `grendel node inventory` command can be used to provide a dynamic host inventory to Ansible.

## Configuration

> [!NOTE]
> The `grendel` client CLI needs to be installed and configured on the Ansible controller.

```sh
cp configs/ansible.grendel.sh.sample /etc/ansible/grendel.sh
chmod +x /etc/ansible/grendel.sh
ansible -i /etc/ansible/grendel.sh rack_a01 -m ping
```

a nodeset or `--tags` can be added to the script to limit which nodes are returned
```sh
exec grendel node inventory --tags ubhpc "$@"
```

## Groups

| Source      | Group                                | Example        |
| ----------- | ------------------------------------ | -------------- |
| tag         | the tag                              | `gpu`          |
| boot image  | `image_<name>`                       | `image_rocky9` |
| arch        | `arch_<arch>`                        | `arch_x86_64`  |
| provision   | `provision_true` / `provision_false` |                |

Anything other than letters, numbers and `_` is replaced with `_`, ie: the tag `rack=a01` is the group `rack_a01`. A group starting with a number is prefixed with `_`

The following tags are skipped with a warning:
- Tags that when normalized, match a nodes name
- Empty tags
- `_meta`

## Host variables

| Variable                                    | Value                                                       |
| ------------------------------------------- | ----------------------------------------------------------- |
| `ansible_host`                              | FQDN / IP of the first non BMC interface                    |
| `grendel_node`                              | Name of node in Grendel *Only on BMCs when using--bmc-hosts |
| `grendel_boot_image`                        | boot image name                                             |
| `grendel_arch`                              | node arch                                                   |
| `grendel_firmware`                          | node firmware                                               |
| `grendel_provision`                         | provision flag                                              |
| `grendel_tags`                              | list of tags                                                |
| `grendel_tag_values`                        | `key=value` tags as a dictionary, ie: `{"rack": "a01"}`     |
| `grendel_interfaces`, `grendel_bonds`       | interfaces and bonds as shown by `grendel node show`        |
| `grendel_bmc_address`, `grendel_bmc_fqdn`   | IP and FQDN of the BMC interface                            |

> [!NOTE]
> the variables of a single host can be checked with `grendel node inventory --host`

## BMC hosts

`--bmc-hosts` adds the BMC of each node as a separate host. It is named after the BMC interface's FQDN with `bmc-<node_name>: <IP>` as the fallback.

BMC hosts are always in the `bmc` group and in a `bmc_<tag>` group for each tag of their node, ie: `bmc_rack_a01`.

Their only variables are `ansible_host` and `grendel_node`, the name of the node they belong to.

A group which holds BMC hosts never holds nodes. If a node tag makes the same group, ie: the tag `bmc`, its nodes are left out of the group with a warning.

```sh
exec grendel node inventory --bmc-hosts "$@"
```

## Custom groups

Ansible's `constructed` inventory plugin can make more groups from the host variables. Use an inventory directory with the script first and the plugin's config second:

```
inventory/
  01-grendel.sh
  02-constructed.yml
```

```yaml
plugin: ansible.builtin.constructed
keyed_groups:
  - key: grendel_tag_values.dc
    prefix: dc
```

## Errors

trying to filter by a tag which doesn't exist will display the grendel API error
```
[2026-05-01T11:51:39-04:00] FATAL CLI: API Error: status=500 title=Error detail=failed to filter nodes
```

> [!NOTE]
> warnings from grendel are shown by Ansible as `[ERROR]` lines, the inventory is still loaded

By default Ansible only warns when the inventory script fails and continues with an empty inventory. Set `any_unparsed_is_failed` in `ansible.cfg` to make it fail instead:

```ini
[inventory]
any_unparsed_is_failed = true
```
