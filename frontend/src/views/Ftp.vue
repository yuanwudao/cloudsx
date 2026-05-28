<template>
    <div>
        <el-alert
            v-if="!ftpAvailable && !ftpLoading"
            class="tips"
            title="未检测到 FTP 服务，FTP 管理功能不可用。请先安装 vsftpd、ProFTPD 或 Pure-FTPd。"
            type="warning"
            :closable="false"
            show-icon
        />
        <el-alert
            v-else-if="ftpServer"
            class="tips"
            :title="'已检测到 FTP 服务：' + ftpServer"
            type="success"
            :closable="false"
            show-icon
        />

        <el-tabs v-model="activeTab" type="card" @tab-change="onTabChange">
            <!-- 用户管理 -->
            <el-tab-pane label="用户管理" name="users">
                <el-card v-loading="loading">
                    <template #header>
                        <el-form :inline="true" :model="search">
                            <el-form-item label="用户名">
                                <el-input size="small" v-model="search.name" clearable @clear="doSearch" @keyup.enter="doSearch" />
                            </el-form-item>
                            <el-form-item>
                                <el-button type="primary" size="small" @click="doSearch">查询</el-button>
                                <el-button size="small" @click="resetSearch">重置</el-button>
                                <el-button type="success" size="small" :disabled="!ftpAvailable" @click="add">新增</el-button>
                            </el-form-item>
                        </el-form>
                        <div v-if="selectedRows.length > 0" class="batch-bar">
                            <span>已选 {{ selectedRows.length }} 项</span>
                            <el-button size="small" type="success" @click="batchToggleEnabled(true)">批量启用</el-button>
                            <el-button size="small" type="warning" @click="batchToggleEnabled(false)">批量禁用</el-button>
                            <el-button size="small" type="danger" @click="batchDelete">批量删除</el-button>
                            <el-button size="small" @click="batchPermDialogVisible = true">批量改权限</el-button>
                        </div>
                    </template>
                    <el-empty v-if="!ftpAvailable && !ftpLoading" description="未检测到 FTP 服务" />
                    <template v-else>
                        <el-table :data="tableData" @selection-change="handleSelectionChange">
                            <el-table-column type="selection" width="45" />
                            <el-table-column label="用户名" prop="username" />
                            <el-table-column label="根目录" prop="root_dir" />
                            <el-table-column label="状态" width="80">
                                <template #default="scope">
                                    <el-tag :type="scope.row.enabled ? 'success' : 'danger'" size="small">
                                        {{ scope.row.enabled ? '启用' : '禁用' }}
                                    </el-tag>
                                </template>
                            </el-table-column>
                            <el-table-column label="带宽限制" width="100">
                                <template #default="scope">
                                    <span v-if="scope.row.max_rate > 0">{{ scope.row.max_rate }} KB/s</span>
                                    <span v-else class="text-muted">不限</span>
                                </template>
                            </el-table-column>
                            <el-table-column label="上传">
                                <template #default="scope">
                                    <el-switch :model-value="scope.row.upload_perm" disabled />
                                </template>
                            </el-table-column>
                            <el-table-column label="下载">
                                <template #default="scope">
                                    <el-switch :model-value="scope.row.download_perm" disabled />
                                </template>
                            </el-table-column>
                            <el-table-column label="删除">
                                <template #default="scope">
                                    <el-switch :model-value="scope.row.delete_perm" disabled />
                                </template>
                            </el-table-column>
                            <el-table-column label="创建时间" prop="create_time" width="160" />
                            <el-table-column label="操作" width="280" fixed="right">
                                <template #default="scope">
                                    <el-button size="small" :type="scope.row.enabled ? 'warning' : 'success'" :disabled="!ftpAvailable" @click="toggleEnabled(scope.row)">
                                        {{ scope.row.enabled ? '禁用' : '启用' }}
                                    </el-button>
                                    <el-button size="small" :disabled="!ftpAvailable" @click="update(scope.row)">编辑</el-button>
                                    <el-button size="small" type="danger" :disabled="!ftpAvailable" @click="del(scope.row)">删除</el-button>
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
                                @current-change="handleCurrentChange"
                            />
                        </div>
                    </template>
                </el-card>
            </el-tab-pane>

            <!-- 活跃连接 -->
            <el-tab-pane label="活跃连接" name="connections">
                <el-card v-loading="connLoading">
                    <template #header>
                        <div class="card-header-row">
                            <span>当前活跃连接数: {{ connections.length }}</span>
                            <el-button size="small" type="primary" @click="getConnections">刷新</el-button>
                        </div>
                    </template>
                    <el-table :data="connections" empty-text="暂无活跃连接">
                        <el-table-column label="客户端IP" prop="client_ip" />
                        <el-table-column label="端口" prop="client_port" />
                        <el-table-column label="状态" prop="state" />
                        <el-table-column label="进程PID" prop="pid" />
                        <el-table-column label="用户" prop="user" />
                    </el-table>
                </el-card>
            </el-tab-pane>

            <!-- 传输日志 -->
            <el-tab-pane label="传输日志" name="logs">
                <el-card v-loading="logLoading">
                    <template #header>
                        <div class="card-header-row">
                            <el-form :inline="true">
                                <el-form-item label="用户名">
                                    <el-input size="small" v-model="logUsername" clearable placeholder="筛选用户" />
                                </el-form-item>
                                <el-form-item>
                                    <el-button type="primary" size="small" @click="getTransferLogs">查询</el-button>
                                </el-form-item>
                            </el-form>
                            <div class="log-stats" v-if="logStats">
                                <el-tag>总传输: {{ logStats.total_transfers }}</el-tag>
                                <el-tag type="success">上传: {{ logStats.total_upload }}</el-tag>
                                <el-tag type="warning">下载: {{ logStats.total_download }}</el-tag>
                            </div>
                        </div>
                    </template>
                    <el-table :data="transferLogs" empty-text="暂无传输日志">
                        <el-table-column label="时间" prop="time" width="200" />
                        <el-table-column label="方向" width="80">
                            <template #default="scope">
                                <el-tag :type="scope.row.direction === 'upload' ? 'success' : 'warning'" size="small">
                                    {{ scope.row.direction === 'upload' ? '上传' : '下载' }}
                                </el-tag>
                            </template>
                        </el-table-column>
                        <el-table-column label="文件" prop="filename" show-overflow-tooltip />
                        <el-table-column label="大小" width="120">
                            <template #default="scope">
                                {{ formatBytes(scope.row.file_size) }}
                            </template>
                        </el-table-column>
                        <el-table-column label="用户" prop="user" width="120" />
                        <el-table-column label="来源IP" prop="host" width="140" />
                        <el-table-column label="状态" prop="status" width="80" />
                    </el-table>
                </el-card>
            </el-tab-pane>

            <!-- 配置编辑 -->
            <el-tab-pane label="配置编辑" name="config">
                <el-card v-loading="configLoading">
                    <template #header>
                        <div class="card-header-row">
                            <span>vsftpd.conf</span>
                            <div>
                                <el-button size="small" type="primary" @click="saveConfig">保存配置</el-button>
                                <el-button size="small" type="warning" @click="restartVsftpd">重启服务</el-button>
                            </div>
                        </div>
                    </template>
                    <el-input
                        v-model="vsftpdConfig"
                        type="textarea"
                        :autosize="{ minRows: 20, maxRows: 40 }"
                        placeholder="vsftpd 配置文件内容"
                        spellcheck="false"
                        style="font-family: monospace;"
                    />
                </el-card>
            </el-tab-pane>

            <!-- 磁盘使用 -->
            <el-tab-pane label="磁盘使用" name="disk">
                <el-card v-loading="diskLoading">
                    <template #header>
                        <div class="card-header-row">
                            <span>FTP 用户磁盘使用情况</span>
                            <el-button size="small" type="primary" @click="getDiskUsage">刷新</el-button>
                        </div>
                    </template>
                    <el-table :data="diskUsages" empty-text="暂无数据">
                        <el-table-column label="用户名" prop="username" />
                        <el-table-column label="已用空间" width="150">
                            <template #default="scope">
                                {{ scope.row.used_human || '0 B' }}
                            </template>
                        </el-table-column>
                        <el-table-column label="文件数量" prop="file_count" width="120" />
                    </el-table>
                </el-card>
            </el-tab-pane>
        </el-tabs>

        <!-- 新增/编辑对话框 -->
        <el-dialog v-model="dialogVisible" :title="(form.id === 0 ? '新增' : '更新') + '账户'" width="500">
            <el-form ref="formRef" :model="form" :rules="rules" label-width="auto">
                <el-form-item label="用户名" prop="username">
                    <el-input v-model="form.username" placeholder="请输入用户名，仅能使用英文和数字" @input="handleInput" />
                </el-form-item>
                <el-form-item label="密码" prop="password" v-if="form.id === 0">
                    <el-input v-model="form.password" placeholder="请输入登录密码" type="password" show-password />
                </el-form-item>
                <el-form-item label="根目录" prop="root">
                    <el-input v-model="form.root" placeholder="请输入根目录路径" />
                </el-form-item>
                <el-form-item label="带宽限制" v-if="form.id > 0">
                    <el-input v-model.number="form.max_rate" placeholder="0表示不限速" type="number">
                        <template #append>KB/s</template>
                    </el-input>
                </el-form-item>
                <el-form-item label="上传权限" v-if="form.id > 0">
                    <el-switch v-model="form.is_upload" />
                </el-form-item>
                <el-form-item label="下载权限" v-if="form.id > 0">
                    <el-switch v-model="form.is_download" />
                </el-form-item>
                <el-form-item label="删除权限" v-if="form.id > 0">
                    <el-switch v-model="form.is_delete" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="dialogVisible = false">取消</el-button>
                <el-button type="primary" @click="handleSubmit">提交</el-button>
            </template>
        </el-dialog>

        <!-- 批量改权限对话框 -->
        <el-dialog v-model="batchPermDialogVisible" title="批量修改权限" width="400">
            <el-form label-width="auto">
                <el-form-item label="上传权限">
                    <el-switch v-model="batchPerm.upload" />
                </el-form-item>
                <el-form-item label="下载权限">
                    <el-switch v-model="batchPerm.download" />
                </el-form-item>
                <el-form-item label="删除权限">
                    <el-switch v-model="batchPerm.delete" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="batchPermDialogVisible = false">取消</el-button>
                <el-button type="primary" @click="batchSetPermissions">确定</el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage, ElMessageBox } from 'element-plus';

// ========== 基础状态 ==========
const ftpAvailable = ref(false);
const ftpLoading = ref(true);
const ftpServer = ref('');
const activeTab = ref('users');

// ========== 用户管理 ==========
const loading = ref(false);
const page = ref(1);
const limit = ref(15);
const total = ref(0);
const tableData = ref([]);
const dialogVisible = ref(false);
const formRef = ref(null);
const selectedRows = ref([]);
const search = ref({ name: '' });

const form = ref({
    id: 0,
    username: '',
    password: '',
    root: '/',
    max_rate: 0,
    is_upload: true,
    is_download: true,
    is_delete: true
});

const rules = {
    username: [
        { required: true, message: '请输入用户名', trigger: 'blur' },
        { min: 2, max: 32, message: '用户名长度为2-32个字符', trigger: 'blur' }
    ],
    password: [
        { required: true, message: '请输入密码', trigger: 'blur' },
        { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
    ],
    root: [
        { required: true, message: '请输入根目录路径', trigger: 'blur' }
    ]
};

// ========== 活跃连接 ==========
const connLoading = ref(false);
const connections = ref([]);

// ========== 传输日志 ==========
const logLoading = ref(false);
const transferLogs = ref([]);
const logUsername = ref('');
const logStats = ref(null);

// ========== 配置编辑 ==========
const configLoading = ref(false);
const vsftpdConfig = ref('');

// ========== 磁盘使用 ==========
const diskLoading = ref(false);
const diskUsages = ref([]);

// ========== 批量操作 ==========
const batchPermDialogVisible = ref(false);
const batchPerm = ref({ upload: true, download: true, delete: false });

// ========== 方法 ==========

const handleInput = value => {
    form.value.username = value.replace(/[^a-zA-Z0-9]/g, '');
}

const handleSelectionChange = rows => {
    selectedRows.value = rows;
}

const handleSubmit = () => {
    if (!formRef.value) return;
    formRef.value.validate((valid) => {
        if (!valid) return;
        if (form.value.id === 0) {
            api.post('/api/ftp/user', form.value).then(() => {
                ElMessage.success('添加成功');
                dialogVisible.value = false;
                getList();
            }).catch(err => {
                ElMessage.error(err.response?.data?.error || '添加失败');
            });
        } else {
            api.put('/api/ftp/update', form.value).then(() => {
                // 如果修改了带宽限制，单独调用设置接口
                if (form.value.max_rate !== undefined) {
                    api.put('/api/ftp/max-rate', {
                        username: form.value.username,
                        max_rate: form.value.max_rate
                    }).catch(() => {});
                }
                ElMessage.success('修改成功');
                dialogVisible.value = false;
                getList();
            }).catch(err => {
                ElMessage.error(err.response?.data?.error || '修改失败');
            });
        }
    });
}

const del = row => {
    ElMessageBox.confirm('确定删除此账户？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/ftp/' + encodeURIComponent(row.username)).then(() => {
            ElMessage.success('删除成功');
            getList();
        }).catch(err => {
            ElMessage.error(err.response?.data?.error || '删除失败');
        });
    }).catch(() => {});
}

const toggleEnabled = row => {
    const enabled = !row.enabled;
    api.put('/api/ftp/enabled', {
        username: row.username,
        enabled: enabled
    }).then(() => {
        ElMessage.success(enabled ? '已启用' : '已禁用');
        getList();
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '操作失败');
    });
}

const update = row => {
    form.value = {
        id: row.id,
        username: row.username,
        password: '',
        root: row.root_dir,
        max_rate: row.max_rate || 0,
        is_upload: row.upload_perm,
        is_download: row.download_perm,
        is_delete: row.delete_perm
    }
    dialogVisible.value = true;
}

const add = () => {
    form.value = {
        id: 0,
        username: '',
        password: '',
        root: '/',
        max_rate: 0,
        is_upload: true,
        is_download: true,
        is_delete: true
    }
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

const resetSearch = () => {
    search.value.name = '';
    page.value = 1;
    getList();
}

const getList = () => {
    loading.value = true;
    api.get('/api/ftp/list', {
        offset: (page.value - 1) * limit.value,
        limit: limit.value,
        name: search.value.name
    }).then(res => {
        total.value = res.total;
        tableData.value = res.list;
    }).catch(() => {
        ElMessage.error('获取FTP用户列表失败');
        tableData.value = [];
        total.value = 0;
    }).finally(() => {
        loading.value = false;
    });
}

// ========== 批量操作 ==========

const batchToggleEnabled = enabled => {
    const usernames = selectedRows.value.map(r => r.username);
    api.post('/api/ftp/batch/enabled', {
        usernames: usernames,
        enabled: enabled
    }).then(res => {
        ElMessage.success('操作成功，影响 ' + res.updated + ' 个用户');
        getList();
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '批量操作失败');
    });
}

const batchDelete = () => {
    const usernames = selectedRows.value.map(r => r.username);
    ElMessageBox.confirm('确定批量删除 ' + usernames.length + ' 个用户？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.post('/api/ftp/batch/delete', { usernames }).then(res => {
            ElMessage.success('删除成功，共 ' + res.deleted + ' 个');
            getList();
        }).catch(err => {
            ElMessage.error(err.response?.data?.error || '批量删除失败');
        });
    }).catch(() => {});
}

const batchSetPermissions = () => {
    const usernames = selectedRows.value.map(r => r.username);
    api.post('/api/ftp/batch/permissions', {
        usernames: usernames,
        upload: batchPerm.value.upload,
        download: batchPerm.value.download,
        delete: batchPerm.value.delete
    }).then(res => {
        ElMessage.success('权限设置成功，影响 ' + res.updated + ' 个用户');
        batchPermDialogVisible.value = false;
        getList();
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '批量设置权限失败');
    });
}

// ========== 活跃连接 ==========

const getConnections = () => {
    connLoading.value = true;
    api.get('/api/ftp/connections').then(res => {
        connections.value = res.connections || [];
    }).catch(() => {
        ElMessage.error('获取活跃连接失败');
        connections.value = [];
    }).finally(() => {
        connLoading.value = false;
    });
}

// ========== 传输日志 ==========

const getTransferLogs = () => {
    logLoading.value = true;
    const params = { limit: 200 };
    if (logUsername.value) {
        params.username = logUsername.value;
    }
    api.get('/api/ftp/logs', params).then(res => {
        transferLogs.value = res.logs || [];
    }).catch(() => {
        ElMessage.error('获取传输日志失败');
        transferLogs.value = [];
    }).finally(() => {
        logLoading.value = false;
    });
}

const getLogStats = () => {
    api.get('/api/ftp/logs/stats').then(res => {
        logStats.value = res;
    }).catch(() => {});
}

// ========== 配置编辑 ==========

const getVsftpdConfig = () => {
    configLoading.value = true;
    api.get('/api/ftp/config').then(res => {
        vsftpdConfig.value = res.content || '';
    }).catch(() => {
        ElMessage.error('读取配置失败');
        vsftpdConfig.value = '# 无法读取配置文件';
    }).finally(() => {
        configLoading.value = false;
    });
}

const saveConfig = () => {
    configLoading.value = true;
    api.put('/api/ftp/config', { content: vsftpdConfig.value }).then(() => {
        ElMessage.success('配置已保存');
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '保存配置失败');
    }).finally(() => {
        configLoading.value = false;
    });
}

const restartVsftpd = () => {
    ElMessageBox.confirm('确定重启 vsftpd 服务？正在传输的文件可能会中断。', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.post('/api/ftp/config/restart').then(() => {
            ElMessage.success('vsftpd 服务已重启');
        }).catch(err => {
            ElMessage.error(err.response?.data?.error || '重启失败');
        });
    }).catch(() => {});
}

// ========== 磁盘使用 ==========

const getDiskUsage = () => {
    diskLoading.value = true;
    api.get('/api/ftp/disk-usage').then(res => {
        diskUsages.value = res.usages || [];
    }).catch(() => {
        ElMessage.error('获取磁盘使用情况失败');
        diskUsages.value = [];
    }).finally(() => {
        diskLoading.value = false;
    });
}

// ========== 工具函数 ==========

const formatBytes = bytes => {
    if (!bytes || bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

// ========== Tab 切换 ==========

const onTabChange = name => {
    if (name === 'connections') getConnections();
    else if (name === 'logs') { getTransferLogs(); getLogStats(); }
    else if (name === 'config') getVsftpdConfig();
    else if (name === 'disk') getDiskUsage();
}

// ========== FTP 服务检测 ==========

const getFtpServer = () => {
    ftpLoading.value = true;
    api.get('/api/ftp/server').then(res => {
        ftpServer.value = res.server || '';
        ftpAvailable.value = !!res.available;
    }).catch(() => {
        ftpAvailable.value = false;
    }).finally(() => {
        ftpLoading.value = false;
    });
}

getFtpServer();
getList();
</script>

<style scoped>
.tips {
    margin-bottom: 10px;
}
.pagination {
    display: flex;
    justify-content: center;
    margin: 30px 0;
}
.batch-bar {
    margin-top: 10px;
    display: flex;
    align-items: center;
    gap: 10px;
}
.card-header-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
}
.log-stats {
    display: flex;
    gap: 8px;
}
.text-muted {
    color: #999;
}
</style>
