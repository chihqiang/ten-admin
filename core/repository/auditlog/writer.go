package auditlog

import (
	"context"
	"sync"
	"time"

	"github.com/chihqiang/ten-go/core/logger"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

const (
	// queueSize 是待写入审计日志的缓冲上限。写请求突增时优先丢弃日志，
	// 而不是阻塞业务响应。
	queueSize = 1024
	// writeTimeout 是单条审计日志的写入超时。
	writeTimeout = 5 * time.Second
)

// Writer 以单消费者方式写入审计日志。SQLite 的并发写容易触发
// "database is locked"，因此在该驱动上退化为同步写入。
type Writer struct {
	db        *gorm.DB
	queue     chan model.OperationLog
	done      chan struct{}
	async     bool
	mu        sync.RWMutex
	closed    bool
	closeOnce sync.Once
}

// NewWriter 创建 Writer 并启动后台写入协程。
func NewWriter(db *gorm.DB) *Writer {
	w := &Writer{
		db:    db,
		queue: make(chan model.OperationLog, queueSize),
		done:  make(chan struct{}),
		async: db != nil && db.Dialector.Name() != "sqlite",
	}
	if w.async {
		go w.run()
	} else {
		close(w.done)
	}
	return w
}

// Write 投递一条审计日志。队列满或 Writer 已关闭时丢弃并记录告警。
func (w *Writer) Write(entry model.OperationLog) {
	if w == nil || w.db == nil {
		return
	}
	if !w.async {
		w.persist(entry)
		return
	}
	w.mu.RLock()
	defer w.mu.RUnlock()
	if w.closed {
		return
	}
	select {
	case w.queue <- entry:
	default:
		logger.Warn("audit: 审计队列已满，丢弃操作日志",
			logger.String("action", entry.Action), logger.String("path", entry.Path))
	}
}

// Close 停止接收新日志，等待队列中已有日志写完。
func (w *Writer) Close() {
	if w == nil || !w.async {
		return
	}
	w.closeOnce.Do(func() {
		w.mu.Lock()
		w.closed = true
		close(w.queue)
		w.mu.Unlock()
		<-w.done
	})
}

func (w *Writer) run() {
	defer close(w.done)
	for entry := range w.queue {
		w.persist(entry)
	}
}

func (w *Writer) persist(entry model.OperationLog) {
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	if err := w.db.WithContext(ctx).Create(&entry).Error; err != nil {
		logger.WarnCtx(ctx, "audit: 写入操作日志失败", logger.Err(err))
	}
}
