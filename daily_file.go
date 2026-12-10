package common

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FileNameGenerator 根据给定时间生成日志文件路径。
// now 已由 DailyFile 转到目标时区，实现中不要再调用 time.Now。
type FileNameGenerator interface {
	GenName(now time.Time) string
}

// DailyFile 按 FileNameGenerator 给出的路径追加写入。
// day 记录当前文件所属日期的零点（loc 时区）。与当前时间相差超过 24 小时才重新生成路径。
type DailyFile struct {
	gen  FileNameGenerator
	loc  *time.Location
	mu   sync.Mutex
	day  time.Time
	name string
	f    *os.File
}

// NewDailyFile 创建按路径切换的日志文件。loc 为空时使用本地时区。
func NewDailyFile(gen FileNameGenerator, loc *time.Location) *DailyFile {
	if loc == nil {
		loc = time.Local
	}
	return &DailyFile{gen: gen, loc: loc}
}

// Write 把 p 追加到当前日期的日志文件。同一天内不再调用 GenName。
func (d *DailyFile) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.check(time.Now().In(d.loc)); err != nil {
		return 0, err
	}
	return d.f.Write(p)
}

// dayMillis 一天的毫秒数。当前时间与 day 的差值大于该值时切换文件。
const dayMillis = 24 * 3600 * 1000

// check 在 now 与 day 相差超过 24 小时时切换文件。day 为零时差值必然超过该值，因此首次写入也会打开文件。调用方需持有 d.mu。
func (d *DailyFile) check(now time.Time) error {
	if now.UnixMilli()-d.day.UnixMilli() <= dayMillis {
		return nil
	}
	if err := d.reopen(d.gen.GenName(now)); err != nil {
		return err
	}
	y, m, day := now.Date()
	d.day = time.Date(y, m, day, 0, 0, 0, 0, now.Location())
	return nil
}

// reopen 关闭已打开的文件，并创建或追加打开 name。调用方需持有 d.mu。
func (d *DailyFile) reopen(name string) error {
	if d.f != nil {
		_ = d.f.Close()
		d.f = nil
		d.name = ""
	}
	dir := filepath.Dir(name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "创建日志目录 %s 失败: %v\n", dir, err)
		return err
	}
	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "打开日志文件 %s 失败: %v\n", name, err)
		return err
	}
	d.f = f
	d.name = name
	return nil
}

// Sync 把当前文件刷到磁盘。zap 在 DPanic、Panic、Fatal 时会调用。
func (d *DailyFile) Sync() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.f == nil {
		return nil
	}
	return d.f.Sync()
}

// Close 关闭当前日志文件，供进程退出前调用。
func (d *DailyFile) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.f == nil {
		return nil
	}
	err := d.f.Close()
	d.f = nil
	d.name = ""
	d.day = time.Time{}
	return err
}

// ApplicationFileGenerator 生成 dir/prefix-2006-01-02.log。
type ApplicationFileGenerator struct {
	dir    string
	prefix string
}

// NewApplicationFileGenerator 创建按文件名区分日期的生成器。
func NewApplicationFileGenerator(dir, prefix string) ApplicationFileGenerator {
	return ApplicationFileGenerator{dir: dir, prefix: prefix}
}

// GenName 返回 dir/prefix-日期.log。
func (g ApplicationFileGenerator) GenName(now time.Time) string {
	return filepath.Join(g.dir, g.prefix+"-"+now.Format("2006-01-02")+".log")
}

// ApplicationGroupFileGenerator 生成 dir/2006-01-02/prefix.log。
type ApplicationGroupFileGenerator struct {
	dir    string
	prefix string
}

// NewApplicationGroupFileGenerator 创建按目录区分日期的生成器。
func NewApplicationGroupFileGenerator(dir, prefix string) ApplicationGroupFileGenerator {
	return ApplicationGroupFileGenerator{dir: dir, prefix: prefix}
}

// GenName 返回 dir/日期/prefix.log。
func (g ApplicationGroupFileGenerator) GenName(now time.Time) string {
	return filepath.Join(g.dir, now.Format("2006-01-02"), g.prefix+".log")
}
