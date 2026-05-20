<template>
    <el-row>
        <el-col :span="6">
            <ECharts v-if="loadOption" :height="200" :option="loadOption" />
        </el-col>
        <el-col :span="6">
            <ECharts v-if="cpuOption" :height="200" :option="cpuOption" />
        </el-col>
        <el-col :span="6">
            <ECharts v-if="memOption" :height="200" :option="memOption" />
        </el-col>
        <el-col :span="6">
            <ECharts v-if="diskOption" :height="200" :option="diskOption" />
        </el-col>
    </el-row>
</template>

<script setup>
import { ref,onBeforeUnmount } from 'vue';
import api from '@/utils/api.js';
import ECharts from '@/components/ECharts.vue';

const loadOption = ref(null);
const cpuOption = ref(null);
const memOption = ref(null);
const diskOption = ref(null);
const timeoutId = ref(null);

const makeOption = (value,title) => {
    let rate = Number(value).toFixed(1);
    let color = rate > 80 ? '#F56C6C' : (rate > 50 ? '#E6A23C' : '#67C23A');
    
    return {
        title: [
            {
                text: '{a|' + rate + '%}\n{b|' + title + '}', // 显示标题
                show: true, // 是否显示
                x: 'center', // x轴位置
                y: 'center', // y轴位置
                textStyle: { // 样式配置
                    rich: {
                    a: {
                        fontSize: 22, // 字体大小
                        color: color, // 字体颜色
                        padding: [0, 0, 15, 0], // 边距
                    },
                    b: {
                        fontSize: 16, // 字体大小
                        color: '#333333', // 字体颜色
                    },
                    },
                },
            },
        ],
        tooltip: {
            show: true,
            formatter: '{c}%' // 提示框浮层内容格式器
        },
        polar: {
            center: ['50%', '50%'],
            radius: ['60%', '75%'],
        },
        angleAxis: {
            max: 100,
            startAngle: 120, // 开始的角度  
            show: false,
        },
        radiusAxis: {
            type: 'category',
            show: true,
            axisLabel: {
                show: false, // 是否显示标签
            },
            axisLine: {
                show: false, // 是否显示轴线
            },
            axisTick: {
                show: false, // 是否显示刻度
            },
        },
        series: [
            {
                name: '',
                type: 'bar',
                roundCap: true,
                showBackground: true,
                backgroundStyle: {
                    color: '#F3F2F7',
                },
                data: [value],
                coordinateSystem: 'polar',
                itemStyle: {
                    normal: {
                        color: color,
                    },
                },
            },
        ],
    }
}

const calculateSystemLoad = metrics => {
    const cpu = 0.4;
    const memory = 0.3;
    const disk = 0.3;
    const { 
        cpu_usage_percent = 0, 
        memory_used_percent = 0, 
        disk_used_percent = 0 
    } = metrics;
    
    const systemLoad = (
        (cpu * cpu_usage_percent) + 
        (memory * memory_used_percent) + 
        (disk * disk_used_percent)
    );
    
    // 确保结果在0-100范围内
    return Math.max(0, Math.min(100, systemLoad));
}

const getMonitor = () => {
    api.get('/api/monitor/current').then(res => {
        loadOption.value = makeOption(calculateSystemLoad(res), '负载');
        cpuOption.value = makeOption(res.cpu_usage_percent, 'CPU');
        memOption.value = makeOption(res.memory_used_percent, '内存');
        diskOption.value = makeOption(res.disk_used_percent, '/');
        timeoutId.value = setTimeout(() => {
            getMonitor();
        }, 5000);
    })
}

getMonitor();
onBeforeUnmount(() => {
    clearTimeout(timeoutId.value);
});
</script>