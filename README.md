# 🚀 `go-async-job-pipeline`

A high-performance, thread-safe asynchronous job processing engine built with Go. This project demonstrates modern Go concurrency patterns, worker-pool orchestration, generic data pipelines, and data-race-free state management using language primitives without third-party dependencies.

---

## 🌟 Key Architectural Features

- **Generic Job Pipeline (`Job[T]`):** Leverages Go Generics (`[T any]`) to process dynamic payloads (e.g., log entries, data records, payloads) using a unified pipeline engine.
- **Worker Pool Pattern:** Pre-allocates a fixed pool of concurrent worker Goroutines to safely drain work queues without overwhelming system memory.
- **Thread-Safe Metrics (`sync.Mutex`):** Eliminates data races by synchronizing concurrent state mutation (`processedCount`, `failedCount`, and `errorLog`) across parallel worker routines.
- **Lifecycle Management (`sync.WaitGroup`):** Implements thread synchronization to block execution cleanly until all worker routines drain the buffer and shut down.
- **Buffered Channels:** Uses Go channels (`chan Job[T]`) for asynchronous non-blocking job submission and safe task distribution.
- **Decoupled Interfaces (`TaskProcessor[T]`):** Implements clean architecture by isolating pipeline execution logic from concrete task implementations via implicit interfaces.

---

## 📁 Project Structure

```text
go-async-job-pipeline/
├── job.go # Generic Job[T] struct and TaskProcessor[T] interface
├── metrics.go # Thread-safe MetricsTracker using sync.Mutex
├── worker.go # Concurrent StartWorker receiver loop logic
├── pipeline.go # Pipeline[T] orchestrator, constructor, and WaitGroup
├── main.go # LogProcessor implementation and pipeline execution demo
├── go.mod # Go module definition
└── README.md # Documentation
```

---

## 🛠️ Getting Started

### Prerequisites

- **Go:** Version `1.22` or higher installed on your machine.

### Installation & Execution

1. Clone the repository:

```bash
git clone https://github.com/Cankutay3104/go-async-job-pipeline.git
cd go-async-job-pipeline

```

2. Run the application:

```bash
go run .

```

---

## 📊 Sample Execution Output

```text
    Pipeline Execution Results:
Successfully processed: 2
Failed to process: 3

Error Logs:
1. invalid log payload: ERROR: System was unable to start.
2. invalid log payload: ERROR: System was unable to start.
3. invalid log payload: ERROR: System was unable to start.
```

---

## 🧬 Conceptual Architecture

```text
                    +------------------------------------+
                    |        Producer (main)             |
                    +------------------------------------+
                                      |
                               Submit(Job[T])
                                      v
                    +------------------------------------+
                    |    jobChan (Buffered Channel)      |
                    +------------------------------------+
                                 /    |    \
                       +--------+     |     +--------+
                       |              |              |
                       v              v              v
                 +-----------+  +-----------+  +-----------+
                 | Worker #0 |  | Worker #1 |  | Worker #2 |  (Goroutines)
                 +-----------+  +-----------+  +-----------+
                       |              |              |
                       +--------+     |     +--------+
                                \     |    /
                                      v
                    +------------------------------------+
                    |  MetricsTracker (sync.Mutex Lock)  |
                    +------------------------------------+

```

---

## 📜 License

Distributed under the MIT License. Feel free to fork and adapt for learning or backend service integration.
