<template>
    <el-select v-model="current" placeholder="请选择管理员" clearable :size="size" :style="'width:' + width + ';'">
        <el-option v-for="item in options" :key="item.id" :label="item.name" :value="item.id" />
    </el-select>
</template>

<script setup>
import { ref,defineEmits,defineProps,computed } from 'vue';
import api from '@/utils/api.js';

const options = ref([]);
const emit = defineEmits(['update:modelValue']);
const props = defineProps({
    modelValue: {
        type: [String,Number],
        default: ''
    },
    width: {
        type: String,
        default: '300px'
    },
    size: {
        type: String,
        default: 'default'
    }
});

const current = computed({
    get() {
        return props.modelValue == 0 ? '' : props.modelValue;
    },
    set(value) {
        emit('update:modelValue', value);
    }
});

const getList = () => {
    api.get('/api/user/list',{
        limit: 100
    }).then(res => {
        options.value = res.list;
    })
}

getList();
</script>