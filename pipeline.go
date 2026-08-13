package main

import "sync"

type Pipeline[T any] struct {
	jobChan chan Job[T]
	processor TaskProcessor[T]
	metrics *MetricsTracker
	wg sync.WaitGroup
	workerCount int
}

func NewPipeline[T any](workerCount int, bufferSize int, processor TaskProcessor[T]) *Pipeline[T] {
	return &Pipeline[T]{
		jobChan: make(chan Job[T], bufferSize),
		processor: processor,
		metrics: &MetricsTracker{},
		wg: sync.WaitGroup{},
		workerCount: workerCount,
	}
}

func (pipeline *Pipeline[T]) Start() {
	for i := 0; i < pipeline.workerCount; i++ {
		pipeline.wg.Add(1)
		go StartWorker(i, pipeline.jobChan, pipeline.processor, pipeline.metrics, &pipeline.wg)
	}
}

func (pipeline *Pipeline[T]) Submit(job Job[T]) {
	pipeline.jobChan <- job
}

func (pipeline *Pipeline[T]) Shutdown() {
	close(pipeline.jobChan)
	pipeline.wg.Wait()
}

func (pipeline *Pipeline[T]) GetMetrics() (int, int, []string) {
	return pipeline.metrics.GetStats()
}