package node

import (
	"context"
	"errors"
	"time"

	"github.com/janak/homedrop/internal/transfer"
)

// Clipboard sync: when Settings.ClipboardSync is on, text copied on this
// device is pushed to every paired device that is online, and text pushed by
// a paired device is put on this device's clipboard.
//
// Loops are avoided by remembering the last synced text (clipLast): text that
// equals it is neither sent again nor applied again. So when a received clip
// is written to the system clipboard and the watcher then sees it as "new",
// it is not echoed back.
//
// Where the system clipboard is reachable from Go (the Linux daemon), Config.
// Clipboard reads and writes it. On Android the app does that instead: it
// calls LocalClipboard when the user copies something and writes the text
// from "clipboard" events.

// Clipboard is access to the system clipboard (text only).
type Clipboard interface {
	Read() (string, error)
	Write(text string) error
}

// ErrClipboardOff is returned when clipboard sync is turned off.
var ErrClipboardOff = errors.New("clipboard sync is turned off")

// ClipEvent is the data of a "clipboard" event: text from another device was
// put on this device's clipboard.
type ClipEvent struct {
	FromID   string    `json:"fromId"`
	FromName string    `json:"fromName"`
	Text     string    `json:"text"`
	Time     time.Time `json:"time"`
}

const defaultClipPoll = time.Second

// LocalClipboard reports text the user copied on this device. It is sent to
// every paired device that is online, unless it is the text that was synced
// last. It returns how many devices it was sent to.
func (n *Node) LocalClipboard(text string) (int, error) {
	if len(text) > transfer.MaxClipText {
		return 0, errors.New("clipboard text is too large to sync")
	}
	n.mu.Lock()
	if !n.settings.ClipboardSync {
		n.mu.Unlock()
		return 0, ErrClipboardOff
	}
	if text == "" || text == n.clipLast {
		n.mu.Unlock()
		return 0, nil
	}
	n.clipLast = text
	name := n.settings.Name
	n.mu.Unlock()

	clip := transfer.Clip{SenderName: name, Text: text, CopiedAt: time.Now()}
	sent := 0
	for _, p := range n.Peers() {
		if !p.Trusted {
			continue
		}
		sent++
		go func(p PeerView) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			// Best effort: a stale clipboard is not worth queueing for later.
			_ = n.client.SendClipboard(ctx, transfer.Target{ID: p.ID, Name: p.Name, Addr: p.Addr}, clip)
		}(p)
	}
	return sent, nil
}

// receiveClipboard is the transfer-server hook for clipboard text from a
// paired device. It returns false when clipboard sync is off.
func (n *Node) receiveClipboard(fromID string, c transfer.Clip) bool {
	n.mu.Lock()
	if !n.settings.ClipboardSync {
		n.mu.Unlock()
		return false
	}
	if c.Text == n.clipLast {
		n.mu.Unlock()
		return true
	}
	n.clipLast = c.Text
	n.emitLocked(Event{"clipboard", ClipEvent{FromID: fromID, FromName: c.SenderName, Text: c.Text, Time: time.Now()}})
	n.mu.Unlock()

	if n.cfg.Clipboard != nil {
		n.clipWrite.Lock() // keep writes in arrival order
		_ = n.cfg.Clipboard.Write(c.Text)
		n.clipWrite.Unlock()
	}
	return true
}

// watchClipboard polls Config.Clipboard while sync is on and reports changes.
// Whatever is on the clipboard when sync is turned on is not sent: only what
// is copied after that.
func (n *Node) watchClipboard(ctx context.Context) {
	every := n.cfg.ClipboardPoll
	if every <= 0 {
		every = defaultClipPoll
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	var seen string
	primed := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		n.mu.Lock()
		on := n.settings.ClipboardSync
		n.mu.Unlock()
		if !on {
			primed = false
			continue
		}
		text, err := n.cfg.Clipboard.Read()
		if err != nil {
			text = "" // empty, an image, or no display right now
		}
		if !primed {
			seen, primed = text, true
			continue
		}
		if text != seen {
			seen = text
			_, _ = n.LocalClipboard(text)
		}
	}
}
