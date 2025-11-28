package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {

	repeatFn := func(done <-chan interface{}, fn func() interface{}) <-chan interface{} {
		valueStream := make(chan interface{})
		go func() {
			defer close(valueStream)
			for {
				select {
				case <-done:
					return
				case valueStream <- fn():
				}
			}
		}()
		return valueStream
	}

	toInt := func(done <-chan interface{}, valueStream <-chan interface{}) <-chan int {
		intStream := make(chan int)
		go func() {
			defer close(intStream)
			for v := range valueStream {
				select {
				case <-done:
					return
				case intStream <- v.(int):
				}
			}
		}()
		return intStream
	}

	primeFinder := func(done <-chan interface{}, intStream <-chan int) <-chan interface{} {
		primeStream := make(chan interface{})
		go func() {
			defer close(primeStream)
			for integer := range intStream {
				fmt.Printf("[primeFinder] intStream: %d\n", integer)
				//integer -= 1
				prime := true
				for divisor := integer - 1; divisor > 1; divisor-- {
					if integer%divisor == 0 {
						prime = false
						break
					}
				}

				if prime {
					select {
					case <-done:
						return
					case primeStream <- integer:
						fmt.Printf("[primeFinder] prime integer : %d\n", integer)
					}
				}
			}
		}()
		return primeStream
	}

	take := func(done <-chan interface{}, valueStream <-chan interface{}, num int) <-chan interface{} {
		takeStream := make(chan interface{})
		go func() {
			defer close(takeStream)
			for i := 0; i < num; i++ {
				select {
				case <-done:
					return
				case takeStream <- <-valueStream:

				}
			}
		}()
		return takeStream
	}

	fanIn := func(done <-chan interface{}, channels ...<-chan interface{}) <-chan interface{} {
		var wg sync.WaitGroup
		multiplexedStream := make(chan interface{})

		multiplex := func(c <-chan interface{}) {
			defer wg.Done()
			for i := range c {
				fmt.Printf("[fanin] channel value: %d\n", i)
				select {
				case <-done:
					return
				case multiplexedStream <- i:
				}
			}
		}

		wg.Add(len(channels))
		for _, c := range channels {
			go multiplex(c)
		}

		go func() {
			wg.Wait()
			close(multiplexedStream)
		}()

		return multiplexedStream
	}

	//
	done := make(chan interface{})
	defer close(done)

	start := time.Now()

	rand := func() interface{} { return rand.Intn(100) }
	//rand := func() interface{} { return 11 }
	randIntStream := toInt(done, repeatFn(done, rand))

	//numFinders := runtime.NumCPU()
	numFinders := 1
	fmt.Printf("Spinning up %d prime finders. \n", numFinders)
	finders := make([]<-chan interface{}, numFinders)
	fmt.Println("Primes:")

	// fan-out
	for i := 0; i < numFinders; i++ {
		//finders[i] = primeFinder(done, randIntStream)
		finders[i] = primeFinder(done, randIntStream)
	}

	// fan-in
	//for prime := range take(done, fanIn(done, finders...), 10) {
	for prime := range take(done, fanIn(done, finders...), 1) {
		fmt.Printf("\t [main] take: %d\n", prime)
	}

	fmt.Printf("Search took: %v", time.Since(start))

}
