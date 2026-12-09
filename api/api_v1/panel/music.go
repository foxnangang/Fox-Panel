package panel

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"

	"github.com/gin-gonic/gin"
)

const (
	musicMaxUploadBytes = 200 * 1024 * 1024 // 单次上传上限 200MB
	musicMaxFiles       = 30                // 单次最多文件数
	musicURLTTL         = 6 * time.Hour     // 播放地址有效期
)

var musicExtAllow = map[string]bool{
	".mp3":  true,
	".m4a":  true,
	".aac":  true,
	".wav":  true,
	".ogg":  true,
	".flac": true,
	".opus": true,
}

var musicContentType = map[string]string{
	".mp3":  "audio/mpeg",
	".m4a":  "audio/mp4",
	".aac":  "audio/aac",
	".wav":  "audio/wav",
	".ogg":  "audio/ogg",
	".flac": "audio/flac",
	".opus": "audio/ogg",
}

type Music struct{}

type musicItem struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
	URL     string `json:"url"`
}

func musicDirPath() string {
	return filepath.Join(global.DataDir, "music")
}

// musicSecret 读取或生成用于签名播放地址的密钥，持久化在数据目录内。
func musicSecret() []byte {
	dir := filepath.Join(global.DataDir, "conf")
	p := filepath.Join(dir, "music.secret")
	if b, err := os.ReadFile(p); err == nil && len(b) >= 32 {
		return b
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return []byte("fox-panel-music-fallback-secret")
	}
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(p, buf, 0o600)
	return buf
}

func musicSign(name string, exp int64) string {
	mac := hmac.New(sha256.New, musicSecret())
	mac.Write([]byte(name))
	mac.Write([]byte("|"))
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

func musicBuildURL(name string) string {
	exp := time.Now().Add(musicURLTTL).Unix()
	return fmt.Sprintf("/api/music/%s?exp=%d&sig=%s", urlEncodePath(name), exp, musicSign(name, exp))
}

func urlEncodePath(name string) string {
	// 仅转义文件名的特殊字符，保留中文可读性交给浏览器
	r := strings.NewReplacer(
		"#", "%23",
		"?", "%3F",
		"&", "%26",
		"%", "%25",
		"+", "%2B",
		" ", "%20",
	)
	return r.Replace(name)
}

func musicSafeName(name string) (string, bool) {
	base := path.Base(strings.TrimSpace(name))
	if base == "" || base == "." || base == "/" || strings.ContainsAny(base, `/\`) {
		return "", false
	}
	if strings.HasPrefix(base, ".") {
		return "", false
	}
	if !musicExtAllow[strings.ToLower(path.Ext(base))] {
		return "", false
	}
	return base, true
}

// List 返回音乐目录下的可播放文件列表（含签名播放地址）
func (a *Music) List(c *gin.Context) {
	dir := musicDirPath()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			apiReturn.SuccessData(c, gin.H{"list": []musicItem{}, "dir": dir})
			return
		}
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	list := make([]musicItem, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if _, ok := musicSafeName(name); !ok {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		list = append(list, musicItem{
			Name:    name,
			Size:    info.Size(),
			ModTime: info.ModTime().Unix(),
			URL:     musicBuildURL(name),
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].ModTime == list[j].ModTime {
			return list[i].Name < list[j].Name
		}
		return list[i].ModTime > list[j].ModTime
	})
	apiReturn.SuccessData(c, gin.H{"list": list, "dir": dir})
}

// Upload 上传音乐文件（多文件）
func (a *Music) Upload(c *gin.Context) {
	dir := musicDirPath()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		apiReturn.Error(c, "创建音乐目录失败")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, musicMaxUploadBytes)

	form, err := c.MultipartForm()
	if err != nil {
		apiReturn.Error(c, "上传内容过大或格式错误")
		return
	}
	files := form.File["files[]"]
	if len(files) == 0 {
		apiReturn.Error(c, "没有收到文件")
		return
	}
	if len(files) > musicMaxFiles {
		apiReturn.Error(c, fmt.Sprintf("单次最多上传 %d 个文件", musicMaxFiles))
		return
	}

	errFiles := []string{}
	saved := []string{}
	for _, f := range files {
		name, ok := musicSafeName(f.Filename)
		if !ok {
			errFiles = append(errFiles, f.Filename)
			continue
		}
		if f.Size <= 0 {
			errFiles = append(errFiles, f.Filename)
			continue
		}
		target := uniqueMusicPath(dir, name)
		if err := c.SaveUploadedFile(f, target); err != nil {
			errFiles = append(errFiles, f.Filename)
			continue
		}
		saved = append(saved, filepath.Base(target))
	}

	apiReturn.SuccessData(c, gin.H{"saved": saved, "errFiles": errFiles})
}

func uniqueMusicPath(dir, name string) string {
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	target := filepath.Join(dir, name)
	for i := 1; ; i++ {
		if _, err := os.Stat(target); os.IsNotExist(err) {
			return target
		}
		target = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
	}
}

// Delete 删除音乐文件
func (a *Music) Delete(c *gin.Context) {
	var req struct {
		Names []string `json:"names"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	dir := musicDirPath()
	deleted := []string{}
	failed := []string{}
	for _, raw := range req.Names {
		name, ok := musicSafeName(raw)
		if !ok {
			failed = append(failed, raw)
			continue
		}
		p := filepath.Join(dir, name)
		if err := os.Remove(p); err != nil {
			failed = append(failed, raw)
			continue
		}
		deleted = append(deleted, name)
	}
	apiReturn.SuccessData(c, gin.H{"deleted": deleted, "failed": failed})
}

// Stream 播放（签名校验，支持 Range 拖动进度）
func (a *Music) Stream(c *gin.Context) {
	name := c.Param("name")
	expStr := c.Query("exp")
	sig := c.Query("sig")

	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().Unix() > exp {
		c.Status(http.StatusForbidden)
		return
	}
	if !hmac.Equal([]byte(sig), []byte(musicSign(name, exp))) {
		c.Status(http.StatusForbidden)
		return
	}

	safe, ok := musicSafeName(name)
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	full := filepath.Join(musicDirPath(), safe)
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		c.Status(http.StatusNotFound)
		return
	}

	ct := musicContentType[strings.ToLower(path.Ext(safe))]
	if ct == "" {
		ct = "application/octet-stream"
	} else if guessed := mime.TypeByExtension(strings.ToLower(path.Ext(safe))); guessed != "" {
		ct = musicContentType[strings.ToLower(path.Ext(safe))]
	}
	c.Header("Content-Type", ct)
	c.Header("Accept-Ranges", "bytes")
	c.Header("Cache-Control", "private, max-age=86400")

	http.ServeFile(c.Writer, c.Request, full)
}
