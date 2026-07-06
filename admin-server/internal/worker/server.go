package worker

import (
	"github.com/hibiken/asynq"
)

// Server 封装 asynq worker server 的启动
type Server struct {
	srv *asynq.Server
	mux *asynq.ServeMux
}

func NewServer(redisAddr, redisPassword string, redisDB int, aiHandler *AIGenerateHandler) *Server {
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr, Password: redisPassword, DB: redisDB},
		asynq.Config{
			Concurrency: 10, // 并发处理的任务数
		},
	)

	mux := asynq.NewServeMux()
	mux.HandleFunc(TypeAIGenerate, aiHandler.ProcessTask)

	return &Server{srv: srv, mux: mux}
}

// Run 阻塞运行 worker。通常在独立 goroutine 里调用。
func (s *Server) Run() error {
	return s.srv.Run(s.mux)
}
