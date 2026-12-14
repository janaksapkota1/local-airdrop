package node

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/janak/homedrop/internal/transfer"
)

// fakeClipboard stands in for the system clipboard.
type fakeClipboard struct {
	mu     sync.Mutex
	text   string
	writes []string
}

func (c *fakeClipboard) Read() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.text == "" {
		return "", errors.New("empty")
	}
	return c.text, nil
}

func (c *fakeClipboard) Write(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.text = text
	c.writes = append(c.writes, text)
	return nil
}

// copy simulates the user copying text on that device.
func (c *fakeClipboard) copy(text string) {
	c.mu.Lock()
	c.text = text
	c.mu.Unlock()
}

func (c *fakeClipboard) get() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.text
}

func (c *fakeClipboard) writeLog() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.writes...)
}

func startClipNode(t *testing.T, ctx context.Context, name string, clip Clipboard) *Node {
	t.Helper()
	dir := t.TempDir()
	n, err := Start(ctx, Config{
		DataDir:       dir,
		Port:          40000 + rand.IntN(20000),
		Defaults:      Settings{Name: name, DownloadDir: filepath.Join(dir, "dl")},
		Clipboard:     clip,
		ClipboardPoll: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func setClipSync(t *testing.T, n *Node, on bool) {
	t.Helper()
	s := n.State().Settings
	s.ClipboardSync = on
	if _, err := n.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
}

// pair makes a and b trust each other by sending one accepted chat message.
func pair(t *testing.T, a, b *Node) {
	t.Helper()
	autoAccept(b)
	aid, bid := a.Self().ID, b.Self().ID
	waitFor(t, "discovery", func() bool { _, ok := a.peer(bid); _, ok2 := b.peer(aid); return ok && ok2 })
	if err := a.SendChat(bid, "pair"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "pairing", func() bool { return a.trust.Trusted(bid) && b.trust.Trusted(aid) })
	waitFor(t, "peer list shows trust", func() bool { p, _ := a.peer(bid); return p.Trusted })
}

// clipEvents collects "clipboard" events from n.
func clipEvents(n *Node) func() []ClipEvent {
	ch, _ := n.Subscribe()
	var mu sync.Mutex
	var got []ClipEvent
	go func() {
		for e := range ch {
			if e.Type == "clipboard" {
				var c ClipEvent
				_ = json.Unmarshal(e.Data.(json.RawMessage), &c)
				mu.Lock()
				got = append(got, c)
				mu.Unlock()
			}
		}
	}()
	return func() []ClipEvent {
		mu.Lock()
		defer mu.Unlock()
		return append([]ClipEvent(nil), got...)
	}
}

func TestClipboardSyncBothWays(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ca, cb := &fakeClipboard{}, &fakeClipboard{}
	a, b := startClipNode(t, ctx, "alice", ca), startClipNode(t, ctx, "bob", cb)
	pair(t, a, b)
	bEvents := clipEvents(b)
	setClipSync(t, a, true)
	setClipSync(t, b, true)
	time.Sleep(100 * time.Millisecond) // let both watchers take their baseline

	ca.copy("https://example.com/from-alice")
	waitFor(t, "alice's copy on bob's clipboard", func() bool { return cb.get() == "https://example.com/from-alice" })
	waitFor(t, "clipboard event on bob", func() bool { return len(bEvents()) == 1 })
	if e := bEvents()[0]; e.FromID != a.Self().ID || e.FromName != "alice" || e.Text != "https://example.com/from-alice" {
		t.Fatalf("unexpected event: %+v", e)
	}

	// Bob's watcher now sees the new text; it must not be sent back to alice.
	time.Sleep(300 * time.Millisecond)
	if w := ca.writeLog(); len(w) != 0 {
		t.Fatalf("clip was echoed back to alice: %q", w)
	}

	cb.copy("bob's reply")
	waitFor(t, "bob's copy on alice's clipboard", func() bool { return ca.get() == "bob's reply" })
	time.Sleep(300 * time.Millisecond)
	if w := cb.writeLog(); len(w) != 1 {
		t.Fatalf("bob's clipboard should have been written once, got %q", w)
	}

	// Copying the same text again is not a change and is not re-sent;
	// copying earlier text after something else is.
	ca.copy("https://example.com/from-alice")
	waitFor(t, "re-copied text synced", func() bool { return cb.get() == "https://example.com/from-alice" })
	if w := cb.writeLog(); len(w) != 2 {
		t.Fatalf("want 2 writes on bob, got %q", w)
	}
}

func TestClipboardNotSentWhenOff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ca, cb := &fakeClipboard{}, &fakeClipboard{}
	a, b := startClipNode(t, ctx, "alice", ca), startClipNode(t, ctx, "bob", cb)
	pair(t, a, b)

	// Off on the sender: nothing is read or sent.
	ca.copy("secret")
	if _, err := a.LocalClipboard("secret"); !errors.Is(err, ErrClipboardOff) {
		t.Fatalf("want ErrClipboardOff, got %v", err)
	}

	// Off on the receiver: it refuses, and its clipboard is untouched.
	setClipSync(t, a, true)
	err := a.client.SendClipboard(context.Background(),
		transfer.Target{ID: b.Self().ID, Addr: peerAddr(t, a, b)}, transfer.Clip{SenderName: "alice", Text: "hi"})
	if !errors.Is(err, transfer.ErrClipboardOff) {
		t.Fatalf("want transfer.ErrClipboardOff, got %v", err)
	}
	if n, err := a.LocalClipboard("hello"); err != nil || n != 1 {
		t.Fatalf("LocalClipboard = %d, %v; want sent to 1 device", n, err)
	}
	time.Sleep(300 * time.Millisecond)
	if w := cb.writeLog(); len(w) != 0 {
		t.Fatalf("bob has sync off but got %q", w)
	}
}

func TestClipboardRequiresPairing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ca, cb := &fakeClipboard{}, &fakeClipboard{}
	a, b := startClipNode(t, ctx, "alice", ca), startClipNode(t, ctx, "bob", cb)
	setClipSync(t, a, true)
	setClipSync(t, b, true)
	bid := b.Self().ID
	waitFor(t, "discovery", func() bool { _, ok := a.peer(bid); return ok })

	// Unpaired devices are skipped when sending...
	if n, err := a.LocalClipboard("not for strangers"); err != nil || n != 0 {
		t.Fatalf("LocalClipboard = %d, %v; want 0 devices", n, err)
	}
	// ...and refused when receiving.
	err := a.client.SendClipboard(context.Background(),
		transfer.Target{ID: bid, Addr: peerAddr(t, a, b)}, transfer.Clip{SenderName: "alice", Text: "sneaky"})
	if !errors.Is(err, transfer.ErrNotPaired) {
		t.Fatalf("want ErrNotPaired, got %v", err)
	}
	if w := cb.writeLog(); len(w) != 0 {
		t.Fatalf("unpaired device wrote bob's clipboard: %q", w)
	}
}

func TestClipboardExistingContentNotSentOnEnable(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ca, cb := &fakeClipboard{}, &fakeClipboard{}
	a, b := startClipNode(t, ctx, "alice", ca), startClipNode(t, ctx, "bob", cb)
	pair(t, a, b)
	setClipSync(t, b, true)

	ca.copy("copied long before sync was turned on")
	setClipSync(t, a, true)
	time.Sleep(300 * time.Millisecond)
	if w := cb.writeLog(); len(w) != 0 {
		t.Fatalf("old clipboard content was sent: %q", w)
	}
	ca.copy("new")
	waitFor(t, "new copy synced", func() bool { return cb.get() == "new" })
}

func TestClipboardTooLarge(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := startClipNode(t, ctx, "alice", nil)
	setClipSync(t, a, true)
	if _, err := a.LocalClipboard(strings.Repeat("x", transfer.MaxClipText+1)); err == nil {
		t.Fatal("oversized clipboard should be rejected")
	}
	if n, err := a.LocalClipboard(""); err != nil || n != 0 {
		t.Fatalf("empty clipboard: %d, %v", n, err)
	}
}

func peerAddr(t *testing.T, from, to *Node) string {
	t.Helper()
	p, ok := from.peer(to.Self().ID)
	if !ok {
		t.Fatal("peer not visible")
	}
	return p.Addr
}
