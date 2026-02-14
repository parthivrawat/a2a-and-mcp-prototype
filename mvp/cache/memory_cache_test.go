package cache

import (
	"testing"
	"time"
)

func TestMemoryCache_GetSet(t *testing.T) {
	c := NewMemoryCache(10)
	if c.Size() != 0 {
		t.Fatal("initial size not 0")
	}
	c.Set("k1", "v1", time.Minute)
	if v, ok := c.Get("k1"); !ok || v != "v1" {
		t.Fatalf("Get k1: want v1, true; got %q, %v", v, ok)
	}
	if c.Size() != 1 {
		t.Fatalf("size want 1, got %d", c.Size())
	}
	m := c.Metrics()
	if m.Hits != 1 || m.Misses != 0 {
		t.Fatalf("metrics want 1 hit 0 miss, got %+v", m)
	}
	if _, ok := c.Get("missing"); ok {
		t.Fatal("expected miss for missing key")
	}
	if c.Metrics().Misses != 1 {
		t.Fatalf("expected 1 miss, got %d", c.Metrics().Misses)
	}
}

func TestMemoryCache_TTL(t *testing.T) {
	c := NewMemoryCache(10)
	c.Set("k", "v", 10*time.Millisecond)
	if v, ok := c.Get("k"); !ok || v != "v" {
		t.Fatalf("immediate Get: want v, true; got %q, %v", v, ok)
	}
	time.Sleep(15 * time.Millisecond)
	if _, ok := c.Get("k"); ok {
		t.Fatal("expected miss after TTL")
	}
	if c.Size() != 0 {
		t.Fatalf("size after expiry want 0, got %d", c.Size())
	}
}

func TestMemoryCache_Eviction(t *testing.T) {
	c := NewMemoryCache(3)
	c.Set("a", "1", time.Minute)
	c.Set("b", "2", time.Minute)
	c.Set("c", "3", time.Minute)
	if c.Size() != 3 {
		t.Fatalf("size want 3, got %d", c.Size())
	}
	c.Set("d", "4", time.Minute)
	if c.Size() != 3 {
		t.Fatalf("after eviction size want 3, got %d", c.Size())
	}
	// Oldest (first inserted) should be evicted: "a"
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected a to be evicted")
	}
	if v, ok := c.Get("d"); !ok || v != "4" {
		t.Fatalf("Get d: want 4, true; got %q, %v", v, ok)
	}
}

func TestMemoryCache_Clear(t *testing.T) {
	c := NewMemoryCache(5)
	c.Set("x", "y", time.Minute)
	c.Get("x")
	c.Clear()
	if c.Size() != 0 {
		t.Fatalf("after clear size want 0, got %d", c.Size())
	}
	m := c.Metrics()
	if m.Hits != 0 || m.Misses != 0 {
		t.Fatalf("after clear metrics want 0,0 got %d,%d", m.Hits, m.Misses)
	}
	if _, ok := c.Get("x"); ok {
		t.Fatal("expected miss after clear")
	}
}
