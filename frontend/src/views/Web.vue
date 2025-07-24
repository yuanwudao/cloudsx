<template>
    <el-card>
        <el-table :data="tableData">
            <el-table-column label="网站类型" prop="type" width="180" />
            <el-table-column label="域名" prop="name" width="220" />
            <el-table-column label="配置文件路径" prop="path" />
            <el-table-column label="操作" width="220">
                <template #header>
                    <el-button size="small" type="success" @click="add">新增</el-button>
                </template>
                <template #default="scope">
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
        <el-dialog v-model="dialogVisible" :title="(form.id == 0 ? '新增' : '编辑') + '网站'" width="500">
            <el-form :model="form" label-width="auto">
                <!-- <el-form-item label="名称">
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
                </el-form-item> -->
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

const tableData = ref([]);
const page = ref(1);
const limit = ref(10);
const total = ref(0);
const dialogVisible = ref(false);
const form = ref({
    name: '',
    type: '',
    path: ''
});

const handleSubmit = () => {

}

const del = row => {

}

const edit = row => {

}

const add = () => {
    // form.value = {
    //     name: '',
    //     type: '',
    //     path: ''
    // }

    dialogVisible.value = true;
}

const getList = () => {
    api.get('/api/web/list',{
        page: page.value,
        size: limit.value
    }).then(res => {
        total.value = res.total;
        tableData.value = res.list;
    })
}

getList();
</script>