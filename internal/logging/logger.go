package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// New 提供启动阶段的控制台 JSON 日志。
func New() *slog.Logger { return slog.New(slog.NewJSONHandler(os.Stdout, nil)) }

// Module 将同一条 JSON 记录写入控制台和模块当天的文件。日期按进程本地时区计算。
func Module(root, module string) (*slog.Logger, error) {
	if !filepath.IsLocal(module) || filepath.Base(module) != module || module == "." {
		return nil, fmt.Errorf("invalid log module %q", module)
	}
	dir := filepath.Join(root, module)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return nil, err
	}
	w := dailyFile{dir: dir, now: time.Now}
	if _, err := w.Write(nil); err != nil {
		return nil, err
	}
	return slog.New(slog.NewJSONHandler(io.MultiWriter(os.Stdout, w), nil)).With("module", module), nil
}

// dailyFile 每天一个文件。
type dailyFile struct {
	dir string
	now func() time.Time
}

// Write 写入
func (w dailyFile) Write(p []byte) (int, error) {
	f, err := os.OpenFile(filepath.Join(w.dir, w.now().Format("20060102")+".log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0640)
	if err != nil {
		return 0, err
	}
	n, err := f.Write(p)
	closeErr := f.Close()
	if err != nil {
		return n, err
	}
	return n, closeErr
}
