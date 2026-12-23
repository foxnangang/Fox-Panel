package background

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sun-panel/global"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"
	"sync"
	"sync/atomic"
	"time"
)

var (
	probeMu           sync.Mutex
	probeRunning      bool
	probeStartedAt    time.Time
	probeFinishedAt   time.Time
	probeLastOnline   int
	probeLastOffline  int
	probeLastTotal    int
	probeLastDuration int64
)

// ProbeStatus 探测任务当前状态
type ProbeStatus struct {
	Running     bool   `json:"running"`
	StartedAt   int64  `json:"startedAt"`
	FinishedAt  int64  `json:"finishedAt"`
	Online      int    `json:"online"`
	Offline     int    `json:"offline"`
	Total       int    `json:"total"`
	DurationMs  int64  `json:"durationMs"`
	LastSummary string `json:"lastSummary,omitempty"`
}

// GetProbeStatus 返回当前/最近一次探测状态
func GetProbeStatus() ProbeStatus {
	probeMu.Lock()
	defer probeMu.Unlock()
	st := ProbeStatus{
		Running:    probeRunning,
		Online:     probeLastOnline,
		Offline:    probeLastOffline,
		Total:      probeLastTotal,
		DurationMs: probeLastDuration,
	}
	if !probeStartedAt.IsZero() {
		st.StartedAt = probeStartedAt.UnixMilli()
	}
	if !probeFinishedAt.IsZero() {
		st.FinishedAt = probeFinishedAt.UnixMilli()
	}
	return st
}

// TriggerProbe 异步触发一次站点存活探测；已在运行时返回 false
func TriggerProbe() bool {
	probeMu.Lock()
	if probeRunning {
		probeMu.Unlock()
		return false
	}
	probeRunning = true
	probeStartedAt = time.Now()
	probeMu.Unlock()

	go func() {
		defer func() {
			if r := recover(); r != nil && global.Logger != nil {
				global.Logger.Errorf("probe panic: %v", r)
			}
			probeMu.Lock()
			probeRunning = false
			probeFinishedAt = time.Now()
			probeMu.Unlock()
		}()
		runProbeOnce()
	}()
	return true
}

func newProbeClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
}

func probeOneURL(ctx context.Context, client *http.Client, rawURL string) (online bool, latencyMs int) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return false, 0
	}
	req.Header.Set("User-Agent", "Fox-Panel-Probe/1.0")
	req.Header.Set("Range", "bytes=0-0")
	start := time.Now()
	resp, err := client.Do(req)
	latency := int(time.Since(start).Milliseconds())
	if err != nil {
		return false, 0
	}
	// 有响应即视为服务可达；5xx 视为异常离线
	_, _ = io.CopyN(io.Discard, resp.Body, 512)
	_ = resp.Body.Close()
	if latency < 0 {
		latency = 0
	}
	if resp.StatusCode >= 500 {
		return false, latency
	}
	return true, latency
}

func runProbeOnce() {
	cfg := systemSetting.GetProbeConfig(global.SystemSetting)
	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	type probeRow struct {
		ID  uint
		URL string
	}
	rows := make([]probeRow, 0)
	if err := global.Db.Model(&models.ItemIcon{}).
		Select("id", "url").
		Where("url LIKE ? OR url LIKE ?", "http://%", "https://%").
		Find(&rows).Error; err != nil {
		if global.Logger != nil {
			global.Logger.Warnf("probe load items failed: %v", err)
		}
		return
	}

	urlToIDs := make(map[string][]uint)
	for _, r := range rows {
		u := strings.TrimSpace(r.URL)
		if u == "" {
			continue
		}
		urlToIDs[u] = append(urlToIDs[u], r.ID)
	}
	urls := make([]string, 0, len(urlToIDs))
	for u := range urlToIDs {
		urls = append(urls, u)
	}

	client := newProbeClient(timeout)
	sem := make(chan struct{}, 8)
	var onlineCnt, offlineCnt int32
	var wg sync.WaitGroup
	startAll := time.Now()

	for _, u := range urls {
		wg.Add(1)
		sem <- struct{}{}
		go func(target string) {
			defer wg.Done()
			defer func() { <-sem }()
			ctx, cancel := context.WithTimeout(context.Background(), timeout+time.Second)
			defer cancel()
			ok, latency := probeOneURL(ctx, client, target)
			status := 2
			if ok {
				status = 1
				atomic.AddInt32(&onlineCnt, 1)
			} else {
				atomic.AddInt32(&offlineCnt, 1)
			}
			nowMs := time.Now().UnixMilli()
			for _, id := range urlToIDs[target] {
				_ = global.Db.Model(&models.ItemIcon{}).Where("id = ?", id).Updates(map[string]interface{}{
					"probe_status":     status,
					"probe_latency_ms": latency,
					"probe_checked_at": nowMs,
				}).Error
			}
		}(u)
	}
	wg.Wait()

	probeMu.Lock()
	probeLastOnline = int(onlineCnt)
	probeLastOffline = int(offlineCnt)
	probeLastTotal = len(urls)
	probeLastDuration = time.Since(startAll).Milliseconds()
	probeMu.Unlock()
}

// probeLoop 定时按配置间隔触发探测
func probeLoop() {
	// 启动后稍等片刻再进入循环，避免与服务启动争抢资源
	time.Sleep(15 * time.Second)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		probeTick()
	}
}

func probeTick() {
	defer func() {
		if r := recover(); r != nil && global.Logger != nil {
			global.Logger.Errorf("probeTick panic: %v", r)
		}
	}()
	cfg := systemSetting.GetProbeConfig(global.SystemSetting)
	if !cfg.Enabled {
		return
	}
	probeMu.Lock()
	running := probeRunning
	last := probeStartedAt
	probeMu.Unlock()
	if running {
		return
	}
	interval := time.Duration(cfg.IntervalMinutes) * time.Minute
	if !last.IsZero() && time.Since(last) < interval {
		return
	}
	TriggerProbe()
}
