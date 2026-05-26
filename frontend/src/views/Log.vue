<template>
    <el-card v-loading="loading">
        <el-tabs v-model="tab" type="card" @tab-change="doSearch">
            <el-tab-pane label="管理员操作日志" name="admin"></el-tab-pane>
            <el-tab-pane label="系统日志" name="system"></el-tab-pane>
        </el-tabs>

        <!-- 筛选栏 -->
        <div class="filter-bar">
            <el-date-picker v-model="dateRange" type="daterange" range-separator="至"
                start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD"
                size="small" style="margin-right: 10px;" />
            <el-select v-if="tab == 'admin'" v-model="search.action_type" placeholder="操作类型" clearable size="small" style="width: 130px; margin-right: 10px;">
                <el-option v-for="(label, key) in actionTypeLabels" :key="key" :label="label" :value="key" />
            </el-select>
            <SelectAdmin v-if="tab == 'admin'" width="150px" size="small" v-model="search.uid" style="margin-right: 10px;" />
            <el-select v-if="tab == 'system'" v-model="filename" placeholder="请选择日志文件" clearable size="small" style="width: 180px; margin-right: 10px;">
                <el-option v-for="(item,index) in fileList" :key="'file' + index" :label="item.name" :value="item.name" />
            </el-select>
            <el-input v-model="search.content" size="small" @keyup.enter="doSearch" placeholder="搜索日志内容" style="width: 200px; margin-right: 10px;" />
            <el-button size="small" type="success" @click="doSearch">搜索</el-button>
            <el-button v-if="tab == 'admin'" size="small" type="primary" @click="exportCSV">导出CSV</el-button>
        </div>

        <!-- 统计卡片（仅管理员日志） -->
        <div v-if="tab == 'admin' && stats" class="stats-row">
            <el-tag size="large" type="primary">总计 {{ stats.total }} 条</el-tag>
            <el-tag v-for="item in stats.by_type.slice(0, 6)" :key="item.key" size="large">
                {{ item.key }}: {{ item.count }}
            </el-tag>
        </div>

        <el-table :data="tableData">
            <el-table-column v-if="tab == 'admin'" label="用户名" prop="username" width="120" />
            <el-table-column v-if="tab == 'admin'" label="IP" prop="ip" width="140" />
            <el-table-column v-if="tab == 'admin'" label="操作类型" prop="action_type" width="100">
                <template #default="{ row }">{{ actionTypeLabels[row.action_type] || row.action_type }}</template>
            </el-table-column>
            <el-table-column label="记录时间" width="220">
                <template #default="{ row }">{{ row.created_at || row.timestamp }}</template>
            </el-table-column>
            <el-table-column label="操作内容" prop="content" />
        </el-table>
        <div class="pagination">
            <el-pagination
                background
                layout="prev, pager, next"
                :total="total"
                :page-size="limit"
                :current-page="page"
                @current-change="handleCurrentChange"
            />
        </div>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import SelectAdmin from '@/components/select/SelectAdmin.vue';

// 操作类型标签，必须与 models/log_admin.go 的 ActionTypeLabel 保持同步
const actionTypeLabels = {
    container: '容器', image: '镜像', network: '网络',
    volume: '卷', file: '文件', user: '用户',
    config: '配置', database: '数据库', ftp: 'FTP',
    crontab: '定时任务', web: '网站', security: '安全',
    terminal: '终端', login: '登录', other: '其他'
};

const tab = ref('admin');
const loading = ref(false);
const page = ref(1);
const limit = ref(15);
const total = ref(0);
const tableData = ref([]);
const fileList = ref([]);
const filename = ref('');
const dateRange = ref(null);
const stats = ref(null);
const hasMore = ref(false);
const search = ref({
    uid: 0,
    content: '',
    action_type: ''
});

const handleCurrentChange = value => {
    page.value = value;
    getList();
}

const doSearch = () => {
    page.value = 1;
    hasMore.value = false;
    tableData.value = [];
    total.value = 0;
    getList();
    if (tab.value == 'admin') {
        getStats();
    }
}

const getAdminLogs = () => {
    loading.value = true;
    const params = {
        offset: (page.value - 1) * limit.value,
        limit: limit.value,
        ...search.value
    };
    if (dateRange.value && dateRange.value.length === 2) {
        params.start_time = dateRange.value[0];
        params.end_time = dateRange.value[1];
    }
    api.get('/api/log/admin', params).then(result => {
        tableData.value = result.list;
        total.value = result.total;
    }).finally(() => {
        loading.value = false;
    });
}

const getStats = () => {
    const params = {};
    if (dateRange.value && dateRange.value.length === 2) {
        params.start_time = dateRange.value[0];
        params.end_time = dateRange.value[1];
    }
    api.get('/api/log/admin/stats', params).then(result => {
        stats.value = result;
    });
}

const getSystemLogs = () => {
    loading.value = true;
    const params = {
        page: page.value,
        size: limit.value,
        content: search.value.content,
        filename: filename.value
    };
    if (dateRange.value && dateRange.value.length === 2) {
        params.start_time = dateRange.value[0];
        params.end_time = dateRange.value[1];
    }

    if (fileList.value.length == 0) {
        api.get('/api/log/files').then(res => {
            fileList.value = res.filter(item => !item.isDir);
            if (fileList.value.length > 0) {
                filename.value = fileList.value[0].name;
            }
            if (!filename.value) {
                loading.value = false;
                tableData.value = [];
                total.value = 0;
                return;
            }
            params.filename = filename.value;
            api.get('/api/log/system', params).then(result => {
                tableData.value = result.list;
                total.value = result.total;
                hasMore.value = result.has_more || false;
            }).finally(() => {
                loading.value = false;
            });
        });
    } else {
        api.get('/api/log/system', params).then(result => {
            tableData.value = result.list;
            total.value = result.total;
        }).finally(() => {
            loading.value = false;
        });
    }
}

const getList = () => {
    if (tab.value == 'admin') {
        getAdminLogs();
    } else {
        getSystemLogs();
    }
}

const exportCSV = async () => {
    const params = {};
    if (search.value.uid) params.uid = search.value.uid;
    if (search.value.content) params.content = search.value.content;
    if (search.value.action_type) params.action_type = search.value.action_type;
    if (dateRange.value && dateRange.value.length === 2) {
        params.start_time = dateRange.value[0];
        params.end_time = dateRange.value[1];
    }
    try {
        const resp = await fetch('/api/log/admin/export?' + new URLSearchParams(params).toString(), {
            headers: { 'Authorization': 'Bearer ' + (localStorage.getItem('token') || '') }
        });
        if (!resp.ok) throw new Error('导出失败');
        const blob = await resp.blob();
        if (resp.headers.get("X-Truncated") === "true") {
            alert("导出数据超过50000条，已截断。请缩小筛选范围后重新导出");
        }
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url; a.download = 'audit_logs.csv';
        document.body.appendChild(a); a.click();
        document.body.removeChild(a); URL.revokeObjectURL(url);
    } catch (e) {
        alert('导出失败: ' + e.message);
    }
}

getList();
getStats();
</script>

<style lang="less" scoped>
.filter-bar {
    display: flex;
    align-items: center;
    margin-bottom: 15px;
    flex-wrap: wrap;
    gap: 0;
}
.stats-row {
    display: flex;
    gap: 8px;
    margin-bottom: 15px;
    flex-wrap: wrap;
}
.pagination {
    display: flex;
    justify-content: center;
    margin: 30px 0;
}
</style>
