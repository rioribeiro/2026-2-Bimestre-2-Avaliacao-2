package main

import (
	"log"
	"sync"
	"time"
)

const (
	philosopherCount = 5
	mealCount        = 3
)

func runDiningPhilosophers(logger *log.Logger) {
	logger.Println("=== Jantar dos filósofos ===")

	forks := make([]chan struct{}, philosopherCount)
	for i := range forks {
		forks[i] = make(chan struct{}, 1)
		forks[i] <- struct{}{}
	}

	// No máximo quatro filósofos podem disputar garfos ao mesmo tempo.
	room := make(chan struct{}, philosopherCount-1)
	var philosophers sync.WaitGroup

	for id := 0; id < philosopherCount; id++ {
		philosophers.Add(1)
		go func(id int) {
			defer philosophers.Done()
			leftFork := id
			rightFork := (id + 1) % philosopherCount

			for meal := 1; meal <= mealCount; meal++ {
				logger.Printf("[Filósofo %d] pensando", id+1)
				time.Sleep(shortPause(id, meal))

				room <- struct{}{}
				<-forks[leftFork]
				<-forks[rightFork]
				logger.Printf("[Filósofo %d] começou a comer (%d/%d)", id+1, meal, mealCount)
				time.Sleep(shortPause(meal, id))
				forks[rightFork] <- struct{}{}
				forks[leftFork] <- struct{}{}
				<-room
				logger.Printf("[Filósofo %d] terminou de comer (%d/%d)", id+1, meal, mealCount)
			}
		}(id)
	}

	philosophers.Wait()
	logger.Println("Jantar dos filósofos encerrado.")
}

func shortPause(first, second int) time.Duration {
	return time.Duration(10+((first+second)%4)*5) * time.Millisecond
}
