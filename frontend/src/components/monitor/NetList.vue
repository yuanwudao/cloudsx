<template>
    <el-card>
        <template #header>
            <el-row>
                <el-col :span="12" class="left">监控</el-col>
                <el-col :span="12" class="right">
                    <el-radio-group v-model="type" @change="changeOption">
                        <el-radio-button label="流量" value="net" />
                        <el-radio-button label="IO" value="io" />
                    </el-radio-group>
                </el-col>
            </el-row>
        </template>
        <ECharts v-if="option" :option="option" />
    </el-card>
</template>

<script setup>
import { ref,onBeforeUnmount } from 'vue';
import api from '@/utils/api.js';
import utils from '@/utils/utils.js';
import ECharts from '@/components/ECharts.vue';

const option = ref(null);
const type = ref('net');
const timeoutId = ref(null);

const changeOption = () => {
    clearTimeout(timeoutId);
    getMonitorData();
}

const makeOption = data => {
    let date = [];
    let data1 = [];
    let data2 = [];
    
    for (let i = 0; i < data.length; i++) {
        date.push(data[i].timestamp.substring(11, 19));

        if(type.value == 'net'){
            data1.push(Math.ceil(data[i].net_bytes_sent / 1024));
            data2.push(Math.ceil(data[i].net_bytes_recv / 1024));
        }else{
            data1.push(Math.ceil(data[i].io_write_bytes / (1024 * 1024)));
            data2.push(Math.ceil(data[i].io_read_bytes / (1024 * 1024)));
        }
    }
    
    return {
        title: {
            show: false
        },
        legend: {
            data: type.value == 'net' ? ['上行','下行'] : ['写入','读取']
        },
        toolbox: {
            feature: {
                saveAsImage: {}
            }
        },
        yAxis: [
            {
                type: 'value'
            }
        ],
        grid: {
            left: '3%',
            right: '4%',
            bottom: '3%',
            containLabel: true
        },
        tooltip: {
            trigger: 'axis',
            formatter: '{c} ' + (type.value == 'net' ? 'KB/s' : 'MB'),
            axisPointer: {
                type: 'cross',
                label: {
                    backgroundColor: '#6a7985'
                }
            }
        },
        xAxis: [
            {
                type: 'category',
                boundaryGap: false,
                data: date
            }
        ],
        series: [
            {
                name: type.value == 'net' ? '上行' : '写入',
                type: 'line',
                smooth: true,
                lineStyle: {
                    color: '#54A5FF'
                },
                areaStyle: {
                    opacity: 0.15
                },
                emphasis: {
                    focus: 'series'
                },
                data: data1
            },
            {
                name: type.value == 'net' ? '下行' : '读取',
                type: 'line',
                smooth: true,
                lineStyle: {
                    color: '#40D6A1'
                },
                areaStyle: {
                    opacity: 0.15
                },
                emphasis: {
                    focus: 'series'
                },
                data: data2
            }
        ]
    }
}

const getMonitorData = () => {
    api.get('/api/monitor/list',{
        start_time: utils.date('Y-m-d H:i:s',Math.floor(Date.now() / 1000) - 300),
        end_time: utils.date('Y-m-d H:i:s',Math.floor(Date.now() / 1000))
    }).then(res => {
        option.value = makeOption(res);
        timeoutId.value = setTimeout(() => {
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
.left{
    line-height: 30px;
}
.right{
    text-align: right;
}
</style>