<template>
    <div>
        <el-table :data="tableData">
            <el-table-column label="ID" prop="ID" width="180" />
            <el-table-column label="标签">
                <template #default="scope">
                    <el-tag size="small" class="tag" v-for="(item,index) in scope.row.RepoTags" :key="'tag' + index">{{ item }}</el-tag>
                </template>
            </el-table-column>
            <el-table-column label="大小" width="180">
                <template #default="scope">{{ utils.formatBytes(scope.row.Size) }}</template>
            </el-table-column>
            <el-table-column label="创建时间" prop="Created" width="180" />
            <el-table-column label="操作" align="right" width="280">
                <template #header>
                    <el-button size="small" type="primary" @click="pushImage">拉取镜像</el-button>
                    <el-button size="small" type="success" @click="showImportDialog">导入</el-button>
                </template>
                <template #default="scope">
                    <el-button size="small" type="primary" :loading="scope.row.exportLoading" @click="exportImage(scope.row)">打包</el-button>
                    <el-button size="small" type="danger" :loading="scope.row.deleteLoading" @click="del(scope.row)">删除</el-button>
                </template>
            </el-table-column>
        </el-table>
        <el-dialog v-model="dialogVisible" title="拉取镜像" width="500">
            <el-input v-model="imageName" placeholder="请输入镜像名称，如：nginx:latest" />
            <template #footer>
                <el-button @click="dialogVisible = false">取消</el-button>
                <el-button type="primary" :loading="loading" @click="handlePullImage">拉取</el-button>
            </template>
        </el-dialog>
        <el-dialog v-model="importVisible" title="导入镜像" width="500">
            <el-form label-width="100px">
                <el-form-item label="tar文件路径">
                    <el-input v-model="importPath" placeholder="服务器上docker save导出的tar文件路径" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="importVisible = false">取消</el-button>
                <el-button type="primary" :loading="importLoading" @click="handleLoad">导入</el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import utils from '@/utils/utils.js';
import { ElMessage,ElMessageBox } from 'element-plus';

const tableData = ref([]);
const dialogVisible = ref(false);
const imageName = ref('');
const loading = ref(false);
const importVisible = ref(false);
const importPath = ref('');
const importLoading = ref(false);

const del = row => {
    ElMessageBox.confirm('确定删除该镜像吗？','提示',{
        type: 'warning'
    }).then(() => {
        row.deleteLoading = true;
        api.delete('/api/docker/image/' + row.ID).then(() => {
            row.deleteLoading = false;
            ElMessage.success('镜像删除成功');
            getList();
        }).catch(() => {
            row.deleteLoading = false;
        })
    })
}

const handlePullImage = () => {
    loading.value = true;
    api.post('/api/docker/image/pull',{
        image: imageName.value
    }).then(res => {
        ElMessage.success('镜像拉取成功');
        loading.value = false;
        dialogVisible.value = false;
        getList();
    })
}

const pushImage = () => {
    imageName.value = '';
    dialogVisible.value = true;
}

const exportImage = row => {
    const image = row.RepoTags && row.RepoTags.length > 0 ? row.RepoTags[0] : row.ID;
    row.exportLoading = true;
    api.get('/api/docker/tool/export',{ image }).then(res => {
        ElMessage.success('镜像已打包至：' + res.path);
    }).finally(() => {
        row.exportLoading = false;
    });
}

const showImportDialog = () => {
    importPath.value = '';
    importVisible.value = true;
}

const handleLoad = () => {
    importLoading.value = true;
    api.post('/api/docker/tool/load',{ path: importPath.value }).then(() => {
        ElMessage.success('镜像导入成功');
        importVisible.value = false;
        getList();
    }).finally(() => {
        importLoading.value = false;
    });
}

const getList = () => {
    api.get('/api/docker/image').then(res => {
        tableData.value = res;
    });
}

getList();
</script>

<style scoped>
.tag{
    margin-right: 5px;
}
</style>