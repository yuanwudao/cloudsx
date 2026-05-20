<template>
    <el-date-picker
        v-model="selectValue"
        type="datetimerange"
        range-separator="至"
        start-placeholder="开始时间"
        end-placeholder="结束时间"
        value-format="YYYY-MM-DD HH:mm:ss"
        size="small"
        :shortcuts="shortcuts"
        :disabled-date="disabledDate"
        @change="selectDate"
    />
</template>

<script setup>
import { ref,watch } from 'vue';
import util from '@/utils/utils.js';

const props = defineProps({
    start: {
        type: String,
        default: ''
    },
    end: {
        type: String,
        default: ''
    }
});

const emit = defineEmits(['change']);
const getSelectValue = () => {
    const startDate = props.start == '' ? '' : props.start;
    const endDate = props.end == '' ? '' : props.end;

    return [startDate, endDate];
};


const selectValue = ref(getSelectValue());
const shortcuts = [
    {
        text: '1分钟',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 1 * 60 * 1000);
            return [start, end]
        }
    },
    {
        text: '5分钟',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 5 * 60 * 1000);
            return [start, end]
        }
    },
    {
        text: '30分钟',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 30 * 60 * 1000);
            return [start, end]
        }
    },
    {
        text: '1小时',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 3600 * 1000);
            return [start, end]
        }
    },
    {
        text: '3小时',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 3 * 3600 * 1000);
            return [start, end]
        }
    },
    {
        text: '6小时',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 6 * 3600 * 1000);
            return [start, end]
        }
    },
    {
        text: '12小时',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 12 * 3600 * 1000);
            return [start, end]
        }
    },
    {
        text: '24小时',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 86400 * 1000);
            return [start, end]
        }
    },
    {
        text: '3天',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 3 * 86400 * 1000);
            return [start, end]
        }
    },
    {
        text: '7天',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 7 * 86400 * 1000);
            return [start, end]
        }
    },
    {
        text: '15天',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 15 * 86400 * 1000);
            return [start, end]
        }
    },
    {
        text: '30天',
        value: () => {
            const end = new Date();
            const start = new Date();
            start.setTime(end.getTime() - 30 * 86400 * 1000);
            return [start, end]
        }
    }
];

const disabledDate = date => {
    const now = new Date();
    const thirtyDaysAgo = new Date();
    thirtyDaysAgo.setTime(now.getTime() - 30 * 86400 * 1000);
    return date.getTime() < thirtyDaysAgo.getTime() || date.getTime() > now.getTime();
}

const selectDate = value => {
    emit('change',value);
}

watch(() => props.start, value => {
    if(!selectValue.value){
        selectValue.value = ['',''];
    }
    
    selectValue.value[0] = value;
});

watch(() => props.end, value => {
    if(!selectValue.value){
        selectValue.value = ['',''];
    }
    
    selectValue.value[1] = value;
});
</script>