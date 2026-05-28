<template>
    <el-card>
        <template #header>
            <el-form :inline="true" :model="search">
                <el-form-item label="时间段">
                    <SelectDate :start="search.start_time" :end="search.end_time" @change="chooseDate" />
                </el-form-item>
                <el-form-item>
                    <el-button type="primary" size="small" @click="doSearch">查询</el-button>
                    <el-icon class="refresh" @click="doSearch" size="18"><Refresh /></el-icon>
                    <el-button size="small" @click="exportCSV" style="margin-left:10px">导出CSV</el-button>
                    <el-button size="small" @click="openAlertConfig" style="margin-left:10px">告警设置</el-button>
                    <el-button :type="autoRefresh ? 'success' : 'info'" size="small" @click="toggleAutoRefresh" style="margin-left:10px">
                        {{ autoRefresh ? '自动刷新中' : '已暂停' }}
                    </el-button>
                </el-form-item>
            </el-form>
        </template>

        <el-alert v-if="errorMsg" :title="errorMsg" type="error" show-icon closable @close="errorMsg=''" style="margin-bottom:12px" />

        <!-- 系统信息 -->
        <el-descriptions v-if="systemInfo" :column="4" border size="small" style="margin-bottom:20px">
            <el-descriptions-item label="主机名">{{ systemInfo.hostname }}</el-descriptions-item>
            <el-descriptions-item label="系统">{{ systemInfo.platform }} {{ systemInfo.platform_version }}</el-descriptions-item>
            <el-descriptions-item label="内核">{{ systemInfo.kernel_version }}</el-descriptions-item>
            <el-descriptions-item label="架构">{{ systemInfo.kernel_arch }}</el-descriptions-item>
            <el-descriptions-item label="运行时间">{{ formatUptime(systemInfo.uptime_seconds) }}</el-descriptions-item>
            <el-descriptions-item label="进程数">{{ systemInfo.process_count }}</el-descriptions-item>
        </el-descriptions>

        <!-- 告警 -->
        <el-collapse v-if="alerts.length > 0" style="margin-bottom:20px">
            <el-collapse-item :title="`最近告警 (${alerts.length})`">
                <el-table :data="alerts.slice(-10).reverse()" stripe size="small" max-height="250">
                    <el-table-column prop="time" label="时间" width="170">
                        <template #default="{ row }">{{ row.time?.replace('T', ' ')?.slice(0, 19) }}</template>
                    </el-table-column>
                    <el-table-column prop="type" label="类型" width="80" />
                    <el-table-column prop="message" label="告警内容" />
                </el-table>
            </el-collapse-item>
        </el-collapse>

        <div v-if="loading" v-loading="true" style="height:100px"></div>

        <template v-if="!loading">
            <!-- CPU -->
            <div class="title">CPU监控 (核心数: {{ cpuCoreCount }})</div>
            <el-row class="row">
                <el-col :span="12"><ECharts v-if="optionCpuUse" :option="optionCpuUse" /></el-col>
                <el-col :span="12"><ECharts v-if="optionLoadAvg" :option="optionLoadAvg" /></el-col>
            </el-row>

            <!-- 内存 -->
            <div class="title">内存监控</div>
            <el-row class="row">
                <el-col :span="12"><ECharts v-if="optionMemUse" :option="optionMemUse" /></el-col>
                <el-col :span="12"><ECharts v-if="optionMemSize" :option="optionMemSize" /></el-col>
            </el-row>

            <!-- Swap -->
            <div class="title">Swap监控</div>
            <el-row class="row">
                <el-col :span="12"><ECharts v-if="optionSwapUse" :option="optionSwapUse" /></el-col>
                <el-col :span="12"><ECharts v-if="optionSwapSize" :option="optionSwapSize" /></el-col>
            </el-row>

            <!-- TCP连接 -->
            <div class="title">TCP连接状态</div>
            <el-row class="row">
                <el-col :span="12"><ECharts v-if="optionTCP" :option="optionTCP" /></el-col>
            </el-row>

            <!-- 磁盘 -->
            <div class="title">磁盘监控</div>
            <el-row class="row">
                <el-col :span="12"><ECharts v-if="optionDiskSize" :option="optionDiskSize" /></el-col>
                <el-col :span="12"><ECharts v-if="optionDiskUse" :option="optionDiskUse" /></el-col>
            </el-row>
            <div v-for="(disk, idx) in diskPartitions" :key="'disk-'+idx" style="margin-bottom: 10px;">
                <div class="title">磁盘分区: {{ disk.mountpoint }} ({{ disk.device }})</div>
                <el-descriptions :column="3" border size="small" style="margin-bottom:8px">
                    <el-descriptions-item label="容量">{{ formatBytes(disk.total_bytes) }}</el-descriptions-item>
                    <el-descriptions-item label="已用">{{ formatBytes(disk.used_bytes) }} ({{ disk.used_percent?.toFixed(1) }}%)</el-descriptions-item>
                    <el-descriptions-item label="Inode使用">{{ disk.inodes_used }}/{{ disk.inodes_total }} ({{ disk.inodes_used_percent?.toFixed(1) }}%)</el-descriptions-item>
                </el-descriptions>
                <el-row class="row">
                    <el-col :span="12"><ECharts v-if="diskCharts[idx]" :option="diskCharts[idx]" /></el-col>
                    </el-row>
            </div>

            <!-- 磁盘IO -->
            <div class="title">磁盘IO监控（总）</div>
            <el-row class="row">
                <el-col :span="12"><ECharts v-if="optionDiskReadRate" :option="optionDiskReadRate" /></el-col>
                <el-col :span="12"><ECharts v-if="optionDiskWriteRate" :option="optionDiskWriteRate" /></el-col>
            </el-row>
            <el-row class="row">
                <el-col :span="12"><ECharts v-if="optionDiskReadCount" :option="optionDiskReadCount" /></el-col>
                <el-col :span="12"><ECharts v-if="optionDiskWriteCount" :option="optionDiskWriteCount" /></el-col>
            </el-row>
            <div v-for="(d, idx) in diskIODeviceNames" :key="'dio-'+idx" style="margin-bottom: 10px;">
                <div class="title">磁盘IO: {{ d }}</div>
                <el-row class="row">
                    <el-col :span="12"><ECharts v-if="diskIOCharts[idx]" :option="diskIOCharts[idx]" /></el-col>
                    </el-row>
            </div>

            <!-- 网络 -->
            <div class="title">网络监控（总）</div>
            <el-row class="row">
                <el-col :span="12"><ECharts v-if="optionNetUp" :option="optionNetUp" /></el-col>
                <el-col :span="12"><ECharts v-if="optionNetDown" :option="optionNetDown" /></el-col>
            </el-row>
            <el-row class="row">
                <el-col :span="12"><ECharts v-if="optionNetPktSent" :option="optionNetPktSent" /></el-col>
                <el-col :span="12"><ECharts v-if="optionNetPktRecv" :option="optionNetPktRecv" /></el-col>
            </el-row>
            <div v-for="(n, idx) in netIFNames" :key="'nic-'+idx" style="margin-bottom: 10px;">
                <div class="title">网卡: {{ n }}</div>
                <el-row class="row">
                    <el-col :span="12"><ECharts v-if="netIFCharts[idx]" :option="netIFCharts[idx]" /></el-col>
                    </el-row>
            </div>

            <!-- Top进程 -->
            <div class="title">Top进程</div>
            <el-table :data="topProcesses" stripe size="small" style="margin-bottom:20px" max-height="400" default-sort="{ prop: 'cpu_percent', order: 'descending' }">
                <el-table-column prop="pid" label="PID" width="80" sortable />
                <el-table-column prop="name" label="名称" min-width="200" />
                <el-table-column label="CPU%" width="100" sortable :sort-method="(a,b) => a.cpu_percent - b.cpu_percent">
                    <template #default="{ row }">{{ row.cpu_percent?.toFixed(1) }}</template>
                </el-table-column>
                <el-table-column label="内存%" width="100" sortable :sort-method="(a,b) => a.memory_percent - b.memory_percent">
                    <template #default="{ row }">{{ row.memory_percent?.toFixed(1) }}</template>
                </el-table-column>
                <el-table-column label="内存(MB)" width="120" sortable :sort-method="(a,b) => a.memory_bytes - b.memory_bytes">
                    <template #default="{ row }">{{ (row.memory_bytes / 1024 / 1024).toFixed(1) }}</template>
                </el-table-column>
            </el-table>
        </template>
        <el-dialog v-model="alertConfigVisible" title="告警设置" width="450px">
            <el-form :model="alertConfig" label-width="120px" v-loading="alertConfigLoading">
                <el-form-item label="CPU 阈值 (%)">
                    <el-input-number v-model="alertConfig.cpu_threshold" :min="1" :max="100" :step="1" />
                    <span class="threshold-hint">超过此值触发告警</span>
                </el-form-item>
                <el-form-item label="内存阈值 (%)">
                    <el-input-number v-model="alertConfig.mem_threshold" :min="1" :max="100" :step="1" />
                    <span class="threshold-hint">超过此值触发告警</span>
                </el-form-item>
                <el-form-item label="磁盘阈值 (%)">
                    <el-input-number v-model="alertConfig.disk_threshold" :min="1" :max="100" :step="1" />
                    <span class="threshold-hint">任一分区超过此值触发告警</span>
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="alertConfigVisible = false">取消</el-button>
                <el-button type="primary" @click="saveAlertConfig">保存</el-button>
            </template>
        </el-dialog>
    </el-card>
</template>

<script setup>
import { ref, onBeforeUnmount } from 'vue';
import api from '@/utils/api.js';
import utils from '@/utils/utils.js';
import SelectDate from '@/components/select/SelectDate.vue';
import { Refresh } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';
import ECharts from '@/components/ECharts.vue';

const COLLECT_INTERVAL = 5;

const timeoutId = ref(null);
const procTimeoutId = ref(null);
const optionCpuUse = ref(null);
const optionLoadAvg = ref(null);
const optionMemUse = ref(null);
const optionMemSize = ref(null);
const optionSwapUse = ref(null);
const optionSwapSize = ref(null);
const optionTCP = ref(null);
const optionDiskSize = ref(null);
const optionDiskUse = ref(null);
const optionDiskReadRate = ref(null);
const optionDiskWriteRate = ref(null);
const optionDiskReadCount = ref(null);
const optionDiskWriteCount = ref(null);
const optionNetUp = ref(null);
const optionNetDown = ref(null);
const optionNetPktSent = ref(null);
const optionNetPktRecv = ref(null);
const cpuCoreCount = ref(0);
const diskPartitions = ref([]);
const diskCharts = ref({});
const diskIODeviceNames = ref([]);
const diskIOCharts = ref({});
const netIFNames = ref([]);
const netIFCharts = ref({});
const systemInfo = ref(null);
const topProcesses = ref([]);
const alerts = ref([]);
const alertConfigVisible = ref(false);
const alertConfigLoading = ref(false);
const alertConfig = ref({
    cpu_threshold: 0,
    mem_threshold: 0,
    disk_threshold: 0
});
const loading = ref(true);
const firstLoad = ref(true);
const errorMsg = ref('');
const search = ref({
    start_time: utils.date('Y-m-d H:i:s', Math.floor(Date.now() / 1000) - 300),
    end_time: utils.date('Y-m-d H:i:s', Math.floor(Date.now() / 1000))
});
const autoRefresh = ref(true);

const chooseDate = value => {
    search.start_time = value ? value[0] : '';
    search.end_time = value ? value[1] : '';
    autoRefresh.value = !value;
}

const toggleAutoRefresh = () => {
    autoRefresh.value = !autoRefresh.value;
    if (autoRefresh.value) {
        slideTimeWindow();
        getMonitorData();
    }
}

const doSearch = () => {
    clearTimeout(timeoutId.value);
    getMonitorData();
}

const exportCSV = () => {
    api.get('/api/monitor/export', search.value, { responseType: 'blob' }).then(res => {
        const url = URL.createObjectURL(new Blob([res], { type: 'text/csv;charset=utf-8' }));
        const a = document.createElement('a');
        a.href = url;
        a.download = 'monitor_export.csv';
        a.click();
        URL.revokeObjectURL(url);
    }).catch(() => {
        errorMsg.value = '导出CSV失败';
    });
}

const formatUptime = seconds => {
    const d = Math.floor(seconds / 86400);
    const h = Math.floor((seconds % 86400) / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    if (d > 0) return `${d}天${h}小时${m}分`;
    if (h > 0) return `${h}小时${m}分`;
    return `${m}分`;
}

const KB = 1024;
const MB = 1024 * 1024;
const GB = 1024 * 1024 * 1024;

const formatBytes = bytes => {
    if (bytes >= GB) return (bytes / GB).toFixed(2) + ' GB';
    if (bytes >= MB) return (bytes / MB).toFixed(2) + ' MB';
    if (bytes >= KB) return (bytes / KB).toFixed(2) + ' KB';
    return bytes + ' B';
}

const makeOption = (title, unit, data) => {
    return {
        title: { text: title + (unit ? '(' + unit + ')' : ''), textStyle: { color: "#808080", fontSize: 12 }, left: "0", top: "10" },
        tooltip: { trigger: 'axis', formatter: params => `${params[0].name}：${params[0].value}${unit || ''}` },
        grid: { left: 50, right: 15, top: 40, bottom: 40 },
        dataZoom: [{ type: 'inside' }],
        xAxis: { type: 'category', data: data.map(item => item.time), axisLabel: { color: "#808080", fontSize: 12 }, axisLine: { show: false }, axisTick: { show: false }, splitLine: { show: false } },
        yAxis: { min: 0, nameTextStyle: { color: '#808080', fontSize: 12 }, axisLabel: { color: "#808080", fontSize: 12 }, axisLine: { show: false }, axisTick: { show: false }, splitLine: { show: true, lineStyle: { color: 'rgba(0,0,0,0.15)' } } },
        series: [{ type: 'line', smooth: true, z: 1, itemStyle: { color: '#409EFF' }, lineStyle: { color: '#409EFF', width: 1 }, areaStyle: { opacity: 0.15 }, data: data.map(item => item.value) }]
    }
}

const makeMultiOption = (title, unit, seriesData) => {
    const colors = ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399'];
    return {
        title: { text: title + (unit ? '(' + unit + ')' : ''), textStyle: { color: "#808080", fontSize: 12 }, left: "0", top: "10" },
        tooltip: { trigger: 'axis' },
        legend: { data: seriesData.map(s => s.name), top: 0, right: 0, textStyle: { color: "#808080", fontSize: 12 } },
        grid: { left: 50, right: 15, top: 40, bottom: 40 },
        dataZoom: [{ type: 'inside' }],
        xAxis: { type: 'category', data: seriesData[0].data.map(item => item.time), axisLabel: { color: "#808080", fontSize: 12 }, axisLine: { show: false }, axisTick: { show: false }, splitLine: { show: false } },
        yAxis: { min: 0, nameTextStyle: { color: '#808080', fontSize: 12 }, axisLabel: { color: "#808080", fontSize: 12 }, axisLine: { show: false }, axisTick: { show: false }, splitLine: { show: true, lineStyle: { color: 'rgba(0,0,0,0.15)' } } },
        series: seriesData.map((s, i) => ({ name: s.name, type: 'line', smooth: true, z: 1, itemStyle: { color: colors[i % colors.length] }, lineStyle: { color: colors[i % colors.length], width: 1 }, areaStyle: { opacity: 0.1 }, data: s.data.map(item => item.value) }))
    }
}

const formatTimestamp = timestamp => {
    const duration = Math.floor(new Date(search.value.end_time).getTime() / 1000) - Math.floor(new Date(search.value.start_time).getTime() / 1000);
    if (duration <= 3600) return timestamp.slice(11, 16);
    if (duration <= 86400) return timestamp.slice(5, 16);
    return timestamp.slice(0, 16);
}

const slideTimeWindow = () => {
    const now = Math.floor(Date.now() / 1000);
    const range = Math.floor(new Date(search.value.start_time).getTime() / 1000);
    search.value.start_time = utils.date('Y-m-d H:i:s', now - (Math.floor(new Date(search.value.end_time).getTime() / 1000) - range));
    search.value.end_time = utils.date('Y-m-d H:i:s', now);
}

const fetchAlerts = () => {
    api.get('/api/monitor/alerts').then(res => { if (res) alerts.value = res; }).catch(() => {});
};

const openAlertConfig = () => {
    alertConfigVisible.value = true;
    alertConfigLoading.value = true;
    api.get('/api/monitor/alert_config').then(res => {
        alertConfig.value = {
            cpu_threshold: res.cpu_threshold || 0,
            mem_threshold: res.mem_threshold || 0,
            disk_threshold: res.disk_threshold || 0
        };
    }).catch(() => {
        ElMessage.error('获取告警配置失败');
    }).finally(() => {
        alertConfigLoading.value = false;
    });
};

const saveAlertConfig = () => {
    alertConfigLoading.value = true;
    api.post('/api/monitor/alert_config', {
        cpu_threshold: alertConfig.value.cpu_threshold || 0,
        mem_threshold: alertConfig.value.mem_threshold || 0,
        disk_threshold: alertConfig.value.disk_threshold || 0
    }).then(() => {
        ElMessage.success('告警阈值已更新');
        alertConfigVisible.value = false;
    }).catch(() => {
        ElMessage.error('保存告警配置失败');
    }).finally(() => {
        alertConfigLoading.value = false;
    });
};

const scheduleRefresh = () => {
    timeoutId.value = setTimeout(() => {
        if (!autoRefresh.value) return;
        if (document.visibilityState !== 'visible') { scheduleRefresh(); return; }
        slideTimeWindow();
        getMonitorData();
        fetchAlerts();
    }, 5000);
}

const handleVisibilityChange = () => {
    if (document.visibilityState === 'visible' && autoRefresh.value) {
        clearTimeout(timeoutId.value);
        slideTimeWindow();
        getMonitorData();
    }
};

// 系统信息（只取一次）
api.get('/api/monitor/system').then(res => { if (res) systemInfo.value = res; });

// 告警历史随自动刷新更新
fetchAlerts();

// 进程列表
const fetchProcesses = () => {
    api.get('/api/monitor/processes').then(res => {
        topProcesses.value = res || [];
        procTimeoutId.value = setTimeout(fetchProcesses, 10000);
    }).catch(() => {
        procTimeoutId.value = setTimeout(fetchProcesses, 10000);
    });
};
fetchProcesses();

const getMonitorData = () => {
    if (firstLoad.value) loading.value = true;
    errorMsg.value = '';
    api.get('/api/monitor/list', search.value).then(res => {
        loading.value = false;
        firstLoad.value = false;
        if (!res || res.length === 0) {
            scheduleRefresh();
            return;
        }

        cpuCoreCount.value = res[0].cpu_core_count || 0;

        // 磁盘分区
        if (res[0].disks && res[0].disks.length > 0) {
            diskPartitions.value = res[0].disks;
            const charts = {};
            res[0].disks.forEach((d, idx) => {
                charts[idx] = makeOption(`磁盘使用率 - ${d.mountpoint}`, '%', res.map(item => {
                    const match = (item.disks || []).find(dd => dd.mountpoint === d.mountpoint);
                    return { time: formatTimestamp(item.timestamp), value: match ? Number(match.used_percent).toFixed(0) : '0' };
                }));
            });
            diskCharts.value = charts;
        }

        // 磁盘IO按设备
        if (res[0].disk_ios && res[0].disk_ios.length > 0) {
            diskIODeviceNames.value = res[0].disk_ios.map(d => d.name);
            const charts = {};
            res[0].disk_ios.forEach((d, idx) => {
                charts[idx] = makeMultiOption(`IO速率 - ${d.name}`, 'KB/s', [
                    { name: '读取', data: res.map(item => { const m = (item.disk_ios || []).find(x => x.name === d.name); return { time: formatTimestamp(item.timestamp), value: m ? (m.read_bytes / 1024 / COLLECT_INTERVAL).toFixed(2) : '0' }; }) },
                    { name: '写入', data: res.map(item => { const m = (item.disk_ios || []).find(x => x.name === d.name); return { time: formatTimestamp(item.timestamp), value: m ? (m.write_bytes / 1024 / COLLECT_INTERVAL).toFixed(2) : '0' }; }) },
                ]);
            });
            diskIOCharts.value = charts;
        } else {
            diskIODeviceNames.value = [];
            diskIOCharts.value = {};
        }

        // 网卡
        if (res[0].net_interfaces && res[0].net_interfaces.length > 0) {
            netIFNames.value = res[0].net_interfaces.map(n => n.name);
            const charts = {};
            res[0].net_interfaces.forEach((n, idx) => {
                charts[idx] = makeMultiOption(`流量 - ${n.name}`, 'KB/s', [
                    { name: '上行', data: res.map(item => { const m = (item.net_interfaces || []).find(x => x.name === n.name); return { time: formatTimestamp(item.timestamp), value: m ? (m.bytes_sent / 1024 / COLLECT_INTERVAL).toFixed(2) : '0' }; }) },
                    { name: '下行', data: res.map(item => { const m = (item.net_interfaces || []).find(x => x.name === n.name); return { time: formatTimestamp(item.timestamp), value: m ? (m.bytes_recv / 1024 / COLLECT_INTERVAL).toFixed(2) : '0' }; }) },
                ]);
            });
            netIFCharts.value = charts;
        } else {
            netIFNames.value = [];
            netIFCharts.value = {};
        }

        // 单次遍历提取所有图表数据，避免14次独立.map()
        const cpuD = [], load1 = [], load5 = [], load15 = [];
        const memUseD = [], memSizeD = [], swapUseD = [], swapSizeD = [];
        const tcpEst = [], tcpTW = [], tcpCW = [];
        const diskSizeD = [], diskUseD = [];
        const netUpD = [], netDownD = [], netPktSentD = [], netPktRecvD = [];
        const diskReadRateD = [], diskWriteRateD = [], diskReadCntD = [], diskWriteCntD = [];
        for (const item of res) {
            const t = formatTimestamp(item.timestamp);
            cpuD.push({ time: t, value: Number(item.cpu_usage_percent).toFixed(0) });
            load1.push({ time: t, value: Number(item.load_avg_1).toFixed(2) });
            load5.push({ time: t, value: Number(item.load_avg_5).toFixed(2) });
            load15.push({ time: t, value: Number(item.load_avg_15).toFixed(2) });
            memUseD.push({ time: t, value: Number(item.memory_used_percent).toFixed(0) });
            memSizeD.push({ time: t, value: Number(item.memory_used_bytes / MB).toFixed(2) });
            swapUseD.push({ time: t, value: Number(item.swap_used_percent || 0).toFixed(0) });
            swapSizeD.push({ time: t, value: Number((item.swap_used_bytes || 0) / MB).toFixed(2) });
            tcpEst.push({ time: t, value: item.tcp_conns_established || 0 });
            tcpTW.push({ time: t, value: item.tcp_conns_time_wait || 0 });
            tcpCW.push({ time: t, value: item.tcp_conns_close_wait || 0 });
            diskSizeD.push({ time: t, value: Number(item.disk_used_bytes / GB).toFixed(2) });
            diskUseD.push({ time: t, value: Number(item.disk_used_percent).toFixed(0) });
            netUpD.push({ time: t, value: Number(item.net_bytes_sent / KB / COLLECT_INTERVAL).toFixed(2) });
            netDownD.push({ time: t, value: Number(item.net_bytes_recv / KB / COLLECT_INTERVAL).toFixed(2) });
            netPktSentD.push({ time: t, value: Number(item.net_packets_sent / COLLECT_INTERVAL).toFixed(0) });
            netPktRecvD.push({ time: t, value: Number(item.net_packets_recv / COLLECT_INTERVAL).toFixed(0) });
            diskReadRateD.push({ time: t, value: Number(item.io_read_bytes / KB / COLLECT_INTERVAL).toFixed(2) });
            diskWriteRateD.push({ time: t, value: Number(item.io_write_bytes / KB / COLLECT_INTERVAL).toFixed(2) });
            diskReadCntD.push({ time: t, value: item.io_read_count });
            diskWriteCntD.push({ time: t, value: item.io_write_count });
        }

        optionCpuUse.value = makeOption('CPU使用率', '%', cpuD);
        optionLoadAvg.value = makeMultiOption('系统负载', '', [
            { name: '1min', data: load1 },
            { name: '5min', data: load5 },
            { name: '15min', data: load15 },
        ]);
        optionMemUse.value = makeOption('内存使用率', '%', memUseD);
        optionMemSize.value = makeOption('内存使用量', 'MB', memSizeD);
        optionSwapUse.value = makeOption('Swap使用率', '%', swapUseD);
        optionSwapSize.value = makeOption('Swap使用量', 'MB', swapSizeD);

        // TCP
        optionTCP.value = makeMultiOption('TCP连接数', '', [
            { name: 'ESTABLISHED', data: tcpEst },
            { name: 'TIME_WAIT', data: tcpTW },
            { name: 'CLOSE_WAIT', data: tcpCW },
        ]);

        optionDiskSize.value = makeOption('磁盘使用量', 'GB', diskSizeD);
        optionDiskUse.value = makeOption('磁盘使用率', '%', diskUseD);
        optionNetUp.value = makeOption('网络上行速率', 'KB/s', netUpD);
        optionNetDown.value = makeOption('网络下行速率', 'KB/s', netDownD);
        optionNetPktSent.value = makeOption('网络发包速率', '个/s', netPktSentD);
        optionNetPktRecv.value = makeOption('网络收包速率', '个/s', netPktRecvD);
        optionDiskReadRate.value = makeOption('磁盘读取速率', 'KB/s', diskReadRateD);
        optionDiskWriteRate.value = makeOption('磁盘写入速率', 'KB/s', diskWriteRateD);
        optionDiskReadCount.value = makeOption('磁盘读取次数/间隔', '', diskReadCntD);
        optionDiskWriteCount.value = makeOption('磁盘写入次数/间隔', '', diskWriteCntD);

        scheduleRefresh();
    }).catch(err => {
        loading.value = false;
        errorMsg.value = '获取监控数据失败';
        scheduleRefresh();
    });
}

document.addEventListener('visibilitychange', handleVisibilityChange);
getMonitorData();

onBeforeUnmount(() => {
    clearTimeout(timeoutId.value);
    clearTimeout(procTimeoutId.value);
    document.removeEventListener('visibilitychange', handleVisibilityChange);
});
</script>

<style scoped>
.refresh { margin-left: 10px; cursor: pointer; color: #666; }
.refresh:hover { color: #409eff; }
.title { font-size: 14px; line-height: 40px; font-weight: bold; }
.row { margin-bottom: 20px; }
.threshold-hint { margin-left: 10px; font-size: 12px; color: #909399; }
</style>
