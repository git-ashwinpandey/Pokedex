package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	key1 := "key1"
	val1 := []byte("value1")
	cache.Add(key1, val1)
	
	retrievedVal, ok := cache.Get(key1)
	if !ok {
		t.Errorf("Expected to find key %s in cache", key1)
	}
	if string(retrievedVal) != string(val1) {
		t.Errorf("Expected value %s, got %s", val1, retrievedVal)
	}

	// Test non-existent key
	_, ok = cache.Get("nonexistent")
	if ok {
		t.Errorf("Did not expect to find nonexistent key in cache")
	}
}

func TestReapLoop(t *testing.T) {
	const baseInterval = 10 * time.Millisecond
	cache := NewCache(baseInterval)
	
	key1 := "key1"
	val1 := []byte("value1")
	cache.Add(key1, val1)

	time.Sleep(baseInterval + 5*time.Millisecond)
	
	_, ok := cache.Get(key1)
	if ok {
		t.Errorf("Expected key %s to be reaped from cache", key1)
	}
}