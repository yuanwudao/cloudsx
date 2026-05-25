package models

import (
	"time"
)

// sampleDown 如果数据点过多则均匀采样，跳过重复索引
func sampleDown(data []*Monitor, max int) []*Monitor {
	if len(data) <= max || max <= 1 {
		return data
	}
	result := make([]*Monitor, 0, max)
	step := float64(len(data)-1) / float64(max-1)
	prevIdx := -1
	for i := 0; i < max; i++ {
		idx := int(float64(i) * step)
		if idx >= len(data) {
			idx = len(data) - 1
		}
		if idx == prevIdx {
			continue
		}
		prevIdx = idx
		result = append(result, data[idx])
	}
	return result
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
			Timestamp:           key,
			CPUCoreCount:        items[0].CPUCoreCount,
			MemoryTotal:         items[0].MemoryTotal,
			MemoryUsed:          avgU64(sumField(items, func(m *Monitor) uint64 { return m.MemoryUsed }), n),
			MemoryFree:          avgU64(sumField(items, func(m *Monitor) uint64 { return m.MemoryFree }), n),
			MemoryUsedPercent:   avgF(sumFieldF(items, func(m *Monitor) float64 { return m.MemoryUsedPercent }), n),
			DiskTotal:           items[0].DiskTotal,
			DiskUsed:            avgU64(sumField(items, func(m *Monitor) uint64 { return m.DiskUsed }), n),
			DiskFree:            avgU64(sumField(items, func(m *Monitor) uint64 { return m.DiskFree }), n),
			DiskUsedPercent:     avgF(sumFieldF(items, func(m *Monitor) float64 { return m.DiskUsedPercent }), n),
			SwapTotal:           items[0].SwapTotal,
			SwapUsed:            avgU64(sumField(items, func(m *Monitor) uint64 { return m.SwapUsed }), n),
			SwapFree:            avgU64(sumField(items, func(m *Monitor) uint64 { return m.SwapFree }), n),
			SwapUsedPercent:     avgF(sumFieldF(items, func(m *Monitor) float64 { return m.SwapUsedPercent }), n),
			CPUUsagePercent:     avgF(sumFieldF(items, func(m *Monitor) float64 { return m.CPUUsagePercent }), n),
			IOReadCount:         avgU64(sumField(items, func(m *Monitor) uint64 { return m.IOReadCount }), n),
			IOWriteCount:        avgU64(sumField(items, func(m *Monitor) uint64 { return m.IOWriteCount }), n),
			IOReadBytes:         avgU64(sumField(items, func(m *Monitor) uint64 { return m.IOReadBytes }), n),
			IOWriteBytes:        avgU64(sumField(items, func(m *Monitor) uint64 { return m.IOWriteBytes }), n),
			NetBytesSent:        avgU64(sumField(items, func(m *Monitor) uint64 { return m.NetBytesSent }), n),
			NetBytesRecv:        avgU64(sumField(items, func(m *Monitor) uint64 { return m.NetBytesRecv }), n),
			NetPacketsSent:      avgU64(sumField(items, func(m *Monitor) uint64 { return m.NetPacketsSent }), n),
			NetPacketsRecv:      avgU64(sumField(items, func(m *Monitor) uint64 { return m.NetPacketsRecv }), n),
			LoadAvg1:            avgF(sumFieldF(items, func(m *Monitor) float64 { return m.LoadAvg1 }), n),
			LoadAvg5:            avgF(sumFieldF(items, func(m *Monitor) float64 { return m.LoadAvg5 }), n),
			LoadAvg15:           avgF(sumFieldF(items, func(m *Monitor) float64 { return m.LoadAvg15 }), n),
			TCPConnsEstablished: avgI(sumFieldI(items, func(m *Monitor) int { return m.TCPConnsEstablished }), n),
			TCPConnsTimeWait:    avgI(sumFieldI(items, func(m *Monitor) int { return m.TCPConnsTimeWait }), n),
			TCPConnsCloseWait:   avgI(sumFieldI(items, func(m *Monitor) int { return m.TCPConnsCloseWait }), n),
			ProcessCount:        items[n-1].ProcessCount,
			FDCount:             items[n-1].FDCount,
			Disks:               aggregateDisks(items),
			DiskIOs:             aggregateDiskIOs(items),
			NetInterfaces:       aggregateNetIFs(items),
		}
		result = append(result, agg)
	}
	return result
}

// aggregateDisks 按挂载点聚合磁盘数据
// 注意：瞬态设备（如USB）出现次数少于持久设备，平均值按各自出现次数计算
func aggregateDisks(items []*Monitor) []DiskInfo {
	type diskAcc struct {
		info         DiskInfo
		usedPctSum   float64
		freeSum      uint64
		usedSum      uint64
		inodesPctSum float64
		inodesUsed   uint64
		count        int
	}
	accMap := make(map[string]*diskAcc)
	var order []string
	for _, item := range items {
		for _, d := range item.Disks {
			if acc, ok := accMap[d.Mountpoint]; ok {
				acc.usedPctSum += d.UsedPercent
				acc.freeSum += d.Free
				acc.usedSum += d.Used
				acc.inodesPctSum += d.InodesPct
				acc.inodesUsed += d.InodesUsed
				acc.count++
			} else {
				accMap[d.Mountpoint] = &diskAcc{
					info: DiskInfo{Device: d.Device, Mountpoint: d.Mountpoint, Fstype: d.Fstype, Total: d.Total,
						InodesTotal: d.InodesTotal, InodesFree: d.InodesFree},
					usedPctSum: d.UsedPercent, freeSum: d.Free, usedSum: d.Used,
					inodesPctSum: d.InodesPct, inodesUsed: d.InodesUsed, count: 1,
				}
				order = append(order, d.Mountpoint)
			}
		}
	}
	result := make([]DiskInfo, 0, len(order))
	for _, mp := range order {
		acc := accMap[mp]
		d := acc.info
		d.UsedPercent = acc.usedPctSum / float64(acc.count)
		d.Free = acc.freeSum / uint64(acc.count)
		d.Used = acc.usedSum / uint64(acc.count)
		d.InodesUsed = acc.inodesUsed / uint64(acc.count)
		d.InodesPct = acc.inodesPctSum / float64(acc.count)
		d.InodesFree = d.InodesTotal - d.InodesUsed
		result = append(result, d)
	}
	return result
}

// aggregateNetIFs 按网卡名聚合流量数据
func aggregateNetIFs(items []*Monitor) []NetInterfaceInfo {
	type ifAcc struct {
		bytesSentSum   uint64
		bytesRecvSum   uint64
		packetsSentSum uint64
		packetsRecvSum uint64
		count          int
	}
	accMap := make(map[string]*ifAcc)
	var order []string
	for _, item := range items {
		for _, ni := range item.NetInterfaces {
			if acc, ok := accMap[ni.Name]; ok {
				acc.bytesSentSum += ni.BytesSent
				acc.bytesRecvSum += ni.BytesRecv
				acc.packetsSentSum += ni.PacketsSent
				acc.packetsRecvSum += ni.PacketsRecv
				acc.count++
			} else {
				accMap[ni.Name] = &ifAcc{
					bytesSentSum: ni.BytesSent, bytesRecvSum: ni.BytesRecv,
					packetsSentSum: ni.PacketsSent, packetsRecvSum: ni.PacketsRecv, count: 1,
				}
				order = append(order, ni.Name)
			}
		}
	}
	result := make([]NetInterfaceInfo, 0, len(order))
	for _, name := range order {
		acc := accMap[name]
		c := uint64(acc.count)
		result = append(result, NetInterfaceInfo{
			Name: name, BytesSent: acc.bytesSentSum / c, BytesRecv: acc.bytesRecvSum / c,
			PacketsSent: acc.packetsSentSum / c, PacketsRecv: acc.packetsRecvSum / c,
		})
	}
	return result
}

// aggregateDiskIOs 按设备名聚合磁盘IO数据
func aggregateDiskIOs(items []*Monitor) []DiskIOInfo {
	type dioAcc struct {
		readBytesSum  uint64
		writeBytesSum uint64
		readCountSum  uint64
		writeCountSum uint64
		count         int
	}
	accMap := make(map[string]*dioAcc)
	var order []string
	for _, item := range items {
		for _, dio := range item.DiskIOs {
			if acc, ok := accMap[dio.Name]; ok {
				acc.readBytesSum += dio.ReadBytes
				acc.writeBytesSum += dio.WriteBytes
				acc.readCountSum += dio.ReadCount
				acc.writeCountSum += dio.WriteCount
				acc.count++
			} else {
				accMap[dio.Name] = &dioAcc{
					readBytesSum: dio.ReadBytes, writeBytesSum: dio.WriteBytes,
					readCountSum: dio.ReadCount, writeCountSum: dio.WriteCount, count: 1,
				}
				order = append(order, dio.Name)
			}
		}
	}
	result := make([]DiskIOInfo, 0, len(order))
	for _, name := range order {
		acc := accMap[name]
		c := uint64(acc.count)
		result = append(result, DiskIOInfo{
			Name: name, ReadBytes: acc.readBytesSum / c, WriteBytes: acc.writeBytesSum / c,
			ReadCount: acc.readCountSum / c, WriteCount: acc.writeCountSum / c,
		})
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

func sumFieldI(items []*Monitor, get func(*Monitor) int) int {
	var sum int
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

func avgI(sum int, n int) int {
	if n == 0 {
		return 0
	}
	return sum / n
}
