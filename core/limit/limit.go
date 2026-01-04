package limit

import (
	"container/list"
	"sync"
	"sync/atomic"
)

// RateLimiter 限流器结构体
type RateLimiter struct {
	MaxDownloading   int32
	DownloadingQueue *TaskQueue
	WaitingQueue     *TaskQueue
	DownloadingCount int32
}

// TaskQueue 队列结构体
type TaskQueue struct {
	list  *list.List
	mutex sync.Mutex
}

// NewRateLimiter 创建一个新的限流器
func NewRateLimiter(MaxDownloading int32) *RateLimiter {
	return &RateLimiter{
		MaxDownloading:   MaxDownloading,
		DownloadingQueue: &TaskQueue{list: list.New()},
		WaitingQueue:     &TaskQueue{list: list.New()},
		DownloadingCount: 0, // 初始化下载队列长度为0
	}
}

// TryAddTask 尝试将任务添加到下载队列
func (rl *RateLimiter) TryAddTask(taskID string) {
	rl.DownloadingQueue.mutex.Lock()
	defer rl.DownloadingQueue.mutex.Unlock()

	if atomic.LoadInt32(&rl.DownloadingCount) < rl.MaxDownloading {
		rl.DownloadingQueue.list.PushBack(taskID)
		atomic.AddInt32(&rl.DownloadingCount, 1) // 增加下载队列长度计数
	} else {
		rl.WaitingQueue.mutex.Lock()
		rl.WaitingQueue.list.PushBack(taskID)
		rl.WaitingQueue.mutex.Unlock()
	}
}

// RemoveTaskFromDownloadingQueue 从下载队列中移除任务
func (rl *RateLimiter) RemoveTaskFromDownloadingQueue(taskID string) {
	rl.DownloadingQueue.mutex.Lock()
	defer rl.DownloadingQueue.mutex.Unlock()

	for e := rl.DownloadingQueue.list.Front(); e != nil; e = e.Next() {
		if e.Value == taskID {
			rl.DownloadingQueue.list.Remove(e)
			atomic.AddInt32(&rl.DownloadingCount, -1) // 减少下载队列长度计数
			break
		}
	}

	// 尝试从等待队列移动任务到下载队列
	rl.moveTaskFromWaitingToDownloading()
}

// moveTaskFromWaitingToDownloading 尝试从等待队列移动任务到下载队列
func (rl *RateLimiter) moveTaskFromWaitingToDownloading() {
	rl.WaitingQueue.mutex.Lock()
	defer rl.WaitingQueue.mutex.Unlock()

	if rl.WaitingQueue.list.Len() > 0 && atomic.LoadInt32(&rl.DownloadingCount) < rl.MaxDownloading {
		taskID := rl.WaitingQueue.list.Remove(rl.WaitingQueue.list.Front())
		rl.DownloadingQueue.list.PushBack(taskID)
		atomic.AddInt32(&rl.DownloadingCount, 1) // 增加下载队列长度计数
	}
}

// 新建队列
func NewTaskQueue() *TaskQueue {
	return &TaskQueue{
		list: list.New(),
	}
}

// 入队操作
func (q *TaskQueue) Enqueue(task interface{}) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.list.PushBack(task)
}

// 出队操作
func (q *TaskQueue) Dequeue() (interface{}, bool) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	if q.list.Len() == 0 {
		return nil, false
	}
	element := q.list.Front()
	q.list.Remove(element)
	return element.Value, true
}
