// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package bmc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"sync/atomic"

	"github.com/coder/websocket"
	"github.com/spf13/cobra"
	"github.com/ubccr/grendel/cmd/grendel/apiclient"
	"golang.org/x/term"
)

// match the close codes in internal/api/bmc_console.go
const (
	consoleBusy   websocket.StatusCode = 4409
	consoleFailed websocket.StatusCode = 4500
)

var (
	consoleForce bool

	consoleCmd = &cobra.Command{
		Use:   "console <node>",
		Short: "Attach to a node's serial console over IPMI SOL",
		Long: `Attach to a node's serial console. The Grendel server opens an IPMI Serial over LAN session with the BMC and relays it, so the BMC credentials stay on the server.

Type ~. at the start of a line to disconnect, ~~ to send a ~, and ~? for help. A BMC allows one console session at a time, --force ends whoever else has it.

The BMC needs IPMI over LAN and SOL enabled, and the node needs serial redirection in its BIOS and a console= kernel argument to print anything.`,
		Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			return runConsole(command.Context(), args[0], consoleForce)
		},
	}
)

func init() {
	consoleCmd.Flags().BoolVar(&consoleForce, "force", false, "take the console over from another session")
	bmcCmd.AddCommand(consoleCmd)
}

func runConsole(ctx context.Context, node string, force bool) error {
	q := url.Values{"node": {node}}
	if force {
		q.Set("force", "true")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	conn, err := apiclient.Websocket(ctx, "/v1/bmc/console?"+q.Encode())
	if err != nil {
		return err
	}
	defer conn.CloseNow()

	stdin := int(os.Stdin.Fd())
	if term.IsTerminal(stdin) {
		state, err := term.MakeRaw(stdin)
		if err != nil {
			return err
		}
		defer term.Restore(stdin, state)
	}

	// raw mode leaves newlines alone, so the messages carry their own carriage returns
	fmt.Fprintf(os.Stderr, "[connecting to %s]\r\n", node)

	var quit atomic.Bool
	closed := make(chan error, 1)
	go func() {
		for {
			typ, data, err := conn.Read(ctx)
			if err != nil {
				closed <- err
				return
			}
			if typ == websocket.MessageText {
				fmt.Fprintf(os.Stderr, "[connected to %s, ~. to disconnect, ~? for help]\r\n", node)
				continue
			}
			os.Stdout.Write(data)
		}
	}()

	go func() {
		f := &escapeFilter{lineStart: true}
		buf := make([]byte, 1024)
		for {
			n, err := os.Stdin.Read(buf)
			for in := buf[:n]; len(in) > 0; {
				out, action, rest := f.filter(in)
				in = rest
				if len(out) > 0 {
					if werr := conn.Write(ctx, websocket.MessageBinary, out); werr != nil {
						return
					}
				}
				switch action {
				case escapeQuit:
					quit.Store(true)
					conn.Close(websocket.StatusNormalClosure, "")
					cancel()
					return
				case escapeHelp:
					fmt.Fprint(os.Stderr, "\r\n[~. disconnect, ~~ send ~, ~? this help]\r\n")
				}
			}
			// with stdin at its end, from a pipe or /dev/null, keep showing the console until the server closes it
			if err != nil {
				return
			}
		}
	}()

	err = <-closed
	fmt.Fprint(os.Stderr, "\r\n")

	switch status := websocket.CloseStatus(err); {
	case quit.Load(), errors.Is(err, context.Canceled), status == websocket.StatusNormalClosure:
		fmt.Fprintf(os.Stderr, "[disconnected from %s]\r\n", node)
		return nil
	case status == consoleBusy:
		return fmt.Errorf("%s: %s", node, closeText(err))
	case status == consoleFailed:
		return fmt.Errorf("console on %s: %s", node, closeText(err))
	case errors.Is(err, io.EOF):
		return fmt.Errorf("console on %s: connection to the server lost", node)
	default:
		return fmt.Errorf("console on %s: %w", node, err)
	}
}

func closeText(err error) string {
	var ce websocket.CloseError
	if errors.As(err, &ce) && ce.Reason != "" {
		return ce.Reason
	}
	return err.Error()
}

type escapeAction int

const (
	escapeNone escapeAction = iota
	escapeQuit
	escapeHelp
)

// escapeFilter picks the ssh style ~ escapes out of keyboard input. They only count at the start of a line, so a ~ in a path or a command still reaches the console
type escapeFilter struct {
	lineStart bool
	pending   bool
	seq       seqState
}

type seqState int

const (
	seqNone seqState = iota
	seqEsc
	seqCSI
	seqSS3
)

// filter returns the bytes to send to the console up to an escape that needs acting on, and the input after that escape, which is still to be filtered
func (f *escapeFilter) filter(in []byte) (out []byte, action escapeAction, rest []byte) {
	out = make([]byte, 0, len(in))
	for i, b := range in {
		if f.pending {
			f.pending = false
			switch b {
			case '.':
				return out, escapeQuit, in[i+1:]
			case '?':
				return out, escapeHelp, in[i+1:]
			case '~':
				out = append(out, '~')
				f.lineStart = false
				continue
			}
			out = append(out, '~')
			f.lineStart = false
		} else if f.lineStart && f.seq == seqNone && b == '~' {
			f.pending = true
			continue
		}

		out = append(out, b)
		if !f.sequence(b) {
			f.lineStart = b == '\r' || b == '\n'
		}
	}
	return out, escapeNone, nil
}

func (f *escapeFilter) sequence(b byte) bool {
	switch f.seq {
	case seqEsc:
		switch {
		case b == '[':
			f.seq = seqCSI
			return true
		case b == 'O':
			f.seq = seqSS3
			return true
		case b >= 0x20 && b <= 0x2f:
			return true
		case b >= 0x30 && b <= 0x7e:
			f.seq = seqNone
			return true
		}
	case seqCSI:
		switch {
		case b >= 0x20 && b <= 0x3f:
			return true
		case b >= 0x40 && b <= 0x7e:
			f.seq = seqNone
			return true
		}
	case seqSS3:
		if b >= 0x20 && b <= 0x7e {
			f.seq = seqNone
			return true
		}
	}
	// a control byte ends an unfinished sequence and counts as typed, so ESC then Enter still starts a line
	f.seq = seqNone
	if b == 0x1b {
		f.seq = seqEsc
		return true
	}
	return false
}
