package scheduler

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// Job 是一个 cron 任务。
type Job struct {
	Expr string
	Run  func()
}

// Scheduler 包装 robfig/cron，支持运行时整体替换任务集合。
type Scheduler struct {
	cron     *cron.Cron
	mu       sync.Mutex
	entries  map[int64]cron.EntryID
	started  bool
	stopOnce sync.Once
}

// New 创建调度器；Start 之前也可以先 Replace。
func New() *Scheduler {
	return &Scheduler{
		cron:    cron.New(),
		entries: make(map[int64]cron.EntryID),
	}
}

// Start 启动 cron。
func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.mu.Unlock()
	s.cron.Start()
}

// Stop 停止 cron 并等待正在执行的任务结束，最多等待 10 秒。
func (s *Scheduler) Stop() {
	s.mu.Lock()
	started := s.started
	s.mu.Unlock()
	if !started {
		return
	}
	s.stopOnce.Do(func() {
		stopped := s.cron.Stop()
		select {
		case <-stopped.Done():
		case <-time.After(10 * time.Second):
		}
	})
}

// Replace 用 jobs 整体替换当前任务集合，返回注册失败的任务错误。
func (s *Scheduler) Replace(jobs map[int64]Job) []error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, entryID := range s.entries {
		s.cron.Remove(entryID)
	}
	s.entries = make(map[int64]cron.EntryID)

	ids := make([]int64, 0, len(jobs))
	for id := range jobs {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	errs := make([]error, 0)
	for _, id := range ids {
		job := jobs[id]
		entryID, err := s.cron.AddFunc(job.Expr, job.Run)
		if err != nil {
			errs = append(errs, fmt.Errorf("scheduler: job %d: %w", id, err))
			continue
		}
		s.entries[id] = entryID
	}
	return errs
}
