<template>
    <div ref="chart" class="chart" :style="'height:' + height + 'px;'"></div>
</template>

<script setup>
import * as echarts from 'echarts';
import { onMounted, ref, nextTick, watch } from 'vue';

const chart = ref(null);
const props = defineProps({
    option: {
        type: Object,
        required: true
    },
    title: {
        type: String,
        default: ''
    },
    height: {
        type: Number,
        default: 400
    }
});

const initEcharts = () => {
    let echartsInstance = echarts.init(chart.value);
    
    echartsInstance.setOption(props.option);
}

onMounted(() => {
    nextTick(() => {
        initEcharts();
    });
});

watch(() => props.option,() => {
    initEcharts();
});
</script>

<style scoped>
.chart{
    width: 100%;
}
</style>