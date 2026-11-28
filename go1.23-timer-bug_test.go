package main

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

// Test having a large number of goroutines wake up a ticker simultaneously.
// This used to trigger a crash when run under x/tools/cmd/stress.
func TestMultiWakeupTicker(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}

	goroutines := runtime.GOMAXPROCS(0) * 10
	fmt.Println("goroutines:", goroutines)
	timer := time.NewTicker(time.Nanosecond)
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range 100000 {
				select {
				case <-timer.C:
				case <-time.After(time.Nanosecond):
				}
			}
		}()
	}
	wg.Wait()
}

// Test having a large number of goroutines wake up a timer simultaneously.
// This used to trigger a crash when run under x/tools/cmd/stress.
func TestMultiWakeupTimer(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}

	goroutines := runtime.GOMAXPROCS(0) * 10
	fmt.Println("goroutines:", goroutines)
	timer := time.NewTimer(time.Nanosecond)
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range 10000 {
				select {
				case <-timer.C:
				default:
				}
				timer.Reset(time.Nanosecond)
			}
		}()
	}
	wg.Wait()
}
