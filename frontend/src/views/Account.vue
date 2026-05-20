<template>
    <el-card v-loading="loading">
        <el-tabs v-model="tab" type="card" @tab-change="doSearch">
            <el-tab-pane label="管理员账户" name="admin"></el-tab-pane>
            <el-tab-pane label="系统账户" name="system"></el-tab-pane>
        </el-tabs>
        <div v-if="tab === 'admin'">
            <el-table :data="tableData">
                <el-table-column label="用户名" prop="name" />
                <el-table-column label="创建时间" prop="created_at" />
                <el-table-column label="更新时间" prop="updated_at" />
                <el-table-column label="操作" align="right">
                    <template #header>
                        <el-input v-model="search.name" size="small" placeholder="输入用户名进行搜索" class="input" />
                        <el-button size="small" type="success" @click="doSearch">搜索</el-button>
                        <el-button size="small" type="primary" @click="addAdmin">新增</el-button>
                    </template>
                    <template #default="scope">
                        <el-button size="small" @click="updateAdmin(scope.row)">编辑</el-button>
                        <el-button size="small" type="danger" @click="deleteAdmin(scope.row)">删除</el-button>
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
        </div>
        <el-table v-else :data="tableData">
            <el-table-column label="用户名" prop="Username">
                <template #default="scope">
                    <span class="name">{{ scope.row.Username }}</span>
                    <el-tag size="small" type="warning" v-if="scope.row.Username === currentAccount">当前用户</el-tag>
                </template>
            </el-table-column>
            <el-table-column label="用户ID (Unix) 或安全标识符 (Windows)" prop="UID" />
            <el-table-column label="组ID (Unix) 或安全标识符 (Windows)" prop="GID" />
            <el-table-column label="全名或注释" prop="FullName" />
            <el-table-column label="主目录" prop="HomeDir" />
            <el-table-column label="操作" align="right">
                <template #header>
                    <el-button size="small" type="primary" @click="addAccount">创建用户</el-button>
                </template>
                <template #default="scope">
                    <el-button size="small" type="danger" @click="deleteAccount(scope.row)">删除</el-button>
                </template>
            </el-table-column>
        </el-table>
        <el-dialog v-model="adminCreateVisible" title="新增管理员" width="500">
            <el-form :model="formAdmin" label-width="auto">
                <el-form-item label="用户名" required>
                    <el-input v-model="formAdmin.username" placeholder="仅支持英文名称和数字" @input="handleInput" />
                </el-form-item>
                <el-form-item label="登录密码" required>
                    <el-input v-model="formAdmin.password" type="password" show-password />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="adminCreateVisible = false">取消</el-button>
                <el-button type="primary" @click="adminCreateSubmit">提交</el-button>
            </template>
        </el-dialog>
        <el-dialog v-model="adminUpdateVisible" title="更改管理员密码" width="500">
            <el-form :model="formAdmin" label-width="auto">
                <el-form-item label="用户名" required>{{ formAdmin.username }}</el-form-item>
                <el-form-item label="登录密码" required>
                    <el-input v-model="formAdmin.password" type="password" show-password />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="adminUpdateVisible = false">取消</el-button>
                <el-button type="primary" @click="adminUpdateSubmit">提交</el-button>
            </template>
        </el-dialog>
        <el-dialog v-model="accountCreateVisible" title="新增系统账户" width="500">
            <el-form :model="formAccount" label-width="auto">
                <el-form-item label="用户名" required>
                    <el-input v-model="formAccount.username" placeholder="仅支持英文名称和数字" @input="handleAccountInput" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="accountCreateVisible = false">取消</el-button>
                <el-button type="primary" @click="accountCreateSubmit">提交</el-button>
            </template>
        </el-dialog>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';

const tab = ref('admin');
const loading = ref(false);
const tableData = ref([]);
const page = ref(1);
const limit = ref(10);
const total = ref(0);
const adminCreateVisible = ref(false);
const adminUpdateVisible = ref(false);
const accountCreateVisible = ref(false);
const currentAccount = ref('');
const adminId = ref(0);
const search = ref({
    name: ''
});

const formAdmin = ref({
    username: '',
    password: ''
});

const formAccount = ref({
    username: ''
});

const deleteAccount = row => {
    ElMessageBox.confirm('确定删除此系统账户？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/account/' + row.Username).then(res => {
            ElMessage.success('删除成功');
            getList();
        });
    });
}

const accountCreateSubmit = () => {
    api.post('/api/account/' + formAccount.value.username).then(res => {
        ElMessage.success('添加成功');
        getList();
    })
}

const addAccount = () => {
    accountCreateVisible.value = true;
    formAccount.value.username = '';
}

const deleteAdmin = row => {
    ElMessageBox.confirm('确定删除此管理员账户？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/user/' + row.id).then(res => {
            ElMessage.success('删除成功');
            getList();
        });
    });
}

const adminUpdateSubmit = () => {
    api.put('/api/user/' + adminId.value, {
        password: formAdmin.value.password
    }).then(res => {
        ElMessage.success('修改密码成功');
        adminUpdateVisible.value = false;
        getList();
    })
}

const updateAdmin = row => {
    adminUpdateVisible.value = true;
    adminId.value = row.id;
    formAdmin.value = {
        username: row.name,
        password: ''
    };
}

const adminCreateSubmit = () => {
    api.post('/api/user', formAdmin.value).then(res => {
        ElMessage.success('添加成功');
        adminCreateVisible.value = false;
        getList();
    })
}

const handleAccountInput = value => {
    formAccount.value.username = value.replace(/[^a-zA-Z0-9]/g, '');
}

const handleInput = value => {
    formAdmin.value.username = value.replace(/[^a-zA-Z0-9]/g, '');
}

const addAdmin = () => {
    adminCreateVisible.value = true;
    formAdmin.value = {
        name: '',
        password: ''
    }
}

const doSearch = () => {
    page.value = 1;
    getList();
}

const handleCurrentChange = value => {
    page.value = value;
    getList();
}

const getList = () => {
    loading.value = true;
    if(tab.value == 'admin'){
        api.get('/api/user/list',{
            ...search.value,
            offset: (page.value - 1) * limit.value,
            limit: limit.value
        }).then(res => {
            total.value = res.total;
            tableData.value = res.list;
        }).finally(() => {
            loading.value = false;
        })
    }else{
        api.get('/api/account/list').then(res => {
            tableData.value = res;
        }).finally(() => {
            loading.value = false;
        })
    }
}

const getCurrentAccount = () => {
    api.get('/api/account/current').then(res => {
        currentAccount.value = res.Username;
    })
}

getList();
getCurrentAccount();
</script>

<style lang="less" scoped>
.pagination{
    display: flex;
    justify-content: center;
    margin:30px 0;
}
.input{
    width: 200px;
    margin-right: 5px;
}
.name{
    margin-right: 10px;
}
</style>