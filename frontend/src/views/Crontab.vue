<template>
    <el-card v-loading="loading">
        <div class="toolbar">
            <el-input v-model="searchText" size="small" placeholder="搜索任务名称/描述/命令" class="search-input" clearable @clear="doSearch" @keyup.enter="doSearch" />
            <el-button size="small" type="success" @click="doSearch">搜索</el-button>
            <el-button size="small" type="primary" @click="addTask">新增</el-button>
        </div>
        <el-table :data="tableData">
            <el-table-column prop="Name" label="任务名称" width="140" />
            <el-table-column prop="Description" label="任务描述" min-width="140" show-overflow-tooltip />
            <el-table-column prop="Command" label="执行命令" min-width="160" show-overflow-tooltip />
            <el-table-column prop="Schedule" label="执行计划" width="120" />
            <el-table-column label="状态" width="70">
                <template #default="scope">
                    <el-tag v-if="scope.row.Disabled" type="info" size="small">已禁用</el-tag>
                    <el-tag v-else type="success" size="small">启用</el-tag>
                </template>
            </el-table-column>
            <el-table-column label="操作" width="280">
                <template #default="scope">
                    <el-button size="small" @click="runTask(scope.row)">执行</el-button>
                    <el-button size="small" @click="editTask(scope.row)">编辑</el-button>
                    <el-button size="small" :type="scope.row.Disabled ? 'success' : 'warning'" @click="toggleTask(scope.row.Name)">
                        {{ scope.row.Disabled ? '启用' : '禁用' }}
                    </el-button>
                    <el-button size="small" type="danger" @click="delTask(scope.row.Name)">删除</el-button>
                </template>
            </el-table-column>
        </el-table>
        <div class="pagination">
            <el-pagination
                background layout="prev, pager, next"
                :total="total" :page-size="limit" :current-page="page"
                @current-change="handleCurrentChange"
            />
        </div>

        <!-- 新增/编辑对话框 -->
        <el-dialog v-model="dialogVisible" :title="isEditing ? '编辑定时任务' : '新增定时任务'" width="560" @close="resetForm">
            <el-form ref="formRef" :model="form" label-width="auto">
                <el-form-item label="任务名称" required>
                    <el-input v-model="form.name" placeholder="仅支持英文、数字和下划线" :disabled="isEditing" @input="handleInput" />
                </el-form-item>
                <el-form-item label="任务描述" required>
                    <el-input v-model="form.des" />
                </el-form-item>
                <el-form-item label="执行命令" required>
                    <el-input v-model="form.command" />
                </el-form-item>
                <el-form-item label="执行计划" required>
                    <div class="cron-presets">
                        <el-button size="small" @click="form.schedule = '* * * * *'">每分钟</el-button>
                        <el-button size="small" @click="form.schedule = '0 * * * *'">每小时</el-button>
                        <el-button size="small" @click="form.schedule = '0 2 * * *'">每天2点</el-button>
                        <el-button size="small" @click="form.schedule = '0 3 * * 0'">每周日3点</el-button>
                        <el-button size="small" @click="form.schedule = '*/5 * * * *'">每5分钟</el-button>
                    </div>
                    <el-input v-model="form.schedule" placeholder="如 * * * * *" style="margin-top:6px" />
                </el-form-item>
                <el-form-item label="超时(秒)">
                    <el-input-number v-model="form.timeout" :min="0" placeholder="0表示不限制" style="width:180px" />
                </el-form-item>
                <el-form-item label="环境变量">
                    <el-input v-model="form.env" placeholder="如 KEY1=val1 KEY2=val2" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="dialogVisible = false">取消</el-button>
                <el-button type="primary" @click="onSubmit">提交</el-button>
            </template>
        </el-dialog>

        <!-- 执行结果对话框 -->
        <el-dialog v-model="runVisible" title="任务执行结果" width="640">
            <div v-if="runResult">
                <el-tag v-if="runResult.error" type="danger" size="small" style="margin-bottom:8px">{{ runResult.error }}</el-tag>
                <el-tag v-else type="success" size="small" style="margin-bottom:8px">退出码: {{ runResult.exit_code }}</el-tag>
                <pre class="run-output">{{ runResult.output || '(无输出)' }}</pre>
            </div>
            <template #footer>
                <el-button @click="runVisible = false">关闭</el-button>
            </template>
        </el-dialog>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage, ElMessageBox } from 'element-plus';

const tableData = ref([]);
const total = ref(0);
const limit = ref(10);
const loading = ref(false);
const page = ref(1);
const dialogVisible = ref(false);
const formRef = ref(null);
const isEditing = ref(false);
const editingName = ref('');
const searchText = ref('');
const runVisible = ref(false);
const runResult = ref(null);

let editingDisabled = false;
const form = ref({
    name: '', des: '', command: '', schedule: '', timeout: 0, env: ''
});

const resetForm = () => {
    form.value = { name: '', des: '', command: '', schedule: '', timeout: 0, env: '' };
    isEditing.value = false;
    editingName.value = '';
    if (formRef.value) formRef.value.resetFields();
}

const delTask = name => {
    ElMessageBox.confirm('确定删除此定时任务？', '系统提示', {
        confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning'
    }).then(() => {
        api.delete('/api/crontab/' + name).then(() => {
            ElMessage.success('删除成功');
            getList();
        }).catch(() => {});
    });
}

const toggleTask = name => {
    api.post('/api/crontab/' + name + '/toggle').then(() => {
        ElMessage.success('操作成功');
        getList();
    }).catch(() => {});
}

const runTask = row => {
    runResult.value = null;
    runVisible.value = true;
    api.post('/api/crontab/' + row.Name + '/run').then(res => {
        runResult.value = res;
    }).catch(() => {});
}

const handleInput = value => {
    form.value.name = value.replace(/[^a-zA-Z0-9_]/g, '');
}

const onSubmit = () => {
    if (!form.value.name || !form.value.des || !form.value.command || !form.value.schedule) {
        ElMessage.warning('请填写完整信息');
        return;
    }
    const body = { ...form.value };
    if (isEditing.value) {
        body.disabled = editingDisabled;
        api.put('/api/crontab/' + editingName.value, body).then(() => {
            ElMessage.success('更新成功');
            dialogVisible.value = false;
            getList();
        }).catch(() => {});
    } else {
        api.post('/api/crontab', body).then(() => {
            ElMessage.success('新增成功');
            dialogVisible.value = false;
            getList();
        }).catch(() => {});
    }
}

const addTask = () => {
    isEditing.value = false;
    editingName.value = '';
    form.value = { name: '', des: '', command: '', schedule: '', timeout: 0, env: '' };
    dialogVisible.value = true;
}

const editTask = row => {
    isEditing.value = true;
    editingName.value = row.Name;
    editingDisabled = !!row.Disabled;
    form.value = {
        name: row.Name,
        des: row.Description,
        command: row.Command,
        schedule: row.Schedule,
        timeout: row.Timeout || 0,
        env: row.Env || ''
    };
    dialogVisible.value = true;
}

const handleCurrentChange = value => {
    page.value = value;
    getList();
}

const doSearch = () => {
    page.value = 1;
    getList();
}

const getList = () => {
    loading.value = true;
    api.get('/api/crontab', {
        page: page.value,
        size: limit.value,
        search: searchText.value
    }).then(res => {
        total.value = res.total;
        tableData.value = res.list;
    }).catch(() => {}).finally(() => {
        loading.value = false;
    });
}

getList();
</script>

<style lang="less" scoped>
.pagination { display: flex; justify-content: center; margin: 30px 0; }
.toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 12px; }
.search-input { width: 240px; }
.cron-presets { display: flex; flex-wrap: wrap; gap: 4px; margin-bottom: 4px; }
.run-output {
    background: #1e1e1e; color: #d4d4d4; padding: 12px;
    border-radius: 4px; max-height: 360px; overflow: auto;
    white-space: pre-wrap; word-break: break-all; font-size: 13px;
    margin: 0;
}
</style>
