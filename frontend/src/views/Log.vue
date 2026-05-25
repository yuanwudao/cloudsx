<template>
    <el-card v-loading="loading">
        <el-tabs v-model="tab" type="card" @tab-change="doSearch">
            <el-tab-pane label="管理员操作日志" name="admin"></el-tab-pane>
            <el-tab-pane label="系统日志" name="system"></el-tab-pane>
        </el-tabs>
        <el-table :data="tableData">
            <el-table-column v-if="tab == 'admin'" label="用户名" prop="username" width="120" />
            <el-table-column label="记录时间" width="220">
                <template #default="{ row }">{{ row.created_at || row.timestamp }}</template>
            </el-table-column>
            <el-table-column label="操作内容" prop="content">
                <template #header>
                    <SelectAdmin v-if="tab == 'admin'" width="180px" size="small" v-model="search.uid" />
                    <el-select v-else v-model="filename" placeholder="请选择日志文件" clearable size="small" class="select">
                        <el-option v-for="(item,index) in fileList" :key="'file' + index" :label="item.name" :value="item.name" />
                    </el-select>
                    <el-input v-model="search.content" size="small" placeholder="搜索日志内容" class="input" />
                    <el-button size="small" type="success" @click="doSearch">搜索</el-button>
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
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import SelectAdmin from '@/components/select/SelectAdmin.vue';

const tab = ref('admin');
const loading = ref(false);
const page = ref(1);
const limit = ref(15);
const total = ref(0);
const tableData = ref([]);
const fileList = ref([]);
const filename = ref('');
const search = ref({
    uid: 0,
    content: ''
});

const handleCurrentChange = value => {
    page.value = value;
    getList();
}

const doSearch = () => {
    page.value = 1;
    getList();
}

const getAdminLogs = () => {
    loading.value = true;
    api.get('/api/log/admin',{
        offset: (page.value - 1) * limit.value,
        limit: limit.value,
        ...search.value
    }).then(result => {
        tableData.value = result.list;
        total.value = result.total;
    }).finally(() => {
        loading.value = false;
    });
}

const getSystemLogs = () => {
    loading.value = true;
    if(fileList.value.length == 0){
        api.get('/api/log/files').then(res => {
            fileList.value = res.filter(item => !item.isDir);
            if(fileList.value.length > 0){
                filename.value = fileList.value[0].name;
            }
            if(!filename.value){
                loading.value = false;
                return;
            }
            api.get('/api/log/system',{
                page: page.value,
                size: limit.value,
                content: search.value.content,
                filename: filename.value
            }).then(result => {
                tableData.value = result.list;
                total.value = result.total;
            }).finally(() => {
                loading.value = false;
            });
        })
    }else{
        api.get('/api/log/system',{
            page: page.value,
            size: limit.value,
            content: search.value.content,
            filename: filename.value
        }).then(result => {
            tableData.value = result.list;
            total.value = result.total;
        }).finally(() => {
            loading.value = false;
        });
    }
}

const getList = () => {
    if(tab.value == 'admin'){
        getAdminLogs();
    }else{
        getSystemLogs();
    }
}

getList();
</script>

<style lang="less" scoped>
.pagination{
    display: flex;
    justify-content: center;
    margin:30px 0;
}
.input{
    width: 300px;
    margin-right: 5px;
    margin-left: 5px;
}
.select{
    width: 180px;
}
</style>