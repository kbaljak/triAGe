package ui

import "testing"

func TestTildePath(t *testing.T) {
	cases := []struct{ dir, home, want string }{
		{"/home/u", "/home/u", "~"},
		{"/home/u/proj", "/home/u", "~/proj"},
		{"/home/user2", "/home/u", "/home/user2"},
		{"/tmp", "/home/u", "/tmp"},
		{"/tmp", "", "/tmp"},
	}
	for _, c := range cases {
		if got := tildePath(c.dir, c.home); got != c.want {
			t.Errorf("tildePath(%q, %q) = %q, want %q", c.dir, c.home, got, c.want)
		}
	}
}

func TestDirEscapes(t *testing.T) {
	got := dirEscapes("/home/u/my proj", "box", "/home/u")
	want := "\x1b]7;file://box/home/u/my%20proj\x07\x1b]0;~/my proj\x07"
	if got != want {
		t.Errorf("dirEscapes = %q, want %q", got, want)
	}
}
