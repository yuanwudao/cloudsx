package models

import (
	"compress/gzip"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

const monitorBufSize = 518400 // ~30 days at 5-second intervals
const maxReturnPoints = 8640

const (
	defaultAlertCPUThreshold  = 90.0
	defaultAlertMemThreshold  = 90.0
	defaultAlertDiskThreshold = 90.0
)

// DiskInfo 单个磁盘分区信息
type DiskInfo struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Fstype      string  `json:"fstype"`
	Total       uint64  `json:"total_bytes"`
	Used        uint64  `json:"used_bytes"`
	Free        uint64  `json:"free_bytes"`
	UsedPercent float64 `json:"used_percent"`
	InodesTotal uint64  `json:"inodes_total"`
	InodesUsed  uint64  `json:"inodes_used"`
	InodesFree  uint64  `json:"inodes_free"`
	InodesPct   float64 `json:"inodes_used_percent"`
}

// DiskIOInfo 单个磁盘设备IO信息
type DiskIOInfo struct {
	Name       string `json:"name"`
	ReadBytes  uint64 `json:"read_bytes"`
	WriteBytes uint64 `json:"write_bytes"`
	ReadCount  uint64 `json:"read_count"`
	WriteCount uint64 `json:"write_count"`
}

// NetInterfaceInfo 单个网络接口流量信息
type NetInterfaceInfo struct {
	Name        string `json:"name"`
	BytesSent   uint64 `json:"bytes_sent"`
	BytesRecv   uint64 `json:"bytes_recv"`
	PacketsSent uint64 `json:"packets_sent"`
	PacketsRecv uint64 `json:"packets_recv"`
}

// ProcessInfo 进程信息
type ProcessInfo struct {
	PID           int32   `json:"pid"`
	Name          string  `json:"name"`
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryPercent float32 `json:"memory_percent"`
	MemoryBytes   uint64  `json:"memory_bytes"`
}

// SystemInfo 系统基础信息
type SystemInfo struct {
	Hostname        string `json:"hostname"`
	OS              string `json:"os"`
	Platform        string `json:"platform"`
	PlatformVersion string `json:"platform_version"`
	KernelVersion   string `json:"kernel_version"`
	KernelArch      string `json:"kernel_arch"`
	Uptime          uint64 `json:"uptime_seconds"`
	ProcessCount    int    `json:"process_count"`
}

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

	// Swap指标
	SwapTotal       uint64  `json:"swap_total_bytes"`
	SwapUsed        uint64  `json:"swap_used_bytes"`
	SwapFree        uint64  `json:"swap_free_bytes"`
	SwapUsedPercent float64 `json:"swap_used_percent"`

	// 网络IO指标（总量）
	NetBytesSent   uint64 `json:"net_bytes_sent"`
	NetBytesRecv   uint64 `json:"net_bytes_recv"`
	NetPacketsSent uint64 `json:"net_packets_sent"`
	NetPacketsRecv uint64 `json:"net_packets_recv"`

	// 磁盘IO指标（总量）
	IOReadCount  uint64 `json:"io_read_count"`
	IOWriteCount uint64 `json:"io_write_count"`
	IOReadBytes  uint64 `json:"io_read_bytes"`
	IOWriteBytes uint64 `json:"io_write_bytes"`

	// 负载指标
	LoadAvg1  float64 `json:"load_avg_1"`
	LoadAvg5  float64 `json:"load_avg_5"`
	LoadAvg15 float64 `json:"load_avg_15"`

	// TCP连接状态
	TCPConnsEstablished int `json:"tcp_conns_established"`
	TCPConnsTimeWait    int `json:"tcp_conns_time_wait"`
	TCPConnsCloseWait   int `json:"tcp_conns_close_wait"`

	// 进程数
	ProcessCount int `json:"process_count"`

	// 文件描述符数（仅Linux）
	FDCount int `json:"fd_count"`

	// 所有磁盘分区
	Disks []DiskInfo `json:"disks"`

	// 每个磁盘设备的IO（增量）
	DiskIOs []DiskIOInfo `json:"disk_ios"`

	// 每个网卡的流量（增量）
	NetInterfaces []NetInterfaceInfo `json:"net_interfaces"`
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

type netIFCounters struct {
	BytesSent   uint64
	BytesRecv   uint64
	PacketsSent uint64
	PacketsRecv uint64
}

type diskDevCounters struct {
	ReadCount  uint64
	WriteCount uint64
	ReadBytes  uint64
	WriteBytes uint64
}

type monitorSnapshot struct {
	Entries   []*Monitor
	IDCounter int
	PrevNet   map[string]netIFCounters
	PrevDisk  map[string]diskDevCounters
	PrevValid bool
}

// AlertRecord 告警记录
type AlertRecord struct {
	Type      string    `json:"type"`
	Value     float64   `json:"value"`
	Threshold float64   `json:"threshold"`
	Message   string    `json:"message"`
	Time      time.Time `json:"time"`
}

const maxAlertHistory = 100

// MonitorModel 系统监控模型（内存环形缓冲区）
type MonitorModel struct {
	buf              []*Monitor
	head             int
	count            int
	idCounter        int
	prevNetCounters  map[string]netIFCounters
	prevDiskCounters map[string]diskDevCounters
	prevValid        bool
	initialized      bool
	latest           *Monitor
	mu               sync.RWMutex

	// 可配置告警阈值
	alertCPUThreshold  float64
	alertMemThreshold  float64
	alertDiskThreshold float64

	// 告警历史
	alerts []AlertRecord

	// 缓存：进程列表（避免每10秒重复4N次系统调用）
	cachedProcs    []ProcessInfo
	cachedProcsAt  time.Time

	// 缓存：系统信息（host.Info较重，30秒刷新一次）
	cachedSysInfo   *SystemInfo
	cachedSysInfoAt time.Time
}

// NewMonitorModel 创建系统监控模型实例
func NewMonitorModel() *MonitorModel {
	return &MonitorModel{
		buf:                make([]*Monitor, monitorBufSize),
		prevNetCounters:    make(map[string]netIFCounters),
		prevDiskCounters:   make(map[string]diskDevCounters),
		alertCPUThreshold:  defaultAlertCPUThreshold,
		alertMemThreshold:  defaultAlertMemThreshold,
		alertDiskThreshold: defaultAlertDiskThreshold,
		alerts:             make([]AlertRecord, 0, maxAlertHistory),
	}
}

func delta(current, previous uint64) uint64 {
	if current >= previous {
		return current - previous
	}
	// 计数器回绕（系统重启），丢弃本间隔
	return 0
}

// virtualIFPrefixes 虚拟网络接口前缀（包级变量避免每次分配）
var virtualIFPrefixes = []string{"lo", "docker", "veth", "br-", "cni", "flannel", "tun", "wg", "virbr"}

func isVirtualInterface(name string) bool {
	for _, p := range virtualIFPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// isLoopDevice 检查是否为loop/虚拟块设备
func isLoopDevice(name string) bool {
	return strings.HasPrefix(name, "loop") || strings.HasPrefix(name, "ram") || strings.HasPrefix(name, "sr")
}
// countTCPStates 解析/proc/net/tcp统计TCP连接状态（仅Linux）
func countTCPStates() (established, timeWait, closeWait int) {
	for _, path := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		for _, line := range lines[1:] {
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			switch fields[3] {
			case "01":
				established++
			case "06":
				timeWait++
			case "08":
				closeWait++
			}
		}
	}
	return
}

// Warmup 预热CPU采集器
func (m *MonitorModel) Warmup() {
	cpu.Percent(0, false)
}

// GetSystemInfo 获取系统基础信息（30秒缓存）
func (m *MonitorModel) GetSystemInfo() *SystemInfo {
	m.mu.RLock()
	if m.cachedSysInfo != nil && time.Since(m.cachedSysInfoAt) < 30*time.Second {
		info := *m.cachedSysInfo
		m.mu.RUnlock()
		return &info
	}
	m.mu.RUnlock()

	info := &SystemInfo{}
	hostInfo, err := host.Info()
	if err != nil {
		log.Printf("[Monitor] 获取系统信息失败: %v", err)
		return info
	}
	info.Hostname = hostInfo.Hostname
	info.OS = hostInfo.OS
	info.Platform = hostInfo.Platform
	info.PlatformVersion = hostInfo.PlatformVersion
	info.KernelVersion = hostInfo.KernelVersion
	info.KernelArch = hostInfo.KernelArch
	info.Uptime = hostInfo.Uptime
	info.ProcessCount = int(hostInfo.Procs)

	m.mu.Lock()
	m.cachedSysInfo = info
	m.cachedSysInfoAt = time.Now()
	m.mu.Unlock()
	return info
}

// GetTopProcesses 获取Top N进程（按CPU排序，10秒缓存）
func (m *MonitorModel) GetTopProcesses(n int) []ProcessInfo {
	m.mu.RLock()
	if m.cachedProcs != nil && time.Since(m.cachedProcsAt) < 10*time.Second {
		procs := make([]ProcessInfo, len(m.cachedProcs))
		copy(procs, m.cachedProcs)
		m.mu.RUnlock()
		if len(procs) > n {
			procs = procs[:n]
		}
		return procs
	}
	m.mu.RUnlock()

	pids, err := process.Pids()
	if err != nil {
		return nil
	}
	procs := make([]ProcessInfo, 0, len(pids))
	for _, pid := range pids {
		p, err := process.NewProcess(pid)
		if err != nil {
			continue
		}
		name, _ := p.Name()
		cpuPct, _ := p.CPUPercent()
		memPct, _ := p.MemoryPercent()
		var memBytes uint64
		if mi, err := p.MemoryInfo(); err == nil && mi != nil {
			memBytes = mi.RSS
		}
		procs = append(procs, ProcessInfo{
			PID:           pid,
			Name:          name,
			CPUPercent:    cpuPct,
			MemoryPercent: memPct,
			MemoryBytes:   memBytes,
		})
	}
	sort.Slice(procs, func(i, j int) bool {
		return procs[i].CPUPercent > procs[j].CPUPercent
	})

	m.mu.Lock()
	m.cachedProcs = procs
	m.cachedProcsAt = time.Now()
	m.mu.Unlock()

	if len(procs) > n {
		procs = procs[:n]
	}
	return procs
}

// CollectSystemMetrics 采集系统资源指标
func (m *MonitorModel) CollectSystemMetrics() (*Monitor, error) {
	metrics := &Monitor{}

	cpuPercent, err := cpu.Percent(0, false)
	if err != nil {
		return nil, fmt.Errorf("获取CPU使用率失败: %w", err)
	}
	if len(cpuPercent) > 0 {
		metrics.CPUUsagePercent = cpuPercent[0]
	}

	cpuCount, err := cpu.Counts(true)
	if err != nil {
		return nil, fmt.Errorf("获取CPU核心数失败: %w", err)
	}
	metrics.CPUCoreCount = cpuCount

	loadInfo, err := load.Avg()
	if err != nil {
		log.Printf("[Monitor] 获取系统负载失败: %v", err)
	} else {
		metrics.LoadAvg1 = loadInfo.Load1
		metrics.LoadAvg5 = loadInfo.Load5
		metrics.LoadAvg15 = loadInfo.Load15
	}

	memInfo, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("获取内存信息失败: %w", err)
	}
	metrics.MemoryTotal = memInfo.Total
	metrics.MemoryUsed = memInfo.Used
	metrics.MemoryFree = memInfo.Free
	metrics.MemoryUsedPercent = memInfo.UsedPercent

	swapInfo, err := mem.SwapMemory()
	if err != nil {
		log.Printf("[Monitor] 获取Swap信息失败: %v", err)
	} else {
		metrics.SwapTotal = swapInfo.Total
		metrics.SwapUsed = swapInfo.Used
		metrics.SwapFree = swapInfo.Free
		metrics.SwapUsedPercent = swapInfo.UsedPercent
	}

	diskPath := "/"
	if runtime.GOOS == "windows" {
		diskPath = "C:"
	}
	diskInfo, err := disk.Usage(diskPath)
	if err != nil {
		return nil, fmt.Errorf("获取磁盘信息失败: %w", err)
	}
	metrics.DiskTotal = diskInfo.Total
	metrics.DiskUsed = diskInfo.Used
	metrics.DiskFree = diskInfo.Free
	metrics.DiskUsedPercent = diskInfo.UsedPercent

	// 磁盘分区
	partitions, err := disk.Partitions(false)
	if err != nil {
		log.Printf("[Monitor] 获取磁盘分区失败: %v", err)
	} else {
		for _, p := range partitions {
			usage, err := disk.Usage(p.Mountpoint)
			if err != nil || usage == nil {
				continue
			}
			metrics.Disks = append(metrics.Disks, DiskInfo{
				Device:      p.Device,
				Mountpoint:  p.Mountpoint,
				Fstype:      p.Fstype,
				Total:       usage.Total,
				Used:        usage.Used,
				Free:        usage.Free,
				UsedPercent: usage.UsedPercent,
				InodesTotal: usage.InodesTotal,
				InodesUsed:  usage.InodesUsed,
				InodesFree:  usage.InodesFree,
				InodesPct:   usage.InodesUsedPercent,
			})
		}
	}

	// 网络IO（按接口）
	curNetMap := make(map[string]netIFCounters)
	netCounters, err := net.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("获取网络IO信息失败: %w", err)
	}
	for _, counter := range netCounters {
		if isVirtualInterface(counter.Name) {
			continue
		}
		curNetMap[counter.Name] = netIFCounters{
			BytesSent:   counter.BytesSent,
			BytesRecv:   counter.BytesRecv,
			PacketsSent: counter.PacketsSent,
			PacketsRecv: counter.PacketsRecv,
		}
	}

	// 磁盘IO（按设备，排除loop）
	curDiskMap := make(map[string]diskDevCounters)
	diskIO, err := disk.IOCounters()
	if err != nil {
		log.Printf("[Monitor] 获取磁盘IO失败: %v", err)
	} else {
		for name, dc := range diskIO {
			if isLoopDevice(name) {
				continue
			}
			curDiskMap[name] = diskDevCounters{
				ReadCount:  dc.ReadCount,
				WriteCount: dc.WriteCount,
				ReadBytes:  dc.ReadBytes,
				WriteBytes: dc.WriteBytes,
			}
		}
	}

	// TCP连接状态（直接解析/proc/net/tcp，比net.Connections遍历所有FD高效数个数量级）
	if runtime.GOOS == "linux" {
		est, tw, cw := countTCPStates()
		metrics.TCPConnsEstablished = est
		metrics.TCPConnsTimeWait = tw
		metrics.TCPConnsCloseWait = cw
	}

	// 进程数（复用GetSystemInfo缓存）
	// NOTE: GetSystemInfo内部也持有m.mu，必须在下面m.mu.Lock()之前调用
	sysInfo := m.GetSystemInfo()
	metrics.ProcessCount = sysInfo.ProcessCount

	// 文件描述符数（仅Linux）
	if runtime.GOOS == "linux" {
		if data, err := os.ReadFile("/proc/sys/fs/file-nr"); err == nil {
			fields := strings.Fields(string(data))
			if len(fields) >= 1 {
				var fd int
				if _, err := fmt.Sscanf(fields[0], "%d", &fd); err == nil {
					metrics.FDCount = fd
				}
			}
		}
	}

	// 计算增量
	m.mu.Lock()
	if m.prevValid {
		var totalSent, totalRecv, totalPSent, totalPRecv uint64
		netIFNames := sortedKeys(curNetMap)
		for _, name := range netIFNames {
			cur := curNetMap[name]
			var ds, dr, dps, dpr uint64
			if prev, ok := m.prevNetCounters[name]; ok {
				ds = delta(cur.BytesSent, prev.BytesSent)
				dr = delta(cur.BytesRecv, prev.BytesRecv)
				dps = delta(cur.PacketsSent, prev.PacketsSent)
				dpr = delta(cur.PacketsRecv, prev.PacketsRecv)
			}
			totalSent += ds
			totalRecv += dr
			totalPSent += dps
			totalPRecv += dpr
			metrics.NetInterfaces = append(metrics.NetInterfaces, NetInterfaceInfo{
				Name: name, BytesSent: ds, BytesRecv: dr, PacketsSent: dps, PacketsRecv: dpr,
			})
		}
		metrics.NetBytesSent = totalSent
		metrics.NetBytesRecv = totalRecv
		metrics.NetPacketsSent = totalPSent
		metrics.NetPacketsRecv = totalPRecv

		var totalReadB, totalWriteB, totalReadC, totalWriteC uint64
		diskDevNames := sortedKeys(curDiskMap)
		for _, name := range diskDevNames {
			cur := curDiskMap[name]
			var drb, dwb, drc, dwc uint64
			if prev, ok := m.prevDiskCounters[name]; ok {
				drb = delta(cur.ReadBytes, prev.ReadBytes)
				dwb = delta(cur.WriteBytes, prev.WriteBytes)
				drc = delta(cur.ReadCount, prev.ReadCount)
				dwc = delta(cur.WriteCount, prev.WriteCount)
			}
			totalReadB += drb
			totalWriteB += dwb
			totalReadC += drc
			totalWriteC += dwc
			metrics.DiskIOs = append(metrics.DiskIOs, DiskIOInfo{
				Name: name, ReadBytes: drb, WriteBytes: dwb, ReadCount: drc, WriteCount: dwc,
			})
		}
		metrics.IOReadBytes = totalReadB
		metrics.IOWriteBytes = totalWriteB
		metrics.IOReadCount = totalReadC
		metrics.IOWriteCount = totalWriteC
	}
	m.prevNetCounters = curNetMap
	m.prevDiskCounters = curDiskMap
	m.prevValid = true
	m.mu.Unlock()

	return metrics, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// checkAlerts 检查告警阈值并记录
func (m *MonitorModel) checkAlerts(metrics *Monitor) {
	m.mu.RLock()
	cpuThreshold := m.alertCPUThreshold
	memThreshold := m.alertMemThreshold
	diskThreshold := m.alertDiskThreshold
	m.mu.RUnlock()

	now := time.Now()
	m.addAlert("cpu", metrics.CPUUsagePercent, cpuThreshold,
		fmt.Sprintf("CPU使用率 %.1f%% 超过阈值 %.0f%%", metrics.CPUUsagePercent, cpuThreshold), now)
	m.addAlert("memory", metrics.MemoryUsedPercent, memThreshold,
		fmt.Sprintf("内存使用率 %.1f%% 超过阈值 %.0f%%", metrics.MemoryUsedPercent, memThreshold), now)
	m.addAlert("disk", metrics.DiskUsedPercent, diskThreshold,
		fmt.Sprintf("磁盘使用率 %.1f%% 超过阈值 %.0f%%", metrics.DiskUsedPercent, diskThreshold), now)
}

func (m *MonitorModel) addAlert(typ string, value, threshold float64, msg string, t time.Time) {
	if value <= threshold {
		return
	}
	log.Printf("[Monitor] 告警: %s", msg)
	m.mu.Lock()
	m.alerts = append(m.alerts, AlertRecord{
		Type: typ, Value: value, Threshold: threshold, Message: msg, Time: t,
	})
	if len(m.alerts) > maxAlertHistory {
		m.alerts = m.alerts[len(m.alerts)-maxAlertHistory:]
	}
	m.mu.Unlock()
}

// GetAlerts 获取告警历史
func (m *MonitorModel) GetAlerts() []AlertRecord {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]AlertRecord, len(m.alerts))
	copy(result, m.alerts)
	return result
}

// SetAlertThresholds 设置告警阈值
func (m *MonitorModel) SetAlertThresholds(cpu, mem, disk float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if cpu > 0 {
		m.alertCPUThreshold = cpu
	}
	if mem > 0 {
		m.alertMemThreshold = mem
	}
	if disk > 0 {
		m.alertDiskThreshold = disk
	}
}

// GetAlertThresholds 获取当前告警阈值
func (m *MonitorModel) GetAlertThresholds() (cpu, mem, disk float64) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.alertCPUThreshold, m.alertMemThreshold, m.alertDiskThreshold
}

// Save 采集并保存到内存环形缓冲区
func (m *MonitorModel) Save() (*Monitor, error) {
	metrics, err := m.CollectSystemMetrics()
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	if !m.initialized {
		// 首次采集仅初始化基准计数器，不写入环形缓冲区
		// 因为网络/磁盘IO增量需要前一帧数据才能计算
		m.initialized = true
		metrics.Timestamp = time.Now()
		m.latest = metrics
		m.mu.Unlock()
		return metrics, nil
	}

	m.idCounter++
	metrics.ID = m.idCounter
	metrics.Timestamp = time.Now()
	m.buf[m.head] = metrics
	m.head = (m.head + 1) % monitorBufSize
	if m.count < monitorBufSize {
		m.count++
	}
	m.latest = metrics
	m.mu.Unlock()

	m.checkAlerts(metrics)
	return metrics, nil
}

// GetLatest 获取最新一条监控数据
func (m *MonitorModel) GetLatest() *Monitor {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.latest
}

// Query 按时间范围查询监控数据
func (m *MonitorModel) Query(startTime, endTime time.Time) ([]*Monitor, error) {
	if startTime.IsZero() {
		startTime = time.Now().Add(-24 * time.Hour)
	}
	if endTime.IsZero() {
		endTime = time.Now()
	}

	filtered := m.filterByTime(startTime, endTime)
	if len(filtered) == 0 {
		return []*Monitor{}, nil
	}

	duration := endTime.Sub(startTime)
	if duration <= 12*time.Hour {
		return sampleDown(filtered, maxReturnPoints), nil
	}

	var truncateTo time.Duration
	if duration <= 3*24*time.Hour {
		truncateTo = time.Minute
	} else if duration <= 30*24*time.Hour {
		truncateTo = time.Hour
	} else {
		truncateTo = 24 * time.Hour
	}

	result := aggregate(filtered, truncateTo)
	return sampleDown(result, maxReturnPoints), nil
}


// filterByTime 二分查找环形缓冲区中时间范围内的数据
// 注意：返回浅拷贝（*Monitor指针），调用者不应修改返回的Monitor中的slice字段
func (m *MonitorModel) filterByTime(start, end time.Time) []*Monitor {
	m.mu.RLock()
	defer m.mu.RUnlock()

	n := m.count
	if n == 0 {
		return []*Monitor{}
	}

	if n < monitorBufSize {
		lo := sort.Search(n, func(i int) bool {
			return m.buf[i] != nil && !m.buf[i].Timestamp.Before(start)
		})
		hi := sort.Search(n, func(i int) bool {
			return m.buf[i] != nil && m.buf[i].Timestamp.After(end)
		})
		if lo >= hi {
			return []*Monitor{}
		}
		result := make([]*Monitor, hi-lo)
		copy(result, m.buf[lo:hi])
		return result
	}

	lo := sort.Search(n, func(i int) bool {
		d := m.buf[(m.head+i)%monitorBufSize]
		return d != nil && !d.Timestamp.Before(start)
	})
	hi := sort.Search(n, func(i int) bool {
		d := m.buf[(m.head+i)%monitorBufSize]
		return d != nil && d.Timestamp.After(end)
	})
	if lo >= hi {
		return []*Monitor{}
	}
	result := make([]*Monitor, hi-lo)
	for i := range result {
		result[i] = m.buf[(m.head+lo+i)%monitorBufSize]
	}
	return result
}

// SaveToFile 持久化监控数据到文件
func (m *MonitorModel) SaveToFile(path string) error {
	m.mu.RLock()
	entries := make([]*Monitor, 0, m.count)
	if m.count < monitorBufSize {
		for i := 0; i < m.count; i++ {
			if m.buf[i] != nil {
				entries = append(entries, m.buf[i])
			}
		}
	} else {
		for i := 0; i < monitorBufSize; i++ {
			idx := (m.head + i) % monitorBufSize
			if m.buf[idx] != nil {
				entries = append(entries, m.buf[idx])
			}
		}
	}
	snapshot := monitorSnapshot{
		Entries:   entries,
		IDCounter: m.idCounter,
		PrevNet:   m.prevNetCounters,
		PrevDisk:  m.prevDiskCounters,
		PrevValid: m.prevValid,
	}
	m.mu.RUnlock()

	// 原子写入：先写临时文件，成功后rename
	tmpPath := path + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}

	gz, err := gzip.NewWriterLevel(f, gzip.BestSpeed)
	if err != nil {
		f.Close()
		os.Remove(tmpPath)
		return err
	}

	if err := gob.NewEncoder(gz).Encode(snapshot); err != nil {
		gz.Close()
		f.Close()
		os.Remove(tmpPath)
		return err
	}

	if err := gz.Close(); err != nil {
		f.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, path)
}

// LoadFromFile 从文件加载监控数据
func (m *MonitorModel) LoadFromFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	var snapshot monitorSnapshot
	if err := gob.NewDecoder(gz).Decode(&snapshot); err != nil {
		return fmt.Errorf("解码监控数据失败: %w", err)
	}

	// 数据校验
	if len(snapshot.Entries) > monitorBufSize {
		log.Printf("[Monitor] 警告: 历史数据条数(%d)超过缓冲区大小(%d)，截断", len(snapshot.Entries), monitorBufSize)
		snapshot.Entries = snapshot.Entries[len(snapshot.Entries)-monitorBufSize:]
	}
	if snapshot.IDCounter < 0 {
		snapshot.IDCounter = 0
	}

	m.mu.Lock()
	for i, entry := range snapshot.Entries {
		m.buf[i] = entry
	}
	m.count = len(snapshot.Entries)
	m.head = m.count % monitorBufSize
	m.idCounter = snapshot.IDCounter
	if snapshot.PrevNet != nil {
		m.prevNetCounters = snapshot.PrevNet
	}
	if snapshot.PrevDisk != nil {
		m.prevDiskCounters = snapshot.PrevDisk
	}
	m.prevValid = snapshot.PrevValid
	m.initialized = true
	if m.count > 0 {
		m.latest = m.buf[(m.head-1+monitorBufSize)%monitorBufSize]
	}
	m.mu.Unlock()

	log.Printf("[Monitor] 已加载 %d 条历史监控数据", m.count)
	return nil
}
