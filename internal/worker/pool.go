package worker

import (
	"context"
	"log"
	"math/rand"
	"time"

	"github.com/sitaram/go-task-queue/internal/store"
)

type Pool struct{
	n int
}
func NewPool(n int) *Pool{
	return &Pool{n:n}
}
type Source interface{
	Chan() <-chan *store.Task
}

type StatusSink interface {
	SetStatus(id string, s store.Status)
}

func (p * Pool) Start(ctx context.Context, src Source, sink StatusSink){
	for i:=0;i<p.n;i++{
		go func(id int){
			for{
				select{
				case <- ctx.Done():
					return
				case t, ok := <-src.Chan():
					if !ok{
						return
					}
					sink.SetStatus(t.ID, store.StatusRunning)

					time.Sleep(time.Duration(200+rand.Intn(600)) * time.Millisecond)

					if rand.Intn(10) == 0{
						log.Printf("[worker %d] task %s failed", id, t.ID)
						sink.SetStatus(t.ID, store.StatusFailed)
						continue
					}
					sink.SetStatus(t.ID, store.StatusDone)
					log.Printf("[worker %d] task %s done", id, t.ID)

				}
			}
		}(i)
	}
}