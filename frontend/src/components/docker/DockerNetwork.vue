<template>
    <div>
        <el-table :data="tableData">
            <el-table-column label="ID" prop="ID" width="180" />
            <el-table-column label="名称" prop="Name" />
            <el-table-column label="网络驱动类型" prop="Driver" width="180" />
            <el-table-column label="作用域" prop="Scope" width="180" />
            <el-table-column label="子网" prop="IPAMSubnet" width="180" />
            <el-table-column label="网关" prop="IPAMGateway" width="180" />
            <el-table-column label="创建时间" prop="Created" width="180" />
            <el-table-column label="操作" align="right" width="180">
                <template #header>
                    <el-button size="small" type="primary" @click="createNetwork">创建网络</el-button>
                </template>
                <template #default="scope">
                    <el-button size="small" type="danger" :loading="scope.row.deleteLoading" @click="del(scope.row)">删除</el-button>
                </template>
            </el-table-column>
        </el-table>
        <el-dialog v-model="dialogVisible" title="创建网络" width="500">
            <el-form :model="form" label-width="auto">
                <el-form-item label="名称">
                    <el-input v-model="form.name" placeholder="请输入网络名称" />
                </el-form-item>
                <el-form-item label="网络驱动类型">
                    <el-select v-model="form.driver" placeholder="请选择网络驱动类型">
                        <el-option label="bridge：默认的桥接网络" value="bridge" />
                        <el-option label="host：主机网络模式" value="host" />
                        <el-option label="overlay：用于Swarm集群" value="overlay" />
                        <el-option label="macvlan：MAC地址虚拟化" value="macvlan" />
                    </el-select>
                </el-form-item>
                <el-form-item label="子网">
                    <el-input v-model="form.subnet" placeholder="如：172.17.0.0/16" />
                </el-form-item>
                <el-form-item label="网关">
                    <el-input v-model="form.name" placeholder="如：172.17.0.1" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="dialogVisible = false">取消</el-button>
                <el-button type="primary" :loading="loading" @click="handleCreateNetwork">提交</el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';

const tableData = ref([]);
const dialogVisible = ref(false);
const loading = ref(false);
const form = ref({
    name: '',
    driver: 'bridge',
    subnet: '',
    gateway: ''
});

const handleCreateNetwork = () => {
    loading.value = true;
    api.post('/api/docker/network',form.value).then(() => {
        loading.value = false;
        ElMessage.success('创建成功');
        dialogVisible.value = false;
        getList();
    }).catch(() => {
        loading.value = false;
    })
}

const del = row => {
    row.deleteLoading = true;
    ElMessageBox.confirm('确定要删除此网络吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/docker/network/' + row.ID).then(() => {
            row.deleteLoading = false;
            ElMessage.success('删除成功');
            getList();
        }).catch(() => {
            row.deleteLoading = false;
        })
    })
}

const createNetwork = () => {
    form.value = {
        name: '',
        driver: 'bridge',
        subnet: '',
        gateway: ''
    }
    
    dialogVisible.value = true;
}

const getList = () => {
    api.get('/api/docker/network/list').then(res => {
        tableData.value = res;
    })
}

getList();
</script>