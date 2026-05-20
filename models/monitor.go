package models

import (
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

const monitorBufSize = 518400 // ~30 days at 5-second intervals

// Monitor 资源监控记录
type Monitor struct {
	ID        int       `json:"id"`
	Timestamp time.Time `json:"timestamp"`

	// CPU指标
	CPUUsagePercent float64 `json:"cpu_usage_percent"`
	CPUCoreCount    int     `json:"cpu_core_count"`

	// 内存指标
	MemoryTotal       uint64  `json:"memory_total_bytes"`
	MemoryUsed        uint64  `json:"memory_used_bytes"`
	MemoryFree        uint64  `json:"memory_free_bytes"`
	MemoryUsedPercent float64 `json:"memory_used_percent"`

	// 磁盘指标
	DiskTotal       uint64  `json:"disk_total_bytes"`
	DiskUsed        uint64  `json:"disk_used_bytes"`
	DiskFree        uint64  `json:"disk_free_bytes"`
	DiskUsedPercent float64 `json:"disk_used_percent"`

	// 网络IO指标
	NetBytesSent   uint64 `json:"net_bytes_sent"`
	NetBytesRecv   uint64 `json:"net_bytes_recv"`
	NetPacketsSent uint64 `json:"net_packets_sent"`
	NetPacketsRecv uint64 `json:"net_packets_recv"`

	// 磁盘IO指标
	IOReadCount  uint64 `json:"io_read_count"`
	IOWriteCount uint64 `json:"io_write_count"`
	IOReadBytes  uint64 `json:"io_read_bytes"`
	IOWriteBytes uint64 `json:"io_write_bytes"`

	// 负载指标
	LoadAvg1  float64 `json:"load_avg_1"`
	LoadAvg5  float64 `json:"load_avg_5"`
	LoadAvg15 float64 `json:"load_avg_15"`
}

// MarshalJSON 自定义JSON序列化
func (m *Monitor) MarshalJSON() ([]byte, error) {
	type Alias Monitor
	return json.Marshal(&struct {
		*Alias
		Timestamp string `json:"timestamp"`
	}{
		Alias:     (*Alias)(m),
		Timestamp: m.Timestamp.Format("2006-01-02 15:04:05"),
	})
}

// ioCounters 保存上一次采集的累计值，用于计算增量
type ioCounters struct {
	NetBytesSent   uint64
	NetBytesRecv   uint64
	NetPacketsSent uint64
	NetPacketsRecv uint64
	IOReadCount    uint64
	IOWriteCount   uint64
	IOReadBytes    uint64
	IOWriteBytes   uint64
}

// MonitorModel 系统监控模型（内存环形缓冲区）
type MonitorModel struct {
	buf       []*Monitor
	head      int
	count     int
	idCounter int
	prev      ioCounters
	prevValid bool
	mu        sync.RWMutex
}

// NewMonitorModel 创建系统监控模型实例
func NewMonitorModel() *MonitorModel {
	return &MonitorModel{
		buf: make([]*Monitor, monitorBufSize),
	}
}

// delta 计算增量，处理计数器回绕
func delta(current, previous uint64) uint64 {
	if current >= previous {
		return current - previous
	}
	return current
}

// CollectSystemMetrics 采集系统资源指标
func (m *MonitorModel) CollectSystemMetrics() (*Monitor, error) {
	metrics := &Monitor{}

	cpuPercent, err := cpu.Percent(0, false)
	if err != nil {
		return nil, fmt.Errorf("获取CPU使用率失败: %v", err)
	}
	if len(cpuPercent) > 0 {
		metrics.CPUUsagePercent = cpuPercent[0]
	}

	cpuCount, err := cpu.Counts(true)
	if err != nil {
		return nil, fmt.Errorf("获取CPU核心数失败: %v", err)
	}
	metrics.CPUCoreCount = cpuCount

	loadInfo, err := load.Avg()
	if err == nil {
		metrics.LoadAvg1 = loadInfo.Load1
		metrics.LoadAvg5 = loadInfo.Load5
		metrics.LoadAvg15 = loadInfo.Load15
	}

	memInfo, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("获取内存信息失败: %v", err)
	}
	metrics.MemoryTotal = memInfo.Total
	metrics.MemoryUsed = memInfo.Used
	metrics.MemoryFree = memInfo.Free
	metrics.MemoryUsedPercent = memInfo.UsedPercent

	diskPath := "/"
	if runtime.GOOS == "windows" {
		diskPath = "C:"
	}
	diskInfo, err := disk.Usage(diskPath)
	if err != nil {
		return nil, fmt.Errorf("获取磁盘信息失败: %v", err)
	}
	metrics.DiskTotal = diskInfo.Total
	metrics.DiskUsed = diskInfo.Used
	metrics.DiskFree = diskInfo.Free
	metrics.DiskUsedPercent = diskInfo.UsedPercent

	var curNet ioCounters
	netCounters, err := net.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("获取网络IO信息失败: %v", err)
	}
	for _, counter := range netCounters {
		if counter.Name == "lo" || counter.Name == "lo0" {
			continue
		}
		curNet.NetBytesSent += counter.BytesSent
		curNet.NetBytesRecv += counter.BytesRecv
		curNet.NetPacketsSent += counter.PacketsSent
		curNet.NetPacketsRecv += counter.PacketsRecv
	}

	var curDisk ioCounters
	diskIO, err := disk.IOCounters()
	if err == nil {
		for _, io := range diskIO {
			curDisk.IOReadCount += io.ReadCount
			curDisk.IOWriteCount += io.WriteCount
			curDisk.IOReadBytes += io.ReadBytes
			curDisk.IOWriteBytes += io.WriteBytes
		}
	}

	m.mu.Lock()
	if m.prevValid {
		metrics.NetBytesSent = delta(curNet.NetBytesSent, m.prev.NetBytesSent)
		metrics.NetBytesRecv = delta(curNet.NetBytesRecv, m.prev.NetBytesRecv)
		metrics.NetPacketsSent = delta(curNet.NetPacketsSent, m.prev.NetPacketsSent)
		metrics.NetPacketsRecv = delta(curNet.NetPacketsRecv, m.prev.NetPacketsRecv)
		metrics.IOReadCount = delta(curDisk.IOReadCount, m.prev.IOReadCount)
		metrics.IOWriteCount = delta(curDisk.IOWriteCount, m.prev.IOWriteCount)
		metrics.IOReadBytes = delta(curDisk.IOReadBytes, m.prev.IOReadBytes)
		metrics.IOWriteBytes = delta(curDisk.IOWriteBytes, m.prev.IOWriteBytes)
	}
	m.prev = ioCounters{
		NetBytesSent:   curNet.NetBytesSent,
		NetBytesRecv:   curNet.NetBytesRecv,
		NetPacketsSent: curNet.NetPacketsSent,
		NetPacketsRecv: curNet.NetPacketsRecv,
		IOReadCount:    curDisk.IOReadCount,
		IOWriteCount:   curDisk.IOWriteCount,
		IOReadBytes:    curDisk.IOReadBytes,
		IOWriteBytes:   curDisk.IOWriteBytes,
	}
	m.prevValid = true
	m.mu.Unlock()

	return metrics, nil
}

// Save 采集并保存到内存环形缓冲区
func (m *MonitorModel) Save() (*Monitor, error) {
	metrics, err := m.CollectSystemMetrics()
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	m.idCounter++
	metrics.ID = m.idCounter
	metrics.Timestamp = time.Now()
	m.buf[m.head] = metrics
	m.head = (m.head + 1) % monitorBufSize
	if m.count < monitorBufSize {
		m.count++
	}
	m.mu.Unlock()

	return metrics, nil
}

// snapshot 获取当前缓冲区的快照（按时间正序）
func (m *MonitorModel) snapshot() []*Monitor {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*Monitor, 0, m.count)
	if m.count < monitorBufSize {
		for i := 0; i < m.count; i++ {
			result = append(result, m.buf[i])
		}
	} else {
		for i := 0; i < monitorBufSize; i++ {
			idx := (m.head + i) % monitorBufSize
			result = append(result, m.buf[idx])
		}
	}
	return result
}

// Query 按时间范围查询监控数据（内存聚合）
func (m *MonitorModel) Query(startTime, endTime time.Time) ([]*Monitor, error) {
	if startTime.IsZero() {
		startTime = time.Now().Add(-24 * time.Hour)
	}
	if endTime.IsZero() {
		endTime = time.Now()
	}

	data := m.snapshot()

	var filtered []*Monitor
	for _, d := range data {
		if d != nil && !d.Timestamp.Before(startTime) && !d.Timestamp.After(endTime) {
			filtered = append(filtered, d)
		}
	}

	if len(filtered) == 0 {
		return []*Monitor{}, nil
	}

	duration := endTime.Sub(startTime)
	if duration <= 12*time.Hour {
		return filtered, nil
	}

	var truncateTo time.Duration
	if duration <= 3*24*time.Hour {
		truncateTo = time.Minute
	} else if duration <= 30*24*time.Hour {
		truncateTo = time.Hour
	} else {
		truncateTo = 24 * time.Hour
	}

	return aggregate(filtered, truncateTo), nil
}

// aggregate 按时间粒度聚合监控数据
func aggregate(data []*Monitor, trunc time.Duration) []*Monitor {
	if len(data) == 0 {
		return data
	}

	groups := make(map[time.Time][]*Monitor)
	var order []time.Time

	for _, d := range data {
		key := d.Timestamp.Truncate(trunc)
		if _, exists := groups[key]; !exists {
			order = append(order, key)
		}
		groups[key] = append(groups[key], d)
	}

	result := make([]*Monitor, 0, len(order))
	for _, key := range order {
		items := groups[key]
		n := len(items)
		agg := &Monitor{
			Timestamp:         key,
			CPUCoreCount:      items[0].CPUCoreCount,
			MemoryTotal:       items[0].MemoryTotal,
			MemoryUsed:        avgU64(sumField(items, func(m *Monitor) uint64 { return m.MemoryUsed }), n),
			MemoryFree:        avgU64(sumField(items, func(m *Monitor) uint64 { return m.MemoryFree }), n),
			MemoryUsedPercent: avgF(sumFieldF(items, func(m *Monitor) float64 { return m.MemoryUsedPercent }), n),
			DiskTotal:         items[0].DiskTotal,
			DiskUsed:          items[0].DiskUsed,
			DiskFree:          items[0].DiskFree,
			DiskUsedPercent:   avgF(sumFieldF(items, func(m *Monitor) float64 { return m.DiskUsedPercent }), n),
			CPUUsagePercent:   avgF(sumFieldF(items, func(m *Monitor) float64 { return m.CPUUsagePercent }), n),
			IOReadCount:       avgU64(sumField(items, func(m *Monitor) uint64 { return m.IOReadCount }), n),
			IOWriteCount:      avgU64(sumField(items, func(m *Monitor) uint64 { return m.IOWriteCount }), n),
			IOReadBytes:       avgU64(sumField(items, func(m *Monitor) uint64 { return m.IOReadBytes }), n),
			IOWriteBytes:      avgU64(sumField(items, func(m *Monitor) uint64 { return m.IOWriteBytes }), n),
			NetBytesSent:      avgU64(sumField(items, func(m *Monitor) uint64 { return m.NetBytesSent }), n),
			NetBytesRecv:      avgU64(sumField(items, func(m *Monitor) uint64 { return m.NetBytesRecv }), n),
			NetPacketsSent:    avgU64(sumField(items, func(m *Monitor) uint64 { return m.NetPacketsSent }), n),
			NetPacketsRecv:    avgU64(sumField(items, func(m *Monitor) uint64 { return m.NetPacketsRecv }), n),
			LoadAvg1:          avgF(sumFieldF(items, func(m *Monitor) float64 { return m.LoadAvg1 }), n),
			LoadAvg5:          avgF(sumFieldF(items, func(m *Monitor) float64 { return m.LoadAvg5 }), n),
			LoadAvg15:         avgF(sumFieldF(items, func(m *Monitor) float64 { return m.LoadAvg15 }), n),
		}
		result = append(result, agg)
	}
	return result
}

func sumField(items []*Monitor, get func(*Monitor) uint64) uint64 {
	var sum uint64
	for _, m := range items {
		sum += get(m)
	}
	return sum
}

func sumFieldF(items []*Monitor, get func(*Monitor) float64) float64 {
	var sum float64
	for _, m := range items {
		sum += get(m)
	}
	return sum
}

func avgU64(sum uint64, n int) uint64 {
	if n == 0 {
		return 0
	}
	return sum / uint64(n)
}

func avgF(sum float64, n int) float64 {
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}
