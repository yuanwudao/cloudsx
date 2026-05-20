<template>
    <div>DockerRepository</div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';

const tableData = ref([]);
const page = ref(1);
const limit = ref(10);
const total = ref(0);
</script>