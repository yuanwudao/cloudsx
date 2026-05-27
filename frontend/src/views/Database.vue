<template>
    <el-card v-loading="loading">
        <div class="filter-bar">
            <el-input v-model="nameFilter" placeholder="搜索名称" clearable @clear="onFilterChange" @keyup.enter="onFilterChange" style="width: 220px; margin-right: 10px;" />
            <el-select v-model="typeFilter" placeholder="筛选类型" clearable @change="onFilterChange" style="width: 150px;">
                <el-option label="MySQL" value="mysql" />
                <el-option label="PostgreSQL" value="postgres" />
                <el-option label="SQLite" value="sqlite3" />
                <el-option label="SQL Server" value="sqlserver" />
                <el-option label="ClickHouse" value="clickhouse" />
                <el-option label="Oracle" value="oracle" />
                <el-option label="Redis" value="redis" />
            </el-select>
        </div>
        <el-table :data="tableData" @selection-change="onSelectionChange" ref="tableRef">
            <el-table-column type="selection" width="40" />
            <el-table-column label="名称" prop="name" width="180" />
            <el-table-column label="类型" prop="type" />
            <el-table-column label="地址" prop="config.host" />
            <el-table-column label="端口" prop="config.port" />
            <el-table-column label="用户名" prop="config.username" />
            <el-table-column label="密码" width="100">
                <template #default="scope">
                    {{ scope.row.config?.password ? '***' : '-' }}
                </template>
            </el-table-column>
            <el-table-column label="数据库名" prop="config.dbname" />
            <el-table-column label="备注" width="160">
                <template #default="scope">
                    <el-tooltip v-if="scope.row.remark" :content="scope.row.remark" placement="top">
                        <span>{{ scope.row.remark.length > 20 ? scope.row.remark.substring(0, 20) + '...' : scope.row.remark }}</span>
                    </el-tooltip>
                    <span v-else class="text-muted">-</span>
                </template>
            </el-table-column>
            <el-table-column label="状态" width="140">
                <template #default="scope">
                    <span v-if="scope.row.last_test_status === 'success'" style="color: #67c23a;">● 已连接</span>
                    <span v-else-if="scope.row.last_test_status === 'failed'" style="color: #f56c6c;">● 连接失败</span>
                    <span v-else class="text-muted">未测试</span>
                    <div v-if="scope.row.last_test_at" style="font-size:12px;color:#999;">{{ scope.row.last_test_at }}</div>
                </template>
            </el-table-column>
            <el-table-column label="创建时间" prop="created_at" width="180" />
            <el-table-column label="操作" width="320">
                <template #header>
                    <el-button size="small" type="success" @click="add">新增</el-button>
                    <el-button v-if="selection.length > 0" size="small" type="danger" :loading="batchDeleteLoading" @click="batchDelete">
                        批量删除 ({{ selection.length }})
                    </el-button>
                </template>
                <template #default="scope">
                    <el-button :loading="testRowLoading[scope.row.id]" size="small" @click="test(scope.row)">测试连接</el-button>
                    <el-button size="small" type="warning" :loading="backupLoading[scope.row.id]" @click="backup(scope.row)">备份</el-button>
                    <el-button size="small" type="primary" @click="edit(scope.row)">编辑</el-button>
                    <el-button size="small" type="danger" :loading="deleteLoading[scope.row.id]" @click="del(scope.row)">删除</el-button>
                </template>
            </el-table-column>
        </el-table>
        <div class="pagination">
            <el-pagination
                background
                layout="prev, pager, next"
                :total="total"
                :page-size="limit"
                :current-page="page"
                :hide-on-single-page="true"
                @current-change="handleCurrentChange"
            />
        </div>
        <el-dialog v-model="dialogVisible" :title="(form.id === 0 ? '新增' : '编辑') + '数据库'" width="500">
            <el-form :model="form" label-width="auto">
                <el-form-item label="名称">
                    <el-input v-model="form.name" placeholder="请输入名称" />
                </el-form-item>
                <el-form-item label="请选择类型">
                    <el-select v-model="form.type" placeholder="请选择数据库类型" @change="handleTypeChange">
                        <el-option label="MySQL" value="mysql" />
                        <el-option label="PostgreSQL" value="postgres" />
                        <el-option label="Sqlite3" value="sqlite3" />
                        <el-option label="SQL Server" value="sqlserver" />
                        <el-option label="ClickHouse" value="clickhouse" />
                        <el-option label="Oracle" value="oracle" />
                        <el-option label="Redis" value="redis" />
                    </el-select>
                </el-form-item>
                <template v-if="form.type !== 'sqlite3'">
                    <el-form-item label="数据库地址">
                        <el-input v-model="form.host" placeholder="请输入数据库地址" />
                    </el-form-item>
                    <el-form-item label="数据库端口">
                        <el-input-number v-model="form.port" :min="0" :max="65535" />
                    </el-form-item>
                    <el-form-item label="用户名" v-if="form.type !== 'redis'">
                        <el-input v-model="form.username" placeholder="请输入数据库用户名" />
                    </el-form-item>
                </template>
                <el-form-item label="连接密码">
                    <el-input v-model="form.password" :placeholder="form.id ? '留空则不修改密码' : '请输入连接密码'" />
                </el-form-item>
                <el-form-item :label="form.type === 'sqlite3' ? '数据库文件路径' : form.type === 'redis' ? '数据库编号' : '数据库名称'">
                    <el-input v-model="form.dbname" :placeholder="form.type === 'sqlite3' ? '请输入SQLite数据库文件路径' : form.type === 'redis' ? 'Redis数据库编号（0-15，默认0）' : '请输入连接数据库名称'" />
                </el-form-item>
                <el-form-item label="SSL模式" v-if="form.type === 'postgres'">
                    <el-input v-model="form.sslmode" placeholder="PostgreSQL需要填写此项" />
                </el-form-item>
                <el-form-item label="数据库编码" v-if="form.type === 'mysql'">
                    <el-input v-model="form.charset" placeholder="MySQL需要填写此项" />
                </el-form-item>
                <el-form-item label="备注">
                    <el-input v-model="form.remark" type="textarea" :rows="2" placeholder="请输入备注信息（选填）" maxlength="500" show-word-limit />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="dialogVisible = false">取消</el-button>
                <el-button :loading="testLoading" @click="testInDialog">测试连接</el-button>
                <el-button type="primary" :loading="submitLoading" @click="handleSubmit">提交</el-button>
            </template>
        </el-dialog>
    </el-card>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import api from '@/utils/api.js';
import { ElMessage, ElMessageBox } from 'element-plus';

const loading = ref(false);
const batchDeleteLoading = ref(false);
const page = ref(1);
const limit = ref(15);
const total = ref(0);
const nameFilter = ref('');
const typeFilter = ref('');
const tableData = ref([]);
const dialogVisible = ref(false);
const testLoading = ref(false);
const selection = ref([]);
const tableRef = ref(null);
const form = ref(getDefaultForm());

function getDefaultForm() {
    return {
        id: 0,
        name: '',
        type: '',
        host: '',
        port: 0,
        username: '',
        password: '',
        dbname: '',
        sslmode: '',
        charset: 'utf8mb4',
        remark: ''
    };
}

const defaultPortMap = {
    mysql: 3306,
    postgres: 5432,
    sqlite3: 0,
    sqlserver: 1433,
    clickhouse: 8123,
    oracle: 1521,
    redis: 6379
};

const handleTypeChange = (type) => {
    form.value.port = defaultPortMap[type] || 0;
    if (type === 'sqlite3') {
        form.value.host = '';
        form.value.username = '';
    }
    if (type === 'redis') {
        form.value.username = '';
    }
    if (type !== 'postgres') {
        form.value.sslmode = '';
    }
    if (type !== 'mysql') {
        form.value.charset = 'utf8mb4';
    }
};

const onSelectionChange = val => {
    selection.value = val;
};

const batchDelete = () => {
    if (selection.value.length === 0) {
        ElMessage.warning('请先选择要删除的凭证');
        return;
    }
    ElMessageBox.confirm(
        `确定删除选中的 ${selection.value.length} 个数据库凭证？`,
        '系统提示',
        { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    ).then(() => {
        batchDeleteLoading.value = true;
        const ids = selection.value.map(s => s.id);
        api.post('/api/db/batch', { action: 'delete', ids }).then(() => {
            ElMessage.success('删除成功');
            adjustPageAfterDeletion(ids.length);
            getList().finally(() => { tableRef.value?.clearSelection(); });
        }).catch(err => ElMessage.error(err?.response?.data?.error || '批量删除失败')).finally(() => {
            batchDeleteLoading.value = false;
        });
    });
};

const test = row => {
    testRowLoading.value[row.id] = true;
    api.post('/api/db/test/' + row.id).then(() => {
        ElMessage.success('此数据库可以正常连接');
        getList();
    }).catch(err => ElMessage.error(err?.response?.data?.error || '连接测试失败')).finally(() => {
        testRowLoading.value[row.id] = false;
    });
};

const testInDialog = () => {
    if (!form.value.type) {
        ElMessage.warning('请选择数据库类型');
        return;
    }
    if (form.value.type !== 'sqlite3' && !form.value.host.trim()) {
        ElMessage.warning('请输入数据库地址');
        return;
    }
    if (form.value.type !== 'redis' && form.value.type !== 'sqlite3' && !form.value.dbname.trim()) {
        ElMessage.warning('请输入数据库名称');
        return;
    }

    if (form.value.port !== undefined && form.value.port !== null) {
        if (form.value.port < 0 || form.value.port > 65535) {
            ElMessage.warning('端口号必须在 0-65535 之间');
            return;
        }
    }

    testLoading.value = true;
    api.post('/api/db/test', {
        type: form.value.type,
        host: form.value.host,
        port: form.value.port,
        username: form.value.username,
        password: form.value.password,
        dbname: form.value.dbname,
        sslmode: form.value.sslmode,
        charset: form.value.charset
    }).then(() => {
        ElMessage.success('连接成功');
    }).catch(err => ElMessage.error(err?.response?.data?.error || '连接失败')).finally(() => {
        testLoading.value = false;
    });
};

const handleSubmit = () => {
    if (!form.value.name.trim()) {
        ElMessage.warning('请输入名称');
        return;
    }
    if (!form.value.type) {
        ElMessage.warning('请选择数据库类型');
        return;
    }
    if (form.value.id === 0 && !form.value.password) {
        ElMessage.warning('请输入连接密码');
        return;
    }
    if (form.value.type !== 'sqlite3' && !form.value.host.trim()) {
        ElMessage.warning('请输入数据库地址');
        return;
    }
    if (form.value.type !== 'redis' && form.value.type !== 'sqlite3' && !form.value.dbname.trim()) {
        ElMessage.warning('请输入数据库名称');
        return;
    }
    if (form.value.port !== undefined && form.value.port !== null) {
        if (form.value.port < 0 || form.value.port > 65535) {
            ElMessage.warning('端口号必须在 0-65535 之间');
            return;
        }
    }

    const data = { ...form.value };
    if (data.id && !data.password) {
        delete data.password;
    }
    submitLoading.value = true;
    if (form.value.id === 0) {
        api.post('/api/db', data).then(() => {
            ElMessage.success('添加成功');
            dialogVisible.value = false;
            getList();
        }).catch(err => ElMessage.error(err?.response?.data?.error || '添加失败')).finally(() => {
            submitLoading.value = false;
        });
    } else {
        api.put('/api/db/' + data.id, data).then(() => {
            ElMessage.success('修改成功');
            dialogVisible.value = false;
            getList();
        }).catch(err => ElMessage.error(err?.response?.data?.error || '修改失败')).finally(() => {
            submitLoading.value = false;
        });
    }
};

const submitLoading = ref(false);
const deleteLoading = ref({});
const testRowLoading = ref({});
const backupLoading = ref({});
const backup = row => {
    backupLoading.value[row.id] = true;
    api.download('/api/db/backup/' + row.id).then(res => {
        const disposition = res.headers['content-disposition'];
        let filename = row.name + (row.type === 'redis' ? '_backup.rdb' : '_backup.sql');
        if (disposition) {
            const utf8Match = disposition.match(/filename\*=UTF-8''(.+?)(?:;|$)/i);
            const asciiMatch = disposition.match(/filename="?([^";\n]+)"?/i);
            if (utf8Match) {
                filename = decodeURIComponent(utf8Match[1]);
            } else if (asciiMatch) {
                filename = asciiMatch[1];
            }
        }
        const blob = res.data;
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = filename;
        a.click();
        setTimeout(() => URL.revokeObjectURL(url), 500);
        ElMessage.success('备份成功');
    }).catch(err => {
        if (err.response && err.response.data instanceof Blob) {
            err.response.data.text().then(text => {
                try {
                    const data = JSON.parse(text);
                    ElMessage.error(data.error || '备份失败');
                } catch {
                    ElMessage.error('备份失败');
                }
            });
        } else {
            ElMessage.error('备份失败');
        }
    }).finally(() => {
        backupLoading.value[row.id] = false;
    });
};

const del = row => {
    ElMessageBox.confirm('确定删除此数据库？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        deleteLoading.value[row.id] = true;
        api.delete('/api/db/' + row.id).then(() => {
            ElMessage.success('删除成功');
            adjustPageAfterDeletion(1);
            getList();
        }).catch(err => ElMessage.error(err?.response?.data?.error || '删除失败')).finally(() => {
            deleteLoading.value[row.id] = false;
        });
    });
};

const edit = row => {
    form.value = {
        id: row.id,
        name: row.name,
        type: row.type,
        host: row.config?.host || '',
        port: row.config?.port || 0,
        username: row.config?.username || '',
        password: '',
        dbname: row.config?.dbname || '',
        sslmode: row.config?.sslmode || '',
        charset: row.config?.charset || '',
        remark: row.remark || ''
    };
    dialogVisible.value = true;
};

const add = () => {
    form.value = getDefaultForm();
    dialogVisible.value = true;
};

const handleCurrentChange = value => {
    page.value = value;
    getList();
};

const onFilterChange = () => {
    page.value = 1;
    getList();
};

const adjustPageAfterDeletion = (deletedCount) => {
    const maxPage = Math.max(1, Math.ceil((total.value - deletedCount) / limit.value));
    if (page.value > maxPage) {
        page.value = maxPage;
    }
};

const getList = () => {
    loading.value = true;
    const params = {
        offset: (page.value - 1) * limit.value,
        limit: limit.value
    };
    if (nameFilter.value) params.name = nameFilter.value;
    if (typeFilter.value) params.type = typeFilter.value;
    return api.get('/api/db', params).then(res => {
        total.value = res.total;
        tableData.value = res.list;
        if (tableData.value.length === 0 && page.value > 1) {
            page.value--;
            return getList();
        }
    }).catch(err => ElMessage.error(err?.response?.data?.error || '获取列表失败')).finally(() => {
        loading.value = false;
    });
};

onMounted(getList);
</script>

<style scoped>
.filter-bar {
    display: flex;
    align-items: center;
    margin-bottom: 16px;
}
.pagination {
    display: flex;
    justify-content: center;
    margin: 30px 0;
}
.text-muted {
    color: #bbb;
}
</style>
