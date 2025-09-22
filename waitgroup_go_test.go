package main_test

import (
	"fmt"
	"sync"
	"testing"
)

func TestSyncWaitGroupGo(t *testing.T) {
	t.Run("launching the goroutine using the old declaration", func(t *testing.T) {
		var wg sync.WaitGroup

		for i := range 10 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				fmt.Println("->", i)
			}()
		}

		wg.Wait()
	})

	t.Run("launching goroutines with the new WaitGroup.Go", func(t *testing.T) {
		var wg sync.WaitGroup

		for i := range 10 {
			wg.Go(func() {
				fmt.Println("->", i)
			})
		}

		wg.Wait()
	})
}
