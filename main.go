// Callback Front Screen Editor: designs the Commodore Callback 8020's front
// screen on a PC and sends it to the phone over SSH, without root.
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

//go:embed web
var web embed.FS

type app struct {
	mu    sync.Mutex
	creds *Creds
	host  string
	token string

	emu     sync.Mutex
	streams int
	idle    *time.Timer
}

func (a *app) handler() http.Handler {
	mux := http.NewServeMux()
	file := func(path, name, ctype string) {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			b, _ := web.ReadFile("web/" + name)
			w.Header().Set("Content-Type", ctype)
			w.Header().Set("Cache-Control", "no-store")
			w.Write(b)
		})
	}
	file("/{$}", "index.html", "text/html; charset=utf-8")
	file("/font.otf", "font.otf", "font/otf")
	mux.HandleFunc("GET /alive", a.alive)
	mux.HandleFunc("POST /api/connect", a.api(func(r *http.Request) (any, error) {
		var c Creds
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			return nil, err
		}
		s, _, err := inspect(c)
		if err != nil {
			return nil, err
		}
		a.creds = &c
		return s, nil
	}))
	act := func(f func(Creds, *http.Request) error) http.HandlerFunc {
		return a.api(func(r *http.Request) (any, error) {
			if a.creds == nil {
				return nil, errors.New("Connect to the phone first.")
			}
			if err := f(*a.creds, r); err != nil {
				return nil, err
			}
			s, _, err := inspect(*a.creds)
			return s, err
		})
	}
	mux.HandleFunc("POST /api/apply", act(func(c Creds, r *http.Request) error {
		var d Design
		if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
			return err
		}
		return apply(c, d)
	}))
	mux.HandleFunc("POST /api/restore", act(func(c Creds, _ *http.Request) error { return restore(c) }))
	mux.HandleFunc("POST /api/load", a.api(func(*http.Request) (any, error) {
		if a.creds == nil {
			return nil, errors.New("Connect to the phone first.")
		}
		d, err := load(*a.creds)
		if err != nil {
			return nil, err
		}
		s, _, err := inspect(*a.creds)
		return struct {
			Status
			Design Design `json:"design"`
		}{s, d}, err
	}))
	// Not wrapped in api: quitting must work even while a job is stuck.
	mux.HandleFunc("POST /api/quit", func(w http.ResponseWriter, r *http.Request) {
		if !a.ok(r.Header.Get("X-Token")) {
			http.Error(w, "bad token", http.StatusForbidden)
			return
		}
		fmt.Fprint(w, "{}")
		time.AfterFunc(300*time.Millisecond, func() { // after the reply is out
			a.finish()
			os.Exit(0)
		})
	})
	mux.HandleFunc("POST /api/led", act(func(c Creds, r *http.Request) error {
		var v struct{ Level int }
		if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
			return err
		}
		return setLED(c, v.Level)
	}))
	mux.HandleFunc("POST /api/ledreset", act(func(c Creds, _ *http.Request) error { return resetLED(c) }))
	mux.HandleFunc("POST /api/ledtest", act(func(c Creds, _ *http.Request) error { return testLED(c) }))
	mux.HandleFunc("POST /api/usbon", act(func(c Creds, r *http.Request) error {
		var v struct{ Limit int }
		if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
			return err
		}
		return usbOn(c, v.Limit)
	}))
	mux.HandleFunc("POST /api/usboff", act(func(c Creds, _ *http.Request) error { return usbOff(c) }))
	mux.HandleFunc("POST /api/undo", act(func(c Creds, _ *http.Request) error { return undo(c) }))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != a.host { // refuse other sites pointed at this port
			http.Error(w, "wrong host", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (a *app) ok(t string) bool { return subtle.ConstantTimeCompare([]byte(t), []byte(a.token)) == 1 }

func (a *app) api(f func(*http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.ok(r.Header.Get("X-Token")) {
			http.Error(w, "bad token", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
		a.mu.Lock()
		defer a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		v, err := f(r)
		if err != nil {
			m := map[string]string{"error": err.Error()}
			var hk hostKeyChanged
			if errors.As(err, &hk) {
				m["newkey"] = hk.fp
			}
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(m)
			return
		}
		json.NewEncoder(w).Encode(v)
	}
}

// alive stays open while the page is; the app quits soon after the last closes.
func (a *app) alive(w http.ResponseWriter, r *http.Request) {
	if !a.ok(r.URL.Query().Get("t")) {
		http.Error(w, "bad token", http.StatusForbidden)
		return
	}
	a.emu.Lock()
	a.streams++
	if a.idle != nil {
		a.idle.Stop()
	}
	a.emu.Unlock()
	w.Header().Set("Content-Type", "text/event-stream")
	fmt.Fprint(w, ": hi\n\n")
	w.(http.Flusher).Flush()
	// Regular pings notice a page that vanished without closing its connection.
	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for open := true; open; {
		select {
		case <-r.Context().Done():
			open = false
		case <-ping.C:
			if _, err := fmt.Fprint(w, ": hi\n\n"); err != nil {
				open = false
			}
			w.(http.Flusher).Flush()
		}
	}
	a.emu.Lock()
	defer a.emu.Unlock()
	if a.streams--; a.streams == 0 {
		a.quitIn(8 * time.Second)
	}
}

// finish gives a job in progress a few seconds to end. Stopping one early is
// safe: the phone's setting is only switched once a design is fully copied.
func (a *app) finish() {
	for end := time.Now().Add(4 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if a.mu.TryLock() {
			return
		}
	}
}

// quitIn ends the app after a while unless a page connects first. The caller
// holds emu.
func (a *app) quitIn(d time.Duration) {
	a.idle = time.AfterFunc(d, func() {
		a.mu.Lock() // let a send in progress finish
		a.emu.Lock()
		if a.streams == 0 {
			os.Exit(0)
		}
		a.emu.Unlock()
		a.mu.Unlock()
	})
}

func openBrowser(u string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	case "darwin":
		return exec.Command("open", u).Start()
	}
	return exec.Command("xdg-open", u).Start()
}

func main() {
	noOpen := flag.Bool("no-browser", false, "print the address instead of opening a browser")
	flag.Parse()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	b := make([]byte, 16)
	rand.Read(b)
	a := &app{host: l.Addr().String(), token: hex.EncodeToString(b)}
	u := "http://" + a.host + "/#" + a.token
	fmt.Println("Callback Front Screen Editor is running. If no browser opened, go to:\n" + u)
	go func() { log.Fatal(http.Serve(l, a.handler())) }()
	if *noOpen {
		select {}
	}
	a.emu.Lock()
	a.quitIn(2 * time.Minute) // in case no page ever opens
	a.emu.Unlock()
	runUI(func() {
		fmt.Println("opening the page")
		openBrowser(u)
	}, a.finish)
}
