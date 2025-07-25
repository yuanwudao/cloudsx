<template>
    <div>
        <el-table :data="tableData">
            <el-table-column label="ID" prop="ID" />
            <el-table-column label="名称" prop="Name" />
            <el-table-column label="镜像" prop="Image" />
            <el-table-column label="状态" prop="Status" />
            <el-table-column label="IP" prop="IPAddress" />
            <el-table-column label="端口" prop="Ports" />
            <el-table-column label="创建时间" prop="Created" />
            <el-table-column label="启动命令" prop="Command" />
            <el-table-column label="操作" align="right">
                <template #header>
                    <el-button size="small" type="primary" @click="add">创建容器</el-button>
                </template>
                <template #default="scope">
                    <el-button v-if="scope.row.Running" size="small" type="warning" :loading="stopLoading" circle @click="stop(scope.row.ID)">
                        <div class="stop"></div>
                    </el-button>
                    <el-button v-else size="small" type="success" :loading="startLoading" :icon="CaretRight" circle @click="start(scope.row.ID)" />
                    <el-button size="small" type="danger" :loading="delLoading" :icon="Delete" circle @click="del(scope.row.ID)" />
                </template>
            </el-table-column>
        </el-table>
        <SubmitContainer v-model="visible" />
    </div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';
import { Delete,CaretRight } from '@element-plus/icons-vue';
import SubmitContainer from '@/components/docker/SubmitContainer.vue';

const tableData = ref([]);
const startLoading = ref(false);
const delLoading = ref(false);
const stopLoading = ref(false);
const visible = ref(false);

const stop = id => {

}

const del = id => {

}

const start = id => {

}

const add = () => {
    visible.value = true;
}

const getData = () => {
    api.get('/api/docker/container').then(res => {
        tableData.value = res;
    })
}

getData();
</script>

<style scoped>
.stop{
    width: 8px;
    height: 8px;
    background: #fff;
    border-radius: 1px;
    opacity: 0.8;
}
</style>