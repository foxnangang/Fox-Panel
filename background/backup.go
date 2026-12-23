package background

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"
	"sync"
	"time"
)

// backupBuilder 由启动时注入（panel.BuildUserBackupZipBytes），避免包循环依赖
var backupBuilder func(userID uint, appVersion string) ([]byte, error)

// SetBackupBuilder 注入备份 ZIP 生成函数
func SetBackupBuilder(fn func(userID uint, appVersion string) ([]byte, error)) {
	backupBuilder = fn
}

var (
	backupMu         sync.Mutex
	backupRunning    bool
	backupLastAt     time.Time
	backupLastFile   string
	backupLastSize   int64
	backupLastErr    string
	backupLastRemote string
	backupLastDate   string
)

// BackupResult 一次自动备份的结果
type BackupResult struct {
	File       string `json:"file"`
	Size       int64  `json:"size"`
	Remote     string `json:"remote,omitempty"`
	RemoteErr  string `json:"remoteErr,omitempty"`
	FinishedAt int64  `json:"finishedAt"`
}

// BackupStatus 自动备份任务状态（供设置页展示）
type BackupStatus struct {
	Running    bool   `json:"running"`
	LastAt     int64  `json:"lastAt"`
	LastFile   string `json:"lastFile"`
	LastSize   int64  `json:"lastSize"`
	LastErr    string `json:"lastErr"`
	LastRemote string `json:"lastRemote"`
}

// BackupDir 自动备份保存目录（<data>/backups）
func BackupDir() string {
	base := strings.TrimSpace(global.DataDir)
	if base == "" {
		base = "."
	}
	return filepath.Join(base, "backups")
}

// GetBackupStatus 返回自动备份任务状态
func GetBackupStatus() BackupStatus {
	backupMu.Lock()
	defer backupMu.Unlock()
	st := BackupStatus{
		Running:    backupRunning,
		LastFile:   backupLastFile,
		LastSize:   backupLastSize,
		LastErr:    backupLastErr,
		LastRemote: backupLastRemote,
	}
	if !backupLastAt.IsZero() {
		st.LastAt = backupLastAt.UnixMilli()
	}
	return st
}

// BackupFileInfo 备份目录中的文件信息
type BackupFileInfo struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

// ListBackupFiles 列出自动备份目录中的 ZIP 文件（按时间倒序）
func ListBackupFiles() ([]BackupFileInfo, error) {
	dir := BackupDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []BackupFileInfo{}, nil
		}
		return nil, err
	}
	out := make([]BackupFileInfo, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".zip") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupFileInfo{Name: e.Name(), Size: info.Size(), ModTime: info.ModTime().UnixMilli()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModTime > out[j].ModTime })
	return out, nil
}

// IsValidBackupName 校验备份文件名（仅允许自动备份命名的 zip，防目录穿越）
func IsValidBackupName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, `/\`) || !strings.HasSuffix(strings.ToLower(name), ".zip") {
		return false
	}
	if filepath.Base(name) != name {
		return false
	}
	return strings.HasPrefix(name, "FoxPanel-")
}

func pruneBackupFiles(dir string, keep int) {
	if keep < 1 {
		keep = 1
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type item struct {
		name string
		mod  time.Time
	}
	files := make([]item, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".zip") {
			continue
		}
		if info, err := e.Info(); err == nil {
			files = append(files, item{name: e.Name(), mod: info.ModTime()})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod.After(files[j].mod) })
	for i := keep; i < len(files); i++ {
		_ = os.Remove(filepath.Join(dir, files[i].name))
	}
}

func findBackupOwner() (models.User, error) {
	var u models.User
	if err := global.Db.Where("role = ? AND status = ?", 1, 1).Order("id ASC").First(&u).Error; err != nil {
		if err := global.Db.Where("status = ?", 1).Order("id ASC").First(&u).Error; err != nil {
			return u, err
		}
	}
	return u, nil
}

// RunBackupOnce 立即执行一次自动备份（同步）；失败时返回错误并记录状态
func RunBackupOnce() (BackupResult, error) {
	result := BackupResult{}
	backupMu.Lock()
	if backupRunning {
		backupMu.Unlock()
		return result, errors.New("backup already running")
	}
	backupRunning = true
	backupMu.Unlock()

	defer func() {
		if r := recover(); r != nil && global.Logger != nil {
			global.Logger.Errorf("backup panic: %v", r)
		}
		backupMu.Lock()
		backupRunning = false
		backupMu.Unlock()
	}()

	cfg := systemSetting.GetBackupConfig(global.SystemSetting)
	user, err := findBackupOwner()
	if err != nil {
		recordBackupFailure(err)
		return result, fmt.Errorf("未找到可备份的账号: %w", err)
	}
	appVersion := ""
	if v := cmn.GetSysVersionInfo(); strings.TrimSpace(v.Version) != "" {
		appVersion = strings.TrimSpace(v.Version)
	}
	if backupBuilder == nil {
		err := errors.New("backup builder not initialized")
		recordBackupFailure(err)
		return result, err
	}
	zipBytes, err := backupBuilder(user.ID, appVersion)
	if err != nil {
		recordBackupFailure(err)
		return result, err
	}

	dir := BackupDir()
	if err := os.MkdirAll(dir, 0750); err != nil {
		recordBackupFailure(err)
		return result, err
	}
	now := time.Now()
	name := fmt.Sprintf("FoxPanel-AutoBackup-%s.zip", now.Format("20060102-150405"))
	finalPath := filepath.Join(dir, name)
	tmpPath := finalPath + ".tmp"
	if err := os.WriteFile(tmpPath, zipBytes, 0640); err != nil {
		recordBackupFailure(err)
		return result, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		recordBackupFailure(err)
		return result, err
	}
	pruneBackupFiles(dir, cfg.Keep)

	result.File = name
	result.Size = int64(len(zipBytes))
	result.FinishedAt = now.UnixMilli()

	if cfg.RemoteUrl != "" && cfg.RemoteToken != "" {
		if err := pushBackupToRemote(cfg.RemoteUrl, cfg.RemoteToken, zipBytes, name); err != nil {
			result.RemoteErr = err.Error()
		} else {
			result.Remote = cfg.RemoteUrl
		}
	}

	backupMu.Lock()
	backupLastAt = now
	backupLastFile = name
	backupLastSize = result.Size
	backupLastErr = ""
	if result.RemoteErr != "" {
		backupLastErr = "远端同步失败: " + result.RemoteErr
	}
	backupLastRemote = result.Remote
	backupMu.Unlock()

	if result.RemoteErr != "" {
		if global.Logger != nil {
			global.Logger.Warnf("auto backup remote sync failed: %s", result.RemoteErr)
		}
		return result, nil
	}
	return result, nil
}

func recordBackupFailure(err error) {
	backupMu.Lock()
	backupLastAt = time.Now()
	backupLastErr = err.Error()
	backupMu.Unlock()
	if global.Logger != nil {
		global.Logger.Warnf("auto backup failed: %v", err)
	}
}

// pushBackupToRemote 把备份 ZIP 推送到另一台 Fox-Panel 的开放接口（覆盖导入）
func pushBackupToRemote(remoteURL, token string, zipBytes []byte, fileName string) error {
	endpoint := strings.TrimRight(strings.TrimSpace(remoteURL), "/") + "/api/open/backup/import"
	buf := &bytes.Buffer{}
	mw := multipart.NewWriter(buf)
	for k, v := range map[string]string{
		"mode":        "overwrite",
		"importIcons": "true",
		"importStyle": "true",
	} {
		if err := mw.WriteField(k, v); err != nil {
			return err
		}
	}
	fw, err := mw.CreateFormFile("file", fileName)
	if err != nil {
		return err
	}
	if _, err := fw.Write(zipBytes); err != nil {
		return err
	}
	if err := mw.Close(); err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
	client := &http.Client{Timeout: 3 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("远端响应异常（HTTP %d）", resp.StatusCode)
	}
	if parsed.Code != 0 {
		msg := strings.TrimSpace(parsed.Msg)
		if msg == "" {
			msg = "未知错误"
		}
		return errors.New(msg)
	}
	return nil
}

// backupLoop 每日定时备份（本地时间整点触发，同一自然日只触发一次）
func backupLoop() {
	time.Sleep(20 * time.Second)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		backupTick()
	}
}

func backupTick() {
	defer func() {
		if r := recover(); r != nil && global.Logger != nil {
			global.Logger.Errorf("backupTick panic: %v", r)
		}
	}()
	cfg := systemSetting.GetBackupConfig(global.SystemSetting)
	if !cfg.Enabled {
		return
	}
	now := time.Now()
	if now.Hour() != cfg.ScheduleHour {
		return
	}
	today := now.Format("2006-01-02")
	backupMu.Lock()
	if backupLastDate == today || backupRunning {
		backupMu.Unlock()
		return
	}
	backupLastDate = today
	backupMu.Unlock()
	go func() {
		if _, err := RunBackupOnce(); err != nil && global.Logger != nil {
			global.Logger.Warnf("scheduled backup error: %v", err)
		}
	}()
}
