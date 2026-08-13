package main

type Job[T any] struct {
	ID      string
	Payload T
}

type TaskProcessor[T any] interface {
	Process(payload T) error
}