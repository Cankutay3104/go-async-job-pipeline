package main

import (
	"fmt"
	"strings"
	"time"
)

type LogProcessor struct {}
func (lp LogProcessor) Process(payload string) error {
	if strings.Contains(payload, "ERROR") {
		return fmt.Errorf("invalid log payload: %s", payload)
	}
	time.Sleep(50 * time.Millisecond)
	return nil
}

func main() {
	logProcessor := LogProcessor{}
	
	pipeline := NewPipeline(3, 10, logProcessor)
	
	pipeline.Start()
	
	pipeline.Submit(Job[string]{
		ID: "job-1",
		Payload: "INFO: System started successfully.",
	})
	pipeline.Submit(Job[string]{
		ID: "job-2",
		Payload: "ERROR: System was unable to start.",
	})
	pipeline.Submit(Job[string]{
		ID: "job-3",
		Payload: "ERROR: System was unable to start.",
	})
	pipeline.Submit(Job[string]{
		ID: "job-4",
		Payload: "INFO: System started successfully.",
	})
	pipeline.Submit(Job[string]{
		ID: "job-5",
		Payload: "ERROR: System was unable to start.",
	})
	
	pipeline.Shutdown()

	processed, failed, errors := pipeline.GetMetrics()
	fmt.Println("\tPipeline Execution Results:")
	fmt.Printf("Successfully processed: %d\n", processed)
	fmt.Printf("Failed to process: %d\n", failed)

	if len(errors) > 0 {
		fmt.Println("Error Logs:")
		for i, log := range errors {
			fmt.Printf("%d. %s\n", i+1, log)
		}
	}
}