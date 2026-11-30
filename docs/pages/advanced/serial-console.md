# Serial Console

Grendel can attach to a node's serial console using IPMI Serial over LAN (SOL).

```sh
grendel bmc console cpn-a01-01
```

A BMC allows one SOL session at a time. If someone else has the console you can use `--force` to terminate the existing session and open a new one.

In the console you can type `~.` at the start of a line to disconnect and `~?` for help.

> [!NOTE]
> If you are using the Grendel CLI over an SSH session, add an additional `~` in front of the commands above.


## Requirements

Several things have to line up for a console to show anything:

- **Network**: UDP 623 open from the Grendel server to the BMCs.
- **BMC**: IPMI over LAN and SOL enabled with the correct account permissions.
- **BIOS**: serial redirection on, so the firmware and boot loader print to the serial port.
  - On a Dell, set `SerialComm` to `OnConRedirCom2` to see the BIOS / Pre-boot environment.
- **OS**: `console=tty0 console=ttyS1,115200n8` in the boot image's command line.
