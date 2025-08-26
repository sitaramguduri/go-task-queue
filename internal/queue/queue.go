package queue

import "github.com/sitaram/go-task-queue/internal/store"



type Queue struct {
	ch chan *store.Task
}

func New(cap int) *Queue { return &Queue{ch: make(chan *store.Task, cap)} }

func (q *Queue) Push(v *store.Task)   { q.ch <- v }
func (q *Queue) Chan() <-chan *store.Task { return q.ch }
func (q *Queue) Close()               { close(q.ch) }
