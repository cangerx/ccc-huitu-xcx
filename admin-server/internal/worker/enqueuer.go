package worker

import (
	"github.com/hibiken/asynq"
)

// Enqueuer 封装 asynq client，供 HTTP handler 入队任务
type Enqueuer struct {
	client *asynq.Client
}

func NewEnqueuer(redisAddr, redisPassword string, redisDB int) *Enqueuer {
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})
	return &Enqueuer{client: client}
}

func (e *Enqueuer) EnqueueAIGenerate(taskID uint) error {
	task, err := NewAIGenerateTask(taskID)
	if err != nil {
		return err
	}
	_, err = e.client.Enqueue(task)
	return err
}

func (e *Enqueuer) Close() error {
	return e.client.Close()
}
