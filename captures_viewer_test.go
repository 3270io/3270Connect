package main

import (
	"bufio"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	connect3270 "github.com/3270io/3270Connect/connect3270"
)

// readCaptureScript runs the console's own capture parser over a capture file
// and prints the first screen's text.
const readCaptureScript = `
const fs = require('fs');
const src = fs.readFileSync('templates/static/js/dashboard.js', 'utf8');
const from = src.indexOf('var Captures = (function () {');
const to = src.indexOf('/* ---------- loading ---------- */');
if (from < 0 || to < from) { throw new Error('the capture parser has moved'); }
const num = (v, fallback) => (isFinite(Number(v)) ? Number(v) : fallback);
const Captures = new Function('num', src.slice(from, to) + 'return { ingest: ingest, cs: cs }; })(); return Captures;')(num);
Captures.ingest(fs.readFileSync(process.argv[1], 'utf8'));
process.stdout.write(Captures.cs.all[0].text);
`

// TestTheConsoleReadsBackTheScreenTheRunCaptured writes a capture the way a run
// does and reads it the way the console does. The two disagreed about escaping:
// "===>" came back as "===&gt;", and every column after it was three out in the
// viewer whose job is to report columns.
func TestTheConsoleReadsBackTheScreenTheRunCaptured(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	const screen = ` COMMAND ===> LIST A&B                       SCROLL ===> <PAGE> "&lt;"`

	// Stands in for the emulator's script port: every command is answered with
	// the one screen.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		for lines := bufio.NewScanner(conn); lines.Scan(); {
			_, _ = conn.Write([]byte("data: " + screen + "\nU F U C(host) I 2 24 80 0 0 0x0 0.000\nok\n"))
		}
	}()

	e := connect3270.NewEmulator("host", 3270, strconv.Itoa(ln.Addr().(*net.TCPAddr).Port))
	captured := filepath.Join(t.TempDir(), "output.html")
	if err := e.AsciiScreenGrab(captured, false); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(node, "-e", readCaptureScript, captured)
	cmd.Stderr = os.Stderr
	got, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != screen {
		t.Errorf("the console shows\n%q\nwant the screen the host painted\n%q", got, screen)
	}
}
