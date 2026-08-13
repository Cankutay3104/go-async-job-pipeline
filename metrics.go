package main

import (
	"sync"
)

type MetricsTracker struct {
	mutex sync.Mutex
	processedCount int
	failedCount int
	errorLog []string
}

func (m *MetricsTracker) IncProcessed() {
	m.mutex.Lock()
	m.processedCount++
	defer m.mutex.Unlock()
}

func (m *MetricsTracker) IncFailed(err error) {
	m.mutex.Lock()
	m.failedCount++
	m.errorLog = append(m.errorLog, err.Error())
	defer m.mutex.Unlock()
}

func (m *MetricsTracker) GetStats() (int, int, []string){
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.processedCount, m.failedCount, m.errorLog
}