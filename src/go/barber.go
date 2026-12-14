package main

import (
	"log"
	"sync"
	"time"
)

const (
	waitingChairs = 3
	customerCount = 10
)

func runSleepingBarber(logger *log.Logger) {
	logger.Println("=== Barbeiro dorminhoco ===")
	waitingRoom := make(chan int, waitingChairs)

	var barber sync.WaitGroup
	barber.Add(1)
	go func() {
		defer barber.Done()
		for {
			logger.Println("[Barbeiro] dormindo/aguardando um cliente")
			customerID, open := <-waitingRoom
			if !open {
				logger.Println("[Barbeiro] barbearia fechada")
				return
			}

			logger.Printf("[Barbeiro] começou o corte do cliente %d (espera: %d/%d)",
				customerID, len(waitingRoom), waitingChairs)
			time.Sleep(45 * time.Millisecond)
			logger.Printf("[Barbeiro] terminou o corte do cliente %d", customerID)
		}
	}()

	var customers sync.WaitGroup
	for id := 1; id <= customerCount; id++ {
		customers.Add(1)
		go func(id int) {
			defer customers.Done()
			time.Sleep(time.Duration(id*8) * time.Millisecond)

			select {
			case waitingRoom <- id:
				logger.Printf("[Cliente %d] sentou na sala de espera (%d/%d)",
					id, len(waitingRoom), waitingChairs)
			default:
				logger.Printf("[Cliente %d] sala cheia; foi embora", id)
			}
		}(id)
	}

	customers.Wait()
	close(waitingRoom)
	barber.Wait()
	logger.Println("Barbeiro dorminhoco encerrado.")
}
