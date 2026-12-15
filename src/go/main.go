package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ltime)
	scenario := "all"
	if len(os.Args) > 1 {
		scenario = os.Args[1]
	}

	switch scenario {
	case "all":
		runDiningPhilosophers(logger)
		runProducerConsumer(logger)
		runReadersWriters(logger)
		runSleepingBarber(logger)
	case "philosophers":
		runDiningPhilosophers(logger)
	case "producer-consumer":
		runProducerConsumer(logger)
	case "readers-writers":
		runReadersWriters(logger)
	case "barber":
		runSleepingBarber(logger)
	default:
		fmt.Fprintf(os.Stderr, "problema desconhecido: %s\n", scenario)
		fmt.Fprintln(os.Stderr, "opções: all, philosophers, producer-consumer, readers-writers, barber")
		os.Exit(2)
	}
}
