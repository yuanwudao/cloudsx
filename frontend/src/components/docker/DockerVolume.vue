<template>
    <div>
        <el-table :data="tableData">
            <el-table-column label="名称/路径">
                <template #default="scope">
                    <p>{{ scope.row.Name }}</p>
                    <p class="mount">{{ scope.row.Mountpoint }}</p>
                </template>
            </el-table-column>
            <el-table-column label="标签">
                <template #default="scope">
                    <el-tag size="small" class="tag" v-for="(item,index) in Object.keys(scope.row.Labels)" :key="'label' + index">{{ item }}:{{ scope.row.Labels[item] }}</el-tag>
                </template>
            </el-table-column>
            <el-table-column label="驱动/作用域" width="120">
                <template #default="scope">
                    <p>{{ scope.row.Driver }}</p>
                    <p>{{ scope.row.Scope }}</p>
                </template>
            </el-table-column>
            <el-table-column label="驱动选项">
                <template #default="scope"></template>
            </el-table-column>
            <el-table-column label="创建时间" prop="CreatedAt" width="180" />
            <el-table-column label="操作" align="right" width="180">
                <template #header>
                    <el-button size="small" type="primary" @click="createVolume">创建卷</el-button>
                </template>
                <template #default="scope">
                    <el-button size="small" type="danger" :loading="scope.row.deleteLoading" @click="del(scope.row)">删除</el-button>
                </template>
            </el-table-column>
        </el-table>
        <el-dialog v-model="dialogVisible" title="创建网络" width="500">
            <el-form :model="form" label-width="auto">
                <el-form-item label="名称">
                    <el-input v-model="form.name" placeholder="请输入卷名称" />
                </el-form-item>
                <el-form-item label="驱动">
                    <el-select v-model="form.driver" placeholder="请选择卷驱动类型">
                        <el-option label="local：本地主机上的存储卷" value="local" />
                    </el-select>
                </el-form-item>
                <el-form-item label="配置参数">
                    <div v-for="(item,index) in form.options" :key="'option' + index" class="options">
                        <el-input size="small" v-model="item.name" placeholder="参数名称" class="short" />
                        <span>:</span>
                        <el-input size="small" v-model="item.value" placeholder="参数值" class="short" />
                        <el-icon class="del" @click="delOption(index)"><Delete /></el-icon>
                    </div>
                    <p><el-link type="primary" @click="addOption">添加配置参数</el-link></p>
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="dialogVisible = false">取消</el-button>
                <el-button type="primary" :loading="loading" @click="handleCreateVolume">提交</el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';
import { Delete } from '@element-plus/icons-vue';

const tableData = ref([]);
const dialogVisible = ref(false);
const loading = ref(false);
const form = ref({
    name: '',
    driver: '',
    options: []
});

const delOption = index => {
    form.value.options.splice(index,1);
}

const addOption = () => {
    form.value.options.push({
        name: '',
        value: ''
    });
}

const handleCreateVolume = () => {
    loading.value = true;
    api.post('/api/docker/volume',{
        ...form.value,
        options: form.value.options.filter(item => item.name != '' && item.value != '').reduce((acc, opt) => {
            acc[opt.name] = opt.value;
            return acc;
        }, {})
    }).then(() => {
        loading.value = false;
        ElMessage.success('创建成功');
        dialogVisible.value = false;
        getList();
    }).catch(() => {
        loading.value = false;
    })
}

const del = row => {
    ElMessageBox.confirm('此操作将永久删除该卷, 是否继续?', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        row.deleteLoading = true;
        api.delete('/api/docker/volume/del/' + row.Name).then(() => {
            row.deleteLoading = false;
            ElMessage.success('删除成功');
            getList();
        }).catch(() => {
            row.deleteLoading = false;
        })
    })
}

const createVolume = () => {
    form.value = {
        name: '',
        driver: '',
        options: []
    }

    dialogVisible.value = true;
}

const getList = () => {
    api.get('/api/docker/volume/list').then(res => {
        tableData.value = res;
    });
}

getList();
</script>

<style lang="less" scoped>
.mount{
    color: #999;
    font-size: 12px;
}
.options{
    width: 100%;

    .short{
        width: 150px;
    }

    span{
        margin: 0 10px;
    }

    .del{
        vertical-align: middle;
        margin-left: 10px;
        cursor: pointer;
    }

    .del:hover{
        color: #F56C6C;
    }
}
</style>