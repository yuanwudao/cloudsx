<template>
    <el-card v-loading="loading">
        <div class="filter-bar">
            <el-input v-model="searchText" placeholder="搜索软件名称" clearable style="width: 280px; margin-right: 10px;" />
            <el-button type="primary" @click="fetchList" :loading="loading">刷新</el-button>
            <el-tag style="margin-left: 10px;">{{ tableData.length }} 个软件</el-tag>
        </div>
        <el-table :data="filteredData" stripe>
            <el-table-column label="名称" prop="name" width="280" />
            <el-table-column label="版本" prop="version" min-width="300" />
            <el-table-column label="来源" prop="source" width="120">
                <template #default="scope">
                    <el-tag size="small" :type="sourceTagType(scope.row.source)">{{ scope.row.source }}</el-tag>
                </template>
            </el-table-column>
            <el-table-column label="路径" prop="source" width="240" v-if="showPath">
                <template #default="scope">
                    <span v-if="scope.row.source.includes('/')" style="font-size:12px;color:#999;">{{ scope.row.source }}</span>
                    <span v-else class="text-muted">-</span>
                </template>
            </el-table-column>
        </el-table>
        <div class="info-bar" v-if="osInfo">
            系统: {{ osInfo.os }} / {{ osInfo.arch }}
        </div>
    </el-card>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue';
import api from '@/utils/api.js';
import { ElMessage } from 'element-plus';

const loading = ref(false);
const tableData = ref([]);
const searchText = ref('');
const osInfo = ref(null);

const showPath = ref(false);

const filteredData = computed(() => {
    if (!searchText.value) return tableData.value;
    const kw = searchText.value.toLowerCase();
    return tableData.value.filter(item => item.name.toLowerCase().includes(kw));
});

const sourceTagType = (source) => {
    switch (source) {
        case 'dpkg': case 'rpm': case 'pacman': return 'success';
        default: return '';
    }
};

const fetchList = () => {
    loading.value = true;
    api.get('/api/software/list').then(res => {
        tableData.value = res.list || [];
        osInfo.value = { os: res.os, arch: res.arch };
    }).catch(err => ElMessage.error(err?.response?.data?.error || '获取软件列表失败')).finally(() => {
        loading.value = false;
    });
};

onMounted(fetchList);
</script>

<style scoped>
.filter-bar {
    display: flex;
    align-items: center;
    margin-bottom: 16px;
}
.info-bar {
    margin-top: 12px;
    color: #999;
    font-size: 13px;
    text-align: right;
}
.text-muted { color: #bbb; }
</style>
