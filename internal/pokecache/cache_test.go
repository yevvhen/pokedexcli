package pokecache

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

type entry struct {
	key string
	val []byte
}

func TestAddThenGet(t *testing.T) {
	cases := []struct {
		name      string
		adds      []entry
		key       string
		wantValue []byte
		wantFound bool
	}{
		{
			name:      "Check regular Add then Get",
			adds:      []entry{{key: "status", val: []byte("succeeded")}},
			key:       "status",
			wantValue: []byte("succeeded"),
			wantFound: true,
		},
		{
			name:      "Check empty Add then Get",
			adds:      []entry{},
			key:       "status",
			wantValue: nil,
			wantFound: false,
		},
		{
			name:      "Check multiple Add then Get",
			adds:      []entry{{key: "status", val: []byte("succeeded")}, {key: "name", val: []byte("bob")}},
			key:       "status",
			wantValue: []byte("succeeded"),
			wantFound: true,
		},
		{
			name:      "Check re-Add then Get",
			adds:      []entry{{key: "status", val: []byte("succeeded")}, {key: "name", val: []byte("bob")}, {key: "status", val: []byte("failed")}},
			key:       "status",
			wantValue: []byte("failed"),
			wantFound: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cache := NewCache(time.Second * 5)
			for _, e := range c.adds {
				cache.Add(e.key, e.val)
			}

			cacheValue, found := cache.Get(c.key)
			expectedCacheValue := c.wantValue

			diff := cmp.Diff(found, c.wantFound)
			if diff != "" {
				t.Errorf("%s: found = %v, want %v", c.key, found, c.wantFound)
			}
			diff = cmp.Diff(cacheValue, expectedCacheValue)
			if diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestAddThenCache(t *testing.T) {
	cases := []struct {
		name    string
		adds    []entry
		timeout time.Duration
	}{
		{
			name:    "Check cached Add then Get",
			adds:    []entry{{key: "status", val: []byte("succeeded")}},
			timeout: time.Millisecond * 5,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cache := NewCache(c.timeout)
			for _, e := range c.adds {
				cache.Add(e.key, e.val)

				cacheValue, found := cache.Get(e.key)
				diff := cmp.Diff(found, true)
				if diff != "" {
					t.Errorf("%s: found = %v, want %v", e.key, found, false)
				}
				diff = cmp.Diff(cacheValue, e.val)
				if diff != "" {
					t.Error(diff)
				}

				time.Sleep(c.timeout * 2)

				cacheValue, found = cache.Get(e.key)
				diff = cmp.Diff(found, false)
				if diff != "" {
					t.Errorf("%s: found = %v, want %v", e.key, found, false)
				}
				diff = cmp.Diff(cacheValue, []byte(nil))
				if diff != "" {
					t.Error(diff)
				}
			}
		})
	}
}
