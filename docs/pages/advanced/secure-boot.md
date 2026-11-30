# Secure Boot Keys

With UEFI secure boot on, a node's firmware only runs boot loaders and kernels signed by a key in its `db` database. Machines ship with vendor and Microsoft keys, which cover signed distribution shims. To boot a kernel or iPXE build you sign yourself, enroll your own certificate in `db`.

Grendel manages secure boot through each node's BMC over Redfish. It keeps no keys itself, the CLI reads the certificate file you give it.

```
grendel bmc secureboot status cpn-a01-[01-40]
```

| Database | Holds |
|---|---|
| `PK` | The platform key, the single key that controls changes to `KEK` |
| `KEK` | Key exchange keys, which control changes to `db` and `dbx` |
| `db` | Certificates and hashes allowed to boot |
| `dbx` | Certificates and hashes revoked, which never boot even if `db` allows them |

Each also has a read-only factory copy, such as `dbDefault`, which `keys --defaults` lists.

## Enrolling your own key

1. Check the current state, and which keys are already enrolled:

    ```
    grendel bmc secureboot status cpn-a01-01
    grendel bmc secureboot keys cpn-a01-01 db
    ```

2. Enroll the certificate of the key you sign with. The file can be PEM, with one or more certificates. A node that already has the certificate is left alone, so re-running is safe:

    ```
    grendel bmc secureboot add cpn-a01-[01-10] db cert.pem
    ```

3. Turn secure boot on, then reboot the nodes:

    ```
    grendel bmc secureboot enable cpn-a01-[01-10]
    grendel bmc power cycle cpn-a01-[01-10]
    ```

4. After the reboot, `status` shows **Current Boot** as `Enabled`.

`status` shows a staged change under **Pending** on BMCs that stage it, such as an iDRAC.

## Signing iPXE

A secure boot node will refuse the iPXE chainload unless the build has been signed by a valid key. Grendel can be configured to serve the iPXE firmware from a directory instead of the embedded versions.

This runs on the grendeld host, not through the API:

```sh
grendeld firmware export /var/lib/grendel/firmware
cd /var/lib/grendel/firmware
sbsign --key db.key --cert db.crt --output snponly-x86_64.efi snponly-x86_64.efi
```

`export` writes only the EFI builds, since secure boot does not apply to BIOS boot, and does not overwrite files already there unless given `--force`. Then set `provision.templates_dir` in your config file and restart grendeld.

`grendeld firmware list` shows where each build will come from and whether the on disk version is out of date.

## Removing keys

Each BMC numbers its keys differently, so a key is named by its fingerprint, which is the same on every node. `keys` shows the first 16 digits, and `keys --full` shows the whole fingerprint, which the`delete` command needs. Passing the certificate file works too:

```sh
grendel bmc secureboot delete cpn-a01-[01-10] db grendel-db.pem
```

`--id` removes a key by its id on the BMC instead if you are doing a single node.

To revoke a key without removing a certificate, add its hash to `dbx`:

```sh
grendel bmc secureboot add cpn-a01-[01-10] dbx --hash <sha256>
```

## Resetting

See: `grendel bmc secureboot reset --help`

## Permissions

Reading the state and keys is open to the `admin`, `user` and `read-only` roles. Every change is `admin` only. Grant the **Secure boot** permissions to another role from the web UI's role editor if you need to.

## Vendor notes

- **Dell iDRAC**: the BIOS may refuse key changes unless `SecureBootPolicy` is `Custom`. Check with `grendel bmc bios get <nodes> SecureBootPolicy` and change it with `grendel bmc bios set`. Both this and enabling secure boot are BIOS changes that apply on the next reboot.
- Firmware in user or deployed mode may refuse changes to `PK` and `KEK` over Redfish. The error the BMC gives is shown in the **Message** column.
- Not every BMC exposes secure boot over Redfish.
