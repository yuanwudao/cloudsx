<template>
    <div>
        <el-alert
            v-if="!ftpAvailable"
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
                        <el-input size="small" v-model="search.name" />
                    </el-form-item>
                    <el-form-item>
                        <el-button type="primary" size="small" @click="doSearch">查询</el-button>
                        <el-button type="success" size="small" :disabled="!ftpAvailable" @click="add">新增</el-button>
                    </el-form-item>
                </el-form>
            </template>
            <el-table :data="tableData" :style="{ opacity: ftpAvailable ? 1 : 0.5, pointerEvents: ftpAvailable ? 'auto' : 'none' }">
                <el-table-column label="用户名" prop="username" />
                <el-table-column label="根目录" prop="root_dir" />
                <el-table-column label="上传权限">
                    <template #default="scope">
                        <el-switch v-model="scope.row.upload_perm" disabled />
                    </template>
                </el-table-column>
                <el-table-column label="下载权限">
                    <template #default="scope">
                        <el-switch v-model="scope.row.download_perm" disabled />
                    </template>
                </el-table-column>
                <el-table-column label="删除权限">
                    <template #default="scope">
                        <el-switch v-model="scope.row.delete_perm" disabled />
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
        <el-dialog v-model="dialogVisible" :title="(form.id == 0 ? '新增' : '更新') + '账户'" width="500">
            <el-form :model="form" label-width="auto">
                <el-form-item label="用户名">
                    <el-input v-model="form.username" placeholder="请输入用户名，仅能使用英文" @input="handleInput" />
                </el-form-item>
                <el-form-item label="用户名" v-if="form.id == 0">
                    <el-input v-model="form.password" placeholder="请输入登录密码" type="password" show-password />
                </el-form-item>
                <el-form-item label="根目录">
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
import { ElMessage,ElMessageBox } from 'element-plus';

const ftpAvailable = ref(true);
const loading = ref(false);
const ftpServer = ref('');
const page = ref(1);
const limit = ref(15);
const total = ref(0);
const tableData = ref([]);
const dialogVisible = ref(false);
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

const handleInput = value => {
    form.value.username = value.replace(/[^a-zA-Z0-9]/g, '');
}

const handleSubmit = () => {
    if(form.value.id == 0){
        api.post('/api/ftp/user', form.value).then(res => {
            ElMessage.success('添加成功');
            dialogVisible.value = false;
            getList();
        })
    }else{
        api.put('/api/ftp/update', form.value).then(res => {
            ElMessage.success('修改成功');
            dialogVisible.value = false;
            getList();
        })
    }
}

const del = row => {
    ElMessageBox.confirm('确定删除此账户？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/ftp/' + row.username).then(res => {
            ElMessage.success('删除成功');
            getList();
        });
    });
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

const getList = () => {
    loading.value = true;
    api.get('/api/ftp/list',{
        offset: (page.value - 1) * limit.value,
        limit: limit.value,
        name: search.value.name
    }).then(res => {
        total.value = res.total;
        tableData.value = res.list;
    }).finally(() => {
        loading.value = false;
    })
}

const getFtpServer = () => {
    api.get('/api/ftp/server').then(res => {
        ftpServer.value = res.server || '';
        ftpAvailable.value = !!res.available;
    }).catch(() => {
        ftpAvailable.value = false;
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