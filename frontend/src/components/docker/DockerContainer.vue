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
            <el-table-column label="操作" align="right" width="220">
                <template #header>
                    <el-button size="small" type="primary" @click="add">创建容器</el-button>
                    <el-button size="small" type="success" @click="showImportDialog">导入</el-button>
                </template>
                <template #default="scope">
                    <el-button size="small" type="primary" :loading="scope.row.exportLoading" @click="exportContainer(scope.row)">打包</el-button>
                    <el-button v-if="scope.row.Running" size="small" type="warning" :loading="stopLoading" circle @click="stop(scope.row.ID)">
                        <div class="stop"></div>
                    </el-button>
                    <el-button v-else size="small" type="success" :loading="startLoading" :icon="CaretRight" circle @click="start(scope.row.ID)" />
                    <el-button size="small" type="danger" :loading="delLoading" :icon="Delete" circle @click="del(scope.row.ID)" />
                </template>
            </el-table-column>
        </el-table>
        <SubmitContainer v-model="visible" />
        <el-dialog v-model="importVisible" title="导入容器" width="500">
            <el-form label-width="80px">
                <el-form-item label="tar文件">
                    <el-input v-model="importForm.path" placeholder="服务器上的tar文件路径" />
                </el-form-item>
                <el-form-item label="镜像名称">
                    <el-input v-model="importForm.image" placeholder="导入后的镜像名称，如：myapp:latest" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="importVisible = false">取消</el-button>
                <el-button type="primary" :loading="importLoading" @click="handleImport">导入</el-button>
            </template>
        </el-dialog>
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
const importVisible = ref(false);
const importLoading = ref(false);
const importForm = ref({ path: '', image: '' });

const stop = id => {
    stopLoading.value = true;
    api.post('/api/docker/container/stop/' + id).then(() => {
        ElMessage.success('容器已停止');
        getData();
    }).finally(() => {
        stopLoading.value = false;
    });
}

const del = id => {
    ElMessageBox.confirm('确定要删除该容器吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
    }).then(() => {
        delLoading.value = true;
        api.delete('/api/docker/container/' + id + '?force=true').then(() => {
            ElMessage.success('容器已删除');
            getData();
        }).finally(() => {
            delLoading.value = false;
        });
    }).catch(() => {});
}

const start = id => {
    startLoading.value = true;
    api.post('/api/docker/container/start/' + id).then(() => {
        ElMessage.success('容器已启动');
        getData();
    }).finally(() => {
        startLoading.value = false;
    });
}

const add = () => {
    visible.value = true;
}

const exportContainer = row => {
    row.exportLoading = true;
    api.post('/api/docker/tool/container-export',{
        id: row.ID,
        name: row.Name
    }).then(res => {
        ElMessage.success('容器已打包至：' + res.path);
    }).finally(() => {
        row.exportLoading = false;
    });
}

const showImportDialog = () => {
    importForm.value = { path: '', image: '' };
    importVisible.value = true;
}

const handleImport = () => {
    importLoading.value = true;
    api.post('/api/docker/tool/import',{
        path: importForm.value.path,
        image: importForm.value.image
    }).then(() => {
        ElMessage.success('导入成功');
        importVisible.value = false;
        getData();
    }).finally(() => {
        importLoading.value = false;
    });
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