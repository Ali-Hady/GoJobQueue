package engine

import (
	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

type QueueManager struct {
	queue queue.JobQueue
}

func NewQueueManager(q queue.JobQueue) *QueueManager {
	return &QueueManager{
		queue: q,
	}
}

//func (qm *QueueManager) Claim
