package main

import (
	"fmt"
	"sync"
	"time"
)

type SearchResult struct {
	HotelID int
}

func search(hotelID int) SearchResult {
	time.Sleep(500 * time.Millisecond)
	return SearchResult{HotelID: hotelID}
}

func searchHotels(
	dataCh <-chan int,
	search func(int) SearchResult,
) <-chan SearchResult {
	const workers = 3
	resultCh := make(chan SearchResult)
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for id := range dataCh {
				resultCh <- search(id)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()
	return resultCh
}

func main() {
	dataCh := make(chan int)
	go func() {
		defer close(dataCh)
		for id := 0; id <= 10; id++ {
			dataCh <- id
		}
	}()

	for result := range searchHotels(dataCh, search) {
		fmt.Println(result.HotelID)
	}
}
