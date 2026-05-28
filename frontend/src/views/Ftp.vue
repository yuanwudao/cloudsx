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
            </template>
            <el-empty v-if="!ftpAvailable && !ftpLoading" description="未检测到 FTP 服务" />
            <template v-else>
                <el-table :data="tableData">
                    <el-table-column label="用户名" prop="username" />
                    <el-table-column label="根目录" prop="root_dir" />
                    <el-table-column label="上传权限">
                        <template #default="scope">
                            <el-switch :model-value="scope.row.upload_perm" disabled />
                        </template>
                    </el-table-column>
                    <el-table-column label="下载权限">
                        <template #default="scope">
                            <el-switch :model-value="scope.row.download_perm" disabled />
                        </template>
                    </el-table-column>
                    <el-table-column label="删除权限">
                        <template #default="scope">
                            <el-switch :model-value="scope.row.delete_perm" disabled />
                        </template>
                    </el-table-column>
                    <el-table-column label="创建时间" prop="create_time" />
                    <el-table-column label="更新时间" prop="update_time" />
                    <el-table-column label="操作">
                        <template #default="scope">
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
    </el-card>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage, ElMessageBox } from 'element-plus';

const ftpAvailable = ref(false);
const ftpLoading = ref(true);
const loading = ref(false);
const ftpServer = ref('');
const page = ref(1);
const limit = ref(15);
const total = ref(0);
const tableData = ref([]);
const dialogVisible = ref(false);
const formRef = ref(null);
const search = ref({
    name: ''
});

const form = ref({
    id: 0,
    username: '',
    password: '',
    root: '/',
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

const handleInput = value => {
    form.value.username = value.replace(/[^a-zA-Z0-9]/g, '');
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

const update = row => {
    form.value = {
        id: row.id,
        username: row.username,
        password: '',
        root: row.root_dir,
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
.tips{
    margin-bottom: 10px;
}
.pagination{
    display: flex;
    justify-content: center;
    margin:30px 0;
}
</style>
