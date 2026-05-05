package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cache.Add("key", []byte("value"))

	val, ok := cache.Get("key")
	if !ok {
		t.Errorf("expected key to exist")
	}

	if string(val) != "value" {
		t.Errorf("wrong value")
	}
}

func TestReapLoop(t *testing.T) {
	cache := NewCache(5 * time.Millisecond)

	cache.Add("key", []byte("value"))

	time.Sleep(10 * time.Millisecond)

	_, ok := cache.Get("key")
	if ok {
		t.Errorf("expected key to be deleted")
	}
}
