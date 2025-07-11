package models

import (
    "time"
	"encoding/json"
	"fmt"

    "gorm.io/gorm"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// Monitor 资源监控记录
type Monitor struct {
    ID                uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Timestamp         time.Time `gorm:"index;not null" json:"timestamp"` // 采集时间戳

	// CPU指标
	CPUUsagePercent   float64 `json:"cpu_usage_percent"`    // CPU使用率(%)
	CPUCoreCount      int     `json:"cpu_core_count"`       // CPU核心数

	// 内存指标
	MemoryTotal       uint64  `json:"memory_total_bytes"`   // 总内存(字节)
	MemoryUsed        uint64  `json:"memory_used_bytes"`    // 已使用内存(字节)
	MemoryFree        uint64  `json:"memory_free_bytes"`    // 空闲内存(字节)
	MemoryUsedPercent float64 `json:"memory_used_percent"`  // 内存使用率(%)

	// 磁盘指标
	DiskTotal         uint64  `json:"disk_total_bytes"`     // 磁盘总容量(字节)
	DiskUsed          uint64  `json:"disk_used_bytes"`      // 磁盘已使用(字节)
	DiskFree          uint64  `json:"disk_free_bytes"`      // 磁盘空闲(字节)
	DiskUsedPercent   float64 `json:"disk_used_percent"`    // 磁盘使用率(%)

	// 网络IO指标
	NetBytesSent      uint64 `json:"net_bytes_sent"`       // 发送字节数
	NetBytesRecv      uint64 `json:"net_bytes_recv"`       // 接收字节数
	NetPacketsSent    uint64 `json:"net_packets_sent"`     // 发送数据包数
	NetPacketsRecv    uint64 `json:"net_packets_recv"`     // 接收数据包数

	// 磁盘IO指标
	IOReadCount       uint64 `json:"io_read_count"`    // 读操作次数
	IOWriteCount      uint64 `json:"io_write_count"`   // 写操作次数
	IOReadBytes       uint64 `json:"io_read_bytes"`    // 读取字节数
	IOWriteBytes      uint64 `json:"io_write_bytes"`   // 写入字节数
}

// TableName 设置表名
func (Monitor) TableName() string {
	return "monitors"
}

// BeforeCreate 自动设置时间戳
func (s *Monitor) BeforeCreate(tx *gorm.DB) error {
	s.Timestamp = time.Now()
	return nil
}

// MonitorModel 系统监控模型封装
type MonitorModel struct {
	db *gorm.DB
}

// NewMonitorModel 创建系统监控模型实例
func NewMonitorModel(db *gorm.DB) *MonitorModel {
	return &MonitorModel{db: db}
}

// CollectSystemMetrics 采集系统资源指标
func (m *MonitorModel) CollectSystemMetrics() (*Monitor, error) {
	metrics := &Monitor{}

	// 采集CPU指标
	cpuPercent, err := cpu.Percent(time.Second, false)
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

	// 采集内存指标
	memInfo, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("获取内存信息失败: %v", err)
	}
	metrics.MemoryTotal = memInfo.Total
	metrics.MemoryUsed = memInfo.Used
	metrics.MemoryFree = memInfo.Free
	metrics.MemoryUsedPercent = memInfo.UsedPercent

	// 采集磁盘指标
	diskInfo, err := disk.Usage("/") // Linux/macOS
	if err != nil {
		// 尝试Windows路径
		diskInfo, err = disk.Usage("C:")
		if err != nil {
			return nil, fmt.Errorf("获取磁盘信息失败: %v", err)
		}
	}
	metrics.DiskTotal = diskInfo.Total
	metrics.DiskUsed = diskInfo.Used
	metrics.DiskFree = diskInfo.Free
	metrics.DiskUsedPercent = diskInfo.UsedPercent

	// 采集网络IO指标
	netCounters, err := net.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("获取网络IO信息失败: %v", err)
	}
	for _, counter := range netCounters {
		metrics.NetBytesSent = counter.BytesSent
		metrics.NetBytesRecv = counter.BytesRecv
		metrics.NetPacketsSent = counter.PacketsSent
		metrics.NetPacketsRecv = counter.PacketsRecv
	}

	// 采集磁盘IO指标
	diskIO, err := disk.IOCounters()
	if err == nil {
		for _, io := range diskIO {
			metrics.IOReadCount = io.ReadCount
			metrics.IOWriteCount = io.WriteCount
			metrics.IOReadBytes = io.ReadBytes
			metrics.IOWriteBytes = io.WriteBytes
		}
	}

	return metrics, nil
}

// Save 保存系统监控数据并清理过期数据
func (m *MonitorModel) Save() (*Monitor, error) {
	// 采集系统指标
	metrics, err := m.CollectSystemMetrics()
	if err != nil {
		return nil, err
	}

	// 开启事务
	tx := m.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 保存新数据
	if err := tx.Create(metrics).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("保存监控数据失败: %v", err)
	}

	// 清理3个月前的数据
	threeMonthsAgo := time.Now().Add(-3 * 30 * 24 * time.Hour)
	result := tx.Where("timestamp < ?", threeMonthsAgo).Delete(&Monitor{})
	if result.Error != nil {
		tx.Rollback()
		return nil, fmt.Errorf("清理过期数据失败: %v", result.Error)
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("事务提交失败: %v", err)
	}

	return metrics, nil
}

// MarshalJSON 自定义JSON序列化，将Timestamp转换为2006-01-02 15:04:00格式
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

// Query 按时间范围查询监控数据
func (m *MonitorModel) Query(startTime, endTime time.Time) ([]*Monitor, error) {
	if startTime.IsZero() {
		startTime = time.Now().Add(-24 * time.Hour)
	}

	if endTime.IsZero() {
		endTime = time.Now()
	}

	duration := endTime.Sub(startTime)

	var groupBy string
    if duration <= 12*time.Hour {
        // 小于12小时：不设粒度
        groupBy = "timestamp"
    } else if duration <= 3*24*time.Hour {
        // 大于12小时小于3天：1分钟粒度
		groupBy = "strftime('%Y-%m-%d %H:%M:00', timestamp)"
    } else if duration <= 30*24*time.Hour {
		// 大于3天小于30天：1小时粒度
		groupBy = "strftime('%Y-%m-%d %H:00:00', timestamp)"
	} else {
        // 超过30天：1天粒度
        groupBy = "strftime('%Y-%m-%d 00:00:00', timestamp)"
    }

	type tempMonitor struct {
        Timestamp         string  `json:"timestamp"`
        ID                uint    `json:"id"`
        CPUUsagePercent   float64 `json:"cpu_usage_percent"`
        CPUCoreCount      int     `json:"cpu_core_count"`
        MemoryUsedPercent float64 `json:"memory_used_percent"`
        DiskUsedPercent   float64 `json:"disk_used_percent"`
        IOReadCount       uint64  `json:"io_read_count"`
        IOWriteCount      uint64  `json:"io_write_count"`
        IOReadBytes       uint64  `json:"io_read_bytes"`
        IOWriteBytes      uint64  `json:"io_write_bytes"`
        NetBytesSent      uint64  `json:"net_bytes_sent"`
        NetBytesRecv      uint64  `json:"net_bytes_recv"`
        NetPacketsSent    uint64  `json:"net_packets_sent"`
        NetPacketsRecv    uint64  `json:"net_packets_recv"`
    }

	var tempList []tempMonitor
	query := m.db.Table("monitors")

	if groupBy != "timestamp" {
		query = query.Select(fmt.Sprintf(`
			%s as timestamp,
			AVG(cpu_usage_percent) as cpu_usage_percent,
			MAX(cpu_core_count) as cpu_core_count,
			AVG(memory_used_percent) as memory_used_percent,
			AVG(disk_used_percent) as disk_used_percent,
			CAST(AVG(io_read_count) AS INTEGER) as io_read_count,
            CAST(AVG(io_write_count) AS INTEGER) as io_write_count,
            CAST(AVG(io_read_bytes) AS INTEGER) as io_read_bytes,
            CAST(AVG(io_write_bytes) AS INTEGER) as io_write_bytes,
            CAST(AVG(net_bytes_sent) AS INTEGER) as net_bytes_sent,
            CAST(AVG(net_bytes_recv) AS INTEGER) as net_bytes_recv,
            CAST(AVG(net_packets_sent) AS INTEGER) as net_packets_sent,
            CAST(AVG(net_packets_recv) AS INTEGER) as net_packets_recv,
			MAX(id) as id
		`, groupBy)).Group(groupBy)
	}

    query = query.Where("timestamp BETWEEN ? AND ?", startTime, endTime).Order("timestamp ASC")
	if err := query.Find(&tempList).Error; err != nil {
		return nil, err
	}

	var list []*Monitor
    for _, temp := range tempList {
        ts, err := time.Parse("2006-01-02T15:04:05.9999999-07:00", temp.Timestamp)
        if err != nil {
            ts = time.Now()
        }

        list = append(list, &Monitor{
            ID:                temp.ID,
            Timestamp:         ts,
            CPUUsagePercent:   temp.CPUUsagePercent,
            CPUCoreCount:      temp.CPUCoreCount,
            MemoryUsedPercent: temp.MemoryUsedPercent,
            DiskUsedPercent:   temp.DiskUsedPercent,
            IOReadCount:       temp.IOReadCount,
            IOWriteCount:      temp.IOWriteCount,
            IOReadBytes:       temp.IOReadBytes,
            IOWriteBytes:      temp.IOWriteBytes,
            NetBytesSent:      temp.NetBytesSent,
            NetBytesRecv:      temp.NetBytesRecv,
            NetPacketsSent:    temp.NetPacketsSent,
            NetPacketsRecv:    temp.NetPacketsRecv,
        })
    }

    return list, nil
}