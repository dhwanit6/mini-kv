package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestStoreCRUD(t *testing.T) {
	s := NewStore()

	if _, ok := s.Get("missing"); ok {
		t.Fatalf("expected missing key to return ok=false")
	}

	s.Set("k1", "v1")
	val, ok := s.Get("k1")
	if !ok || val != "v1" {
		t.Fatalf("expected (v1, true), got (%q, %v)", val, ok)
	}

	s.Set("empty", "")
	val, ok = s.Get("empty")
	if !ok || val != "" {
		t.Fatalf("expected empty value to exist, got (%q, %v)", val, ok)
	}

	s.Set("k1", "v2")
	val, ok = s.Get("k1")
	if !ok || val != "v2" {
		t.Fatalf("expected overwrite (v2, true), got (%q, %v)", val, ok)
	}

	s.Delete("k1")
	if _, ok := s.Get("k1"); ok {
		t.Fatalf("expected deleted key to return ok=false")
	}

	s.Delete("never-existed")
}

func TestStoreConcurrentAccess(t *testing.T) {
	s := NewStore()
	const workers = 100
	const ops = 200

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("worker:%d", id)

			for j := 0; j < ops; j++ {
				want := fmt.Sprintf("val:%d:%d", id, j)
				s.Set(key, want)

				got, ok := s.Get(key)
				if !ok || got != want {
					t.Errorf("worker %d: expected (%q, true), got (%q, %v)", id, want, got, ok)
					return
				}

				s.Set("shared", want)
				s.Get("shared")

				if j%5 == 0 {
					s.Delete(key)
				}
			}
		}(i)
	}

	wg.Wait()
}