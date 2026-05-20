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
                </el-form-item>
            </el-form>
        </template>
        <div class="title">CPU监控</div>
        <el-row class="row">
            <el-col :span="12">
                <ECharts v-if="optionCpuUse" :option="optionCpuUse" />
            </el-col>
            <el-col :span="12"></el-col>
        </el-row>
        <div class="title">内存监控</div>
        <el-row class="row">
            <el-col :span="12">
                <ECharts v-if="optionMemUse" :option="optionMemUse" />
            </el-col>
            <el-col :span="12">
                <ECharts v-if="optionMemSize" :option="optionMemSize" />
            </el-col>
        </el-row>
        <div class="title">磁盘监控</div>
        <el-row class="row">
            <el-col :span="12">
                <ECharts v-if="optionDiskSize" :option="optionDiskSize" />
            </el-col>
            <el-col :span="12">
                <ECharts v-if="optionDiskUse" :option="optionDiskUse" />
            </el-col>
        </el-row>
        <el-row class="row">
            <el-col :span="12">
                <ECharts v-if="optionDiskReadNum" :option="optionDiskReadNum" />
            </el-col>
            <el-col :span="12">
                <ECharts v-if="optionDiskWriteNum" :option="optionDiskWriteNum" />
            </el-col>
        </el-row>
        <el-row class="row">
            <el-col :span="12">
                <ECharts v-if="optionDiskReadSize" :option="optionDiskReadSize" />
            </el-col>
            <el-col :span="12">
                <ECharts v-if="optionDiskWriteSize" :option="optionDiskWriteSize" />
            </el-col>
        </el-row>
        <div class="title">网络监控</div>
        <el-row class="row">
            <el-col :span="12">
                <ECharts v-if="optionNetUp" :option="optionNetUp" />
            </el-col>
            <el-col :span="12">
                <ECharts v-if="optionNetDown" :option="optionNetDown" />
            </el-col>
        </el-row>
    </el-card>
</template>

<script setup>
import { ref,onBeforeUnmount } from 'vue';
import api from '@/utils/api.js';
import utils from '@/utils/utils.js';
import SelectDate from '@/components/select/SelectDate.vue';
import { Refresh } from '@element-plus/icons-vue';
import ECharts from '@/components/ECharts.vue';

const timeoutId = ref(null);
const optionCpuUse = ref(null);
const optionMemUse = ref(null);
const optionMemSize = ref(null);
const optionDiskSize = ref(null);
const optionDiskUse = ref(null);
const optionDiskReadNum = ref(null);
const optionDiskWriteNum = ref(null);
const optionDiskReadSize = ref(null);
const optionDiskWriteSize = ref(null);
const optionNetUp = ref(null);
const optionNetDown = ref(null);
const search = ref({
    start_time: utils.date('Y-m-d H:i:s',Math.floor(Date.now() / 1000) - 300),
    end_time: utils.date('Y-m-d H:i:s',Math.floor(Date.now() / 1000))
});
const autoRefresh = ref(true);

const chooseDate = value => {
    search.start_time = value ? value[0] : '';
    search.end_time = value ? value[1] : '';
    autoRefresh.value = !value;
}

const doSearch = () => {
    clearTimeout(timeoutId.value);
    autoRefresh.value = true;
    getMonitorData();
}

const makeOption = (title,unit,data) => {
    return {
        title: {
            text: title + (unit ? '(' + unit + ')' : ''),
            textStyle: {
                color: "#808080",
                fontSize: 12
            },
            left: "0",
            top: "10"
        },
        tooltip: {
            trigger: 'axis',
            formatter: function(params) {
                const x = params[0].name;
                const y = params[0].value;

                return `${x}：${y}${unit}`;
            }
        },
        xAxis: {
            type: 'category',
            data: data.map(item => item.time),
            axisLabel: {
                color: "#808080",
                fontSize: 12
            },
            axisLine: {
                show: false,
            },
            axisTick: {
                show: false
            },
            splitLine: {
                show: false
            },
        },
        yAxis: {
            min: 0,
            nameTextStyle: {
                color: '#808080',
                fontSize: 12,
            },
            axisLabel: {
                color: "#808080",
                fontSize: 12
            },
            axisLine: {
                show: false
            },
            axisTick: {
                show: false
            },
            splitLine: {
                show: true,
                lineStyle: {
                    color: 'rgba(0,0,0,0.15)',
                }
            }
        },
        series: [
            {
                type: 'line',
                z: 1,
                itemStyle: {
                    color: '#409EFF'
                },
                lineStyle: {
                    color: '#409EFF',
                    width: 1,
                },
                data: data.map(item => item.value)
            }
        ]
    }
}

const formatTimestamp = timestamp => {
    const start = Math.floor(new Date(search.value.start_time).getTime() / 1000);
    const end = Math.floor(new Date(search.value.end_time).getTime() / 1000);

    if(end - start < 3600){
        return timestamp.substr(11,8);
    }else if(end - start >= 3600 && end - start < 86400){
        return timestamp.substr(8,8).replace(' ','日');
    }else if(end - start >= 86400 && end - start < 3 * 86400){
        return timestamp.substr(5,11).replace('-','/');
    }else{
        return timestamp.substr(0,16).replace('-','/');
    }
}

const getMonitorData = () => {
    api.get('/api/monitor/list',search.value).then(res => {
        optionCpuUse.value = makeOption('CPU使用率','%',res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: Number(item.cpu_usage_percent).toFixed(0)
            }
        }));

        optionMemUse.value = makeOption('内存使用率','%',res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: Number(item.memory_used_percent).toFixed(0)
            }
        }));

        optionMemSize.value = makeOption('内存使用量','MB',res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: Number(item.memory_used_bytes / (1024 * 1024)).toFixed(2)
            }
        }));

        optionDiskSize.value = makeOption('磁盘使用量','GB',res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: Number(item.disk_used_bytes / (1024 * 1024 * 1024)).toFixed(2)
            }
        }));

        optionDiskUse.value = makeOption('磁盘使用率','%',res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: Number(item.disk_used_percent).toFixed(0)
            }
        }));

        optionNetUp.value = makeOption('网络上行','KB/s',res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: Number(item.net_bytes_sent / 1024).toFixed(2)
            }
        }));

        optionNetDown.value = makeOption('网络下行','KB/s',res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: Number(item.net_bytes_recv / 1024).toFixed(2)
            }
        }));

        optionDiskReadNum.value = makeOption('磁盘读取次数',null,res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: item.io_read_count
            }
        }));

        optionDiskWriteNum.value = makeOption('磁盘写入次数',null,res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: item.io_write_count
            }
        }));

        optionDiskReadSize.value = makeOption('磁盘读取量','KB',res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: Number(item.io_read_bytes / 1024).toFixed(2)
            }
        }));

        optionDiskWriteSize.value = makeOption('磁盘写入量','KB',res.map(item => {
            return {
                time: formatTimestamp(item.timestamp),
                value: Number(item.io_write_bytes / 1024).toFixed(2)
            }
        }));

        timeoutId.value = setTimeout(() => {
            if(autoRefresh.value){
                const now = Math.floor(Date.now() / 1000);
                const range = Math.floor(new Date(search.value.start_time).getTime() / 1000);
                search.value.start_time = utils.date('Y-m-d H:i:s', now - (Math.floor(new Date(search.value.end_time).getTime() / 1000) - range));
                search.value.end_time = utils.date('Y-m-d H:i:s', now);
            }
            getMonitorData();
        }, 5000);
    });
}

getMonitorData();
onBeforeUnmount(() => {
    clearTimeout(timeoutId.value);
});
</script>

<style scoped>
.refresh{
    margin-left: 10px;
    cursor: pointer;
    color: #666;
}
.refresh:hover{
    color: #409eff;
}
.title{
    font-size: 14px;
    line-height: 40px;
    font-weight: bold;
}
.row{
    margin-bottom: 20px;
}
</style>