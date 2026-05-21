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
                <el-button type="primary" @click="onSubmit" :disabled="countdown > 0">
                    保存
                    <span v-if="countdown > 0">({{ countdown }}s)</span>
                </el-button>
            </el-form-item>
        </el-form>
    </el-card>
</template>

<script setup>
import { ref, onUnmounted } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';

const config = ref(null);
const version = ref('');
const loading = ref(false);
const countdown = ref(0);
let countdownTimer = null;

onUnmounted(() => {
    if (countdownTimer) clearInterval(countdownTimer);
});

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
            ElMessage.success('保存成功，面板正在重启...');
            countdown.value = 5;
            if (countdownTimer) clearInterval(countdownTimer);
            countdownTimer = setInterval(() => {
                countdown.value--;
                if (countdown.value <= 0) {
                    clearInterval(countdownTimer);
                    window.location.href = window.location.protocol + '//' + window.location.host + '/' + config.value.Web;
                }
            }, 1000);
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
    ElMessage.info('正在下载更新，请稍候...');
    api.put('/api/config/update').then(res => {
        ElMessage.success('更新成功，面板正在重启...');
        countdown.value = 5;
        if (countdownTimer) clearInterval(countdownTimer);
        countdownTimer = setInterval(() => {
            countdown.value--;
            if (countdown.value <= 0) {
                clearInterval(countdownTimer);
                window.location.reload();
            }
        }, 1000);
    }).catch(() => {
        loading.value = false;
        ElMessage.error('更新失败，请重试');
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