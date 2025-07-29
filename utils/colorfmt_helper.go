package utils

import (
	"fmt"
	"os"
	"time"
)

// ANSI 颜色代码
const (
	Reset  = "\033[0m"  // 重置所有样式
	Red    = "\033[31m" // 红色
	Green  = "\033[32m" // 绿色
	Yellow = "\033[33m" // 黄色
	Blue   = "\033[34m" // 蓝色
	Purple = "\033[35m" // 紫色
	Cyan   = "\033[36m" // 青色
	White  = "\033[37m" // 白色

	// 加粗样式
	Bold = "\033[1m"
)

// 带颜色的打印函数
func PrintRed(format string, v ...interface{}) {
	fmt.Printf(Red+format+Reset, v...)
}

func PrintGreen(format string, v ...interface{}) {
	fmt.Printf(Green+format+Reset, v...)
}

func PrintYellow(format string, v ...interface{}) {
	fmt.Printf(Yellow+format+Reset, v...)
}

func PrintBlue(format string, v ...interface{}) {
	fmt.Printf(Blue+format+Reset, v...)
}

func PrintPurple(format string, v ...interface{}) {
	fmt.Printf(Purple+format+Reset, v...)
}

func PrintCyan(format string, v ...interface{}) {
	fmt.Printf(Cyan+format+Reset, v...)
}

func PrintWhite(format string, v ...interface{}) {
	fmt.Printf(White+format+Reset, v...)
}

// 带颜色和加粗的打印函数
func PrintBoldRed(format string, v ...interface{}) {
	fmt.Printf(Bold+Red+format+Reset, v...)
}

// 进度条配置
type ProgressBar struct {
	Total     int    // 总进度值
	Current   int    // 当前进度值
	Length    int    // 进度条长度（字符数）
	FillChar  string // 填充字符
	EmptyChar string // 空字符
	Color     string // 进度条颜色
	Prefix    string // 前缀文本
	Suffix    string // 后缀文本
	lastUpdate time.Time
	MinInterval time.Duration // 最小刷新间隔
}

// 创建新进度条
func NewProgressBar(total int) *ProgressBar {
	return &ProgressBar{
		Total:       total,
		Current:     0,
		Length:      20,
		FillChar:    "=",
		EmptyChar:   " ",
		Color:       Green,
		MinInterval: 100 * time.Millisecond,
		lastUpdate:  time.Now().Add(-1 * time.Second), // 允许立即更新
	}
}

// 设置进度条颜色
func (p *ProgressBar) SetColor(color string) {
	p.Color = color
}

// 设置进度条长度
func (p *ProgressBar) SetLength(length int) {
	p.Length = length
}

// 设置进度文本
func (p *ProgressBar) SetText(prefix, suffix string) {
	p.Prefix = prefix
	p.Suffix = suffix
}

// 更新进度
func (p *ProgressBar) Update(current int) {
	// 限制刷新频率，避免刷屏
	if time.Since(p.lastUpdate) < p.MinInterval && current < p.Total {
		return
	}
	
	p.Current = current
	if p.Current > p.Total {
		p.Current = p.Total
	}
	
	p.print()
	p.lastUpdate = time.Now()
}

// 完成进度
func (p *ProgressBar) Finish() {
	p.Current = p.Total
	p.print()
	fmt.Println() // 进度条完成后换行
}

// 打印进度条
func (p *ProgressBar) print() {
	// 计算百分比
	percent := float64(p.Current) / float64(p.Total) * 100
	
	// 计算填充长度
	filled := int(percent / 100 * float64(p.Length))
	if filled > p.Length {
		filled = p.Length
	}
	
	// 构建进度条
	bar := ""
	for i := 0; i < filled; i++ {
		bar += p.FillChar
	}
	for i := 0; i < p.Length-filled; i++ {
		bar += p.EmptyChar
	}
	
	// 移动光标到行首
	fmt.Fprint(os.Stdout, "\r")
	
	// 打印带颜色的进度条
	fmt.Fprintf(os.Stdout, 
		"%s %s[%s%s%s] %.1f%% %s%s",
		p.Prefix,
		Reset,
		p.Color, bar, Reset,
		percent,
		p.Suffix,
		Reset,
	)
}