<template>
    <el-card v-loading="loading">
        <el-alert class="alert" title="请注意，修改配置会重启面板，请慎重修改！" type="error" :closable="false" />
        <el-alert 
            v-if="version != ''"
            class="alert" 
            type="success" 
            :closable="false"
        >
            <template #default>
                <span>有新的版本可以更新，当前版本：{{ config.Version }}，最新版本：{{ version }}</span>
                <el-button class="button" @click="update" size="small" type="danger" link>立即更新</el-button>
            </template>
        </el-alert>
        <el-form v-if="config" :model="config" label-width="120px" class="form">
            <el-form-item label="当前版本">{{ config.Version }}</el-form-item>
            <el-form-item label="运行端口">
                <el-input-number v-model="config.Port" :min="1" :max="65535" />
            </el-form-item>
            <el-form-item label="数据目录">
                <el-input v-model="config.Data" class="input" />
            </el-form-item>
            <el-form-item label="访问安全目录">
                <el-input v-model="config.Web" class="input" />
            </el-form-item>
            <el-form-item>
                <el-button type="primary" @click="onSubmit">保存</el-button>
            </el-form-item>
        </el-form>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';

const config = ref(null);
const version = ref('');
const loading = ref(false);

const getConfig = () => {
    api.get('/api/config').then(res => {
        config.value = {
            ...res,
            Port: parseInt(res.Port)
        };
    })
}

const onSubmit = () => {
    ElMessageBox.confirm('更新配置会重启面板，确认更新？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.post('/api/config',{
            ...config.value,
            Port: config.value.Port.toString()
        }).then(res => {
            ElMessage.success('保存成功');
            window.location.href = window.location.protocol + '//' + window.location.host + '/' + config.value.Web;
        });
    });
}

const getVersion = () => {
    api.get('/api/config/version').then(res => {
        version.value = res.version;
    })
}

const update = () => {
    loading.value = true;
    api.put('/api/config/update').then(res => {
        ElMessage.success('更新成功');
        window.location.reload();
    }).catch(() => {
        loading.value = false;
        window.location.reload();
    })
}

getConfig();
getVersion();
</script>

<style scoped>
.input{
    width: 350px;
}
.form{
    margin-top: 20px;
}
.alert{
    margin-bottom: 5px;
}
.button{
    margin-left: 10px;
    vertical-align: 5%;
}
</style>