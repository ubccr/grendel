# BMC Compatibility Testing

Grendel talks to BMCs over Redfish, and Redfish is a standard that vendors implement differently.
Grendel's BMC layer was written and validated against Dell iDRACs, any actions marked as Dell only use the OEM specific Redfish endpoints and will not work on other vendors.

Other vendors may implement endpoints or return data differently, this page outlines how you can test the Grendel BMC code on a dev server.

`TestCompat` (./internal/redfish/compat_test.go) is a test suite that exercises every BMC operation Grendel implements against a Redfish endpoint.

You should not point this to your actual BMC, use the steps below to capture a snapshot of the BMC and serve it locally:

## 1. Capture a mockup

DMTF's mockup creator walks a live Redfish service and writes every resource to disk as
`<uri>/index.json`.

```sh
docker run --rm -v "$PWD/captures:/output" dmtf/redfish-mockup-creator \
  --rhost $BMC_ADDR --user $USERNAME --password $PASSWORD \
  --Secure --Dir /output --maxlogentries 50
```

This is a read-only operation that will make a few thousand requests against the BMC, running this on an important production server is probably not advisable.

> [!WARNING]
> The output will contain sensitive information. Service tags / serial numbers, asset tags, hostnames, IP / MAC addresses, and license keys will all be captured
> **Prune and scrub before sharing a tree with anyone**

## 2. Serve a mockup

```sh
docker run -d --rm -v "$PWD/captures:/mockup:ro" \
dmtf/redfish-mockup-server -H 127.0.0.2 -p 80 -D /mockup
```

This will emulate an HTTP redfish endpoint on your localhost. Grendel needs it to be hosted on port 80 or 443 and we can use multiple IPs on the loopback subnet to serve different captures.

Then you can insert a node into Grendel and query the BMC:
```sh
grendel node add cpn-test-1
grendel node interface add cpn-test-1 --ip 127.0.0.2/32 --bmc

grendel bmc status cpn-test-1
```

> [!NOTE]
> The configuration option: `bmc.gofish.basic_auth` is required against a mockup server as the session service is not emulated.

## 3. Run the suite

```sh
go test ./internal/redfish -run TestCompat -v \
  -redfish.endpoint=http://127.0.0.2:80 \
  -redfish.basic-auth
```

`redfish.basic-auth` is required against a mockup server, which authenticates nothing and advertises no usable session service.

| Flag | Default | Meaning |
|---|---|---|
| `-redfish.endpoint` | *(empty)* | Redfish base URL. **Empty skips the whole suite** |
| `-redfish.user` / `-redfish.password` | `compat` | Credentials. Any non-empty value works against a mockup server |
| `-redfish.basic-auth` | `false` | Log in with basic auth instead of a Redfish session |
| `-redfish.insecure` | `true` | Skip TLS verification |
| `-redfish.destructive` | `false` | Also run the checks that write: power reset, job clear, SEL clear |
| `-redfish.bios-change` | *(empty)* | `Name=Value` of a BIOS attribute to stage and then discard. Needs `-redfish.destructive`. |
| `-redfish.secureboot-cert` | *(empty)* | PEM certificate to test enroll in `db`. Needs `-redfish.destructive` |

## 4. Caveats

Not all requests actually change data on the mockup, most delete requests will report a success without actually removing the entries. For example, `grendel bmc sel clear` should report a success without removing logs from `sel list`.
