package synthetic

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Solution to the exercise of entry P116. Statement and explanation:
// solutions/, at the root of the repository.

// Login opens a session with the test account; the cookie serves the next steps.
func Login(c *http.Client, base string, secret func(name string) (string, error)) error {
	pass, err := secret("synthetic/password") // read from the vault, never from the repository
	if err != nil {
		return fmt.Errorf("/login: vault: %w", err)
	}
	resp, err := c.PostForm(base+"/login", url.Values{"user": {"synthetic@scena.app"}, "password": {pass}})
	if err != nil {
		return fmt.Errorf("/login: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("/login: %d", resp.StatusCode) // without copying the password
	}
	return nil
}

func TestLoginThenMyTickets(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("password") != "s3cret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "ok"})
	})
	mux.HandleFunc("/me/tickets", func(w http.ResponseWriter, r *http.Request) {
		if ck, err := r.Cookie("session"); err != nil || ck.Value != "ok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		io.WriteString(w, "My tickets")
	})
	site := httptest.NewServer(mux)
	defer site.Close()
	run := func(pass string) error {
		jar, _ := cookiejar.New(nil)
		c := &http.Client{Jar: jar, Timeout: time.Second}
		if err := Login(c, site.URL, func(string) (string, error) { return pass, nil }); err != nil {
			return err
		}
		return Probe(c, site.URL, []Step{{Path: "/me/tickets", Want: "My tickets", Max: time.Second}})
	}
	if err := run("s3cret"); err != nil {
		t.Fatal(err)
	}
	if err := run("wrong"); err == nil || strings.Contains(err.Error(), "wrong") {
		t.Fatalf("%v", err)
	}
}
