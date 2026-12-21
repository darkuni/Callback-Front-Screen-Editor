package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"image"
	"image/png"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

const dconfStub = `#!/bin/bash
f="$HOME/dconf$(echo "$2" | tr / _)"
case $1 in
 read) if [ -f "$f" ]; then cat "$f"; else case $2 in *view) echo "'/usr/share/feature-commodore/auxdisplay/AuxDisplay.qml'";; *) echo "'green'";; esac; fi;;
 write) if [ -f "$HOME/deny" ]; then exit 0; fi; echo "$3" > "$f";;
 reset) rm -f "$f";;
esac
`

// fakePhone is an SSH server that runs what it is sent in a scratch home, as
// user 65534 because the real scripts refuse root.
func fakePhone(t *testing.T) (string, string) {
	home, _ := os.MkdirTemp("/tmp", "phone")
	t.Cleanup(func() { os.RemoveAll(home) })
	os.MkdirAll(home+"/bin", 0o755)
	os.WriteFile(home+"/bin/dconf", []byte(dconfStub), 0o755)
	os.WriteFile(home+"/.bash_profile", []byte("PATH=$HOME/bin:$PATH; echo NOTICE noise\n"), 0o644)
	exec.Command("chown", "-R", "65534:65534", home).Run()
	os.Chmod(home, 0o755)
	_, k, _ := ed25519.GenerateKey(rand.Reader)
	sg, _ := ssh.NewSignerFromKey(k)
	cfg := &ssh.ServerConfig{PasswordCallback: func(_ ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if string(p) == "test" {
			return nil, nil
		}
		return nil, os.ErrPermission
	}}
	cfg.AddHostKey(sg)
	l, err := net.Listen("tcp", "127.0.0.1:"+os.Getenv("PHONE_PORT"))
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				_, chans, reqs, err := ssh.NewServerConn(c, cfg)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				for n := range chans {
					ch, rq, _ := n.Accept()
					for r := range rq {
						r.Reply(true, nil)
						if r.Type == "exec" {
							cmd := exec.Command("setpriv", "--reuid=65534", "--regid=65534", "--clear-groups", "bash", "-c", string(r.Payload[4:]))
							cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
							cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = home, ch, ch, ch.Stderr()
							cmd.Run()
							ch.SendRequest("exit-status", false, []byte{0, 0, 0, 0})
							ch.Close()
						}
					}
				}
			}()
		}
	}()
	return l.Addr().String(), home
}

func TestPhone(t *testing.T) {
	if _, err := os.Stat("/usr/share/feature-commodore/auxdisplay/AuxDisplay.qml"); err != nil || os.Getuid() != 0 {
		t.Skip("needs root and a copy of the phone's own files, which are not ours to share")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	addr, home := fakePhone(t)
	c := Creds{Host: addr, User: "defaultuser", Password: "test"}
	want := func(mode string, stale bool) {
		t.Helper()
		s, _, err := inspect(c)
		if err != nil || s.Mode != mode || s.Stale != stale || s.Color != "green" {
			t.Fatalf("got %+v %v", s, err)
		}
	}
	bad := c
	bad.Password = "x"
	if _, _, err := inspect(bad); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatal(err)
	}
	want("stock", false)
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 128, 160)))
	img := base64.StdEncoding.EncodeToString(b.Bytes())
	for _, d := range []Design{{}, {Lines: 1, Ghosts: 1, Color: "#ffffff", Image: img}} {
		if err := apply(c, d); err != nil {
			t.Fatal(err)
		}
		want("editor", false)
	}
	dirs, _ := filepath.Glob(home + "/.local/share/callback-front/fs-*")
	if len(dirs) != 2 { // the current design and the one undo returns to
		t.Fatal("wrong designs kept", dirs)
	}
	view := func() string {
		b, _ := os.ReadFile(home + "/dconf_desktop_lipstick-jolla-home_aux_display_view")
		return string(b)
	}
	for _, d := range []string{dirs[0], dirs[1]} {
		if err := undo(c); err != nil || !strings.Contains(view(), d+"/") {
			t.Fatal("undo", err, view(), d)
		}
	}
	if d, err := load(c); err != nil || d != (Design{Lines: 1, Ghosts: 1, Color: "#ffffff", Image: img}) {
		t.Fatalf("load %.80v %v", d, err)
	}
	dirs = dirs[1:]
	got, _ := os.ReadFile(dirs[0] + "/background.png")
	if !bytes.Equal(got, b.Bytes()) {
		t.Fatal("picture damaged")
	}
	q, _ := os.ReadFile(dirs[0] + "/AuxDisplay.qml")
	for _, s := range []string{`litColor: "#ffffff"`, `unlitColor: "#808080"`, "rainbow: false", "background.png", "opacity: 0.850"} {
		if !strings.Contains(string(q), s) {
			t.Fatal("missing", s)
		}
	}
	os.WriteFile(dirs[0]+"/stock.sha", []byte("old"), 0o644)
	want("editor", true)
	if err := restore(c); err != nil {
		t.Fatal(err)
	}
	want("stock", false)
	if d, err := load(c); err != nil || d != (Design{Lines: 1, Ghosts: 1}) {
		t.Fatal("load stock", d, err)
	}
	if err := undo(c); err != nil {
		t.Fatal(err)
	}
	want("editor", true)
	if err := undo(c); err != nil {
		t.Fatal(err)
	}
	want("stock", false)
	os.WriteFile(home+"/deny", nil, 0o644)
	if err := apply(c, Design{}); err == nil || !strings.Contains(err.Error(), "did not accept") {
		t.Fatal(err)
	}
	want("stock", false)
	if apply(c, Design{Color: `red"; evil`}) == nil || apply(c, Design{Image: "AAAA"}) == nil {
		t.Fatal("bad input accepted")
	}
	if checkHost(addr, "other", "") == nil || checkHost(addr, "other", "other") != nil {
		t.Fatal("host key check")
	}
	if _, err := patchDisplay("new firmware", Design{}); err == nil {
		t.Fatal("unknown firmware accepted")
	}
}

// A phone that accepts the connection and then says nothing must not hang the
// app, nor stop it from quitting.
func TestQuietPhone(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	old := signInLimit
	signInLimit = time.Second
	defer func() { signInLimit = old }()
	start := time.Now()
	_, _, err = inspect(Creds{Host: l.Addr().String(), User: "x", Password: "x"})
	if err == nil || time.Since(start) > 5*time.Second {
		t.Fatal(err, time.Since(start))
	}
	a := &app{}
	a.mu.Lock()
	start = time.Now()
	a.finish()
	if time.Since(start) > 6*time.Second {
		t.Fatal("quit waits for a stuck job")
	}
}

func TestServePhone(t *testing.T) {
	if os.Getenv("PHONE_PORT") == "" {
		t.Skip("manual")
	}
	fakePhone(t)
	select {}
}
