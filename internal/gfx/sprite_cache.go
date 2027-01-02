package gfx

import (
	"container/list"

	"github.com/hajimehoshi/ebiten/v2"
)

// PaperDollCacheCap bounds the shared PaperDollComposer sprite cache. Multiple
// NPCs (4 directions x idle/talk/walk frames + rig offsets) plus the player
// comfortably fit inside 1024 entries; least-recently-used eviction replaces
// the old "clear everything past 512" policy that caused recomposition thrash.
const PaperDollCacheCap = 1024

type spriteLRUEntry struct {
	key string
	img *ebiten.Image
}

// spriteLRU is a small deterministic least-recently-used cache keyed by the
// rendered sprite key. Evicted images are simply dropped from the map so the
// GC can reclaim them once no draw list entry references them.
type spriteLRU struct {
	cap   int
	order *list.List // front = most recently used, back = least recently used
	items map[string]*list.Element
}

func newSpriteLRU(capacity int) *spriteLRU {
	if capacity <= 0 {
		capacity = 1
	}
	return &spriteLRU{
		cap:   capacity,
		order: list.New(),
		items: make(map[string]*list.Element),
	}
}

func (c *spriteLRU) Len() int {
	if c == nil {
		return 0
	}
	return len(c.items)
}

func (c *spriteLRU) Get(key string) (*ebiten.Image, bool) {
	if c == nil {
		return nil, false
	}
	el, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*spriteLRUEntry).img, true
}

func (c *spriteLRU) Put(key string, img *ebiten.Image) {
	if c == nil {
		return
	}
	if el, ok := c.items[key]; ok {
		el.Value.(*spriteLRUEntry).img = img
		c.order.MoveToFront(el)
		return
	}
	el := c.order.PushFront(&spriteLRUEntry{key: key, img: img})
	c.items[key] = el
	for c.order.Len() > c.cap {
		back := c.order.Back()
		if back == nil {
			break
		}
		c.order.Remove(back)
		entry := back.Value.(*spriteLRUEntry)
		delete(c.items, entry.key)
	}
}

func (c *spriteLRU) Contains(key string) bool {
	if c == nil {
		return false
	}
	_, ok := c.items[key]
	return ok
}

// Keys returns cached keys from least-recently-used to most-recently-used.
func (c *spriteLRU) Keys() []string {
	if c == nil {
		return nil
	}
	out := make([]string, 0, len(c.items))
	for el := c.order.Back(); el != nil; el = el.Prev() {
		out = append(out, el.Value.(*spriteLRUEntry).key)
	}
	return out
}
