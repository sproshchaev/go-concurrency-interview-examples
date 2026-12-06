package main

import (
	"sync/atomic"
	"testing"
	"time"
)

func input(count int) <-chan int {
	ids := make(chan int, count)
	for i := 0; i < count; i++ {
		ids <- i
	}
	close(ids)
	return ids
}

func TestSearchCompletesWithThreeWorkers(t *testing.T) {
	var active atomic.Int32
	var maximum atomic.Int32
	started := make(chan int, 11)
	release := make(chan struct{})
	results := searchHotels(input(11), func(id int) SearchResult {
		count := active.Add(1)
		defer active.Add(-1)
		for old := maximum.Load(); count > old; old = maximum.Load() {
			if maximum.CompareAndSwap(old, count) {
				break
			}
		}
		started <- id
		<-release
		return SearchResult{HotelID: id}
	})
	observeInitialSearches(t, started)
	close(release)
	seen := make(map[int]int)
	for result := range results {
		seen[result.HotelID]++
	}
	if maximum.Load() != 3 || len(seen) != 11 {
		t.Fatalf("maximum workers %d, results %v", maximum.Load(), seen)
	}
	for i := 0; i < 11; i++ {
		if seen[i] != 1 {
			t.Fatalf("ID %d occurred %d times", i, seen[i])
		}
	}
}

func observeInitialSearches(t *testing.T, started <-chan int) {
	t.Helper()
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	for i := 0; i < 3; i++ {
		select {
		case <-started:
		case <-deadline.C:
			t.Error("three workers did not start")
			return
		}
	}
	select {
	case id := <-started:
		t.Errorf("fourth search started before release (ID %d)", id)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestSearchClosesWithEmptyInput(t *testing.T) {
	results := searchHotels(input(0), func(id int) SearchResult {
		t.Error("search called for empty input")
		return SearchResult{HotelID: id}
	})
	if result, ok := <-results; ok {
		t.Fatalf("unexpected result: %+v", result)
	}
}
