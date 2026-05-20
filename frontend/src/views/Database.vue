<template>
    <el-card v-loading="loading">
        <el-table :data="tableData">
            <el-table-column label="名称" prop="name" width="180" />
            <el-table-column label="类型" prop="type" />
            <el-table-column label="地址" prop="config.host" />
            <el-table-column label="端口" prop="config.port" />
            <el-table-column label="用户名" prop="config.username" />
            <el-table-column label="密码" prop="config.password" width="180" />
            <el-table-column label="数据库名" prop="config.dbname" />
            <el-table-column label="创建时间" prop="created_at" width="180" />
            <el-table-column label="更新时间" prop="updated_at" width="180" />
            <el-table-column label="操作" width="220">
                <template #header>
                    <el-button size="small" type="success" @click="add">新增</el-button>
                </template>
                <template #default="scope">
                    <el-button size="small" @click="test(scope.row)">测试连接</el-button>
                    <el-button size="small" type="primary" @click="edit(scope.row)">编辑</el-button>
                    <el-button size="small" type="danger" @click="del(scope.row)">删除</el-button>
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
        <el-dialog v-model="dialogVisible" :title="(form.id == 0 ? '新增' : '编辑') + '数据库'" width="500">
            <el-form :model="form" label-width="auto">
                <el-form-item label="名称">
                    <el-input v-model="form.name" placeholder="请输入名称" />
                </el-form-item>
                <el-form-item label="请选择类型">
                    <el-select v-model="form.type" placeholder="请选择数据库类型">
                        <el-option label="MySQL" value="mysql" />
                        <el-option label="PostgreSQL" value="postgres" />
                        <el-option label="Sqlite3" value="sqlite3" />
                        <el-option label="Oracle" value="oracle" />
                    </el-select>
                </el-form-item>
                <el-form-item label="数据库地址">
                    <el-input v-model="form.host" placeholder="请输入数据库地址" />
                </el-form-item>
                <el-form-item label="数据库端口">
                    <el-input-number v-model="form.port" :min="1" :max="65535" />
                </el-form-item>
                <el-form-item label="用户名">
                    <el-input v-model="form.username" placeholder="请输入数据库用户名，仅支持英文名称和数字" @input="handleInput" />
                </el-form-item>
                <el-form-item label="连接密码">
                    <el-input v-model="form.password" placeholder="请输入数据库连接密码" />
                </el-form-item>
                <el-form-item label="数据库名称">
                    <el-input v-model="form.dbname" placeholder="请输入连接数据库名称" />
                </el-form-item>
                <el-form-item label="SSL模式" v-if="form.type == 'postgres'">
                    <el-input v-model="form.sslmode" placeholder="PostgreSQL需要填写此项" />
                </el-form-item>
                <el-form-item label="数据库编码" v-if="form.type == 'mysql'">
                    <el-input v-model="form.charset" placeholder="MySQL需要填写此项" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="dialogVisible = false">取消</el-button>
                <el-button type="primary" @click="handleSubmit">提交</el-button>
            </template>
        </el-dialog>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';

const loading = ref(false);
const page = ref(1);
const limit = ref(15);
const total = ref(0);
const tableData = ref([]);
const dialogVisible = ref(false);
const form = ref({
    id: 0,
    name: '',
    type: '',
    host: '',
    port: 3306,
    username: '',
    password: '',
    dbname: '',
    sslmode: '',
    charset: 'utf8'
});

const test = row => {
    api.post('/api/db/test/' + row.id).then(res => {
        ElMessage.success('此数据库可以正常连接');
    })
}

const handleSubmit = () => {
    if(form.value.id == 0){
        api.post('/api/db',form.value).then(res => {
            ElMessage.success('添加成功');
            dialogVisible.value = false;
            getList();
        });
    }else{
        api.put('/api/db/' + form.value.id,form.value).then(res => {
            ElMessage.success('修改成功');
            dialogVisible.value = false;
            getList();
        })
    }
}

const del = row => {
    ElMessageBox.confirm('确定删除此数据库？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/db/' + row.id).then(res => {
            ElMessage.success('删除成功');
            getList();
        });
    });
}

const edit = row => {
    form.value = {
        id: row.id,
        name: row.name,
        type: row.type,
        host: row.config.host,
        port: row.config.port,
        username: row.config.username,
        password: row.config.password,
        dbname: row.config.dbname,
        sslmode: row.config.sslmode || '',
        charset: row.config.charset || ''
    }

    dialogVisible.value = true;
}

const add = () => {
    form.value = {
        id: 0,
        name: '',
        type: '',
        host: '',
        port: 3306,
        username: '',
        password: '',
        dbname: '',
        sslmode: '',
        charset: 'utf8'
    }

    dialogVisible.value = true;
}

const handleInput = value => {
    form.value.username = value.replace(/[^a-zA-Z0-9]/g, '');
}

const handleCurrentChange = value => {
    page.value = value;
    getList();
}

const getList = () => {
    loading.value = true;
    api.get('/api/db',{
        offset: (page.value - 1) * limit.value,
        limit: limit.value
    }).then(res => {
        total.value = res.total;
        tableData.value = res.list;
    }).finally(() => {
        loading.value = false;
    })
}

getList();
</script>

<style scoped>
.pagination{
    display: flex;
    justify-content: center;
    margin:30px 0;
}
</style>