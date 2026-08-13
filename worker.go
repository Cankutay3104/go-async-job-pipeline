package main

import "sync"

func StartWorker[T any](
	id int,
	jobChan <-chan Job[T],
	processor TaskProcessor[T],
	metrics *MetricsTracker,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for job := range jobChan {
		err := processor.Process(job.Payload)
		if err == nil {
			metrics.IncProcessed()
		} else {
			metrics.IncFailed(err)
		}
	}

}