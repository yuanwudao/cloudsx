<template>
    <div>
        <el-card v-loading="loading">
            <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
                <span style="font-size:16px;font-weight:bold">插件管理</span>
                <el-button type="primary" @click="installDialog = true">安装插件</el-button>
            </div>
            <el-row :gutter="16">
                <el-col :span="8" v-for="p in plugins" :key="p.id" style="margin-bottom:16px">
                    <el-card shadow="hover">
                        <div style="display:flex;justify-content:space-between;align-items:center">
                            <span style="font-weight:bold">{{ p.name }}</span>
                            <el-tag :type="p.status === 'running' ? 'success' : p.status === 'error' ? 'danger' : 'info'" size="small">
                                {{ p.status === 'running' ? '运行中' : p.status === 'error' ? '错误' : '已停止' }}
                            </el-tag>
                        </div>
                        <div style="color:#909399;font-size:13px;margin:8px 0">{{ p.description }}</div>
                        <div style="color:#c0c4cc;font-size:12px;margin-bottom:12px">
                            v{{ p.version }}
                            <span v-if="p.author"> · {{ p.author }}</span>
                        </div>
                        <div>
                            <el-button-group>
                                <el-button size="small" type="success" @click="doStart(p.id)" :disabled="p.status==='running'">启动</el-button>
                                <el-button size="small" type="warning" @click="doStop(p.id)" :disabled="p.status==='stopped'">停止</el-button>
                                <el-button size="small" @click="doRestart(p.id)">重启</el-button>
                            </el-button-group>
                            <el-button size="small" @click="openConfig(p)" style="margin-left:8px" :disabled="!p.config || p.config.length===0">配置</el-button>
                            <el-button size="small" @click="openLogs(p)">日志</el-button>
                            <el-button size="small" type="danger" @click="doUninstall(p.id)" style="margin-left:8px">卸载</el-button>
                        </div>
                    </el-card>
                </el-col>
            </el-row>
            <el-empty v-if="plugins.length === 0" description="暂无插件" />
        </el-card>

        <el-dialog v-model="installDialog" title="安装插件" width="500px">
            <el-tabs>
                <el-tab-pane label="从URL安装">
                    <el-input v-model="installURL" placeholder="输入插件压缩包地址 (tar.gz / zip)" />
                    <el-button type="primary" @click="doInstallURL" :loading="installing" style="margin-top:12px">安装</el-button>
                </el-tab-pane>
                <el-tab-pane label="上传安装">
                    <el-upload :auto-upload="false" :on-change="onFileChange" :limit="1" accept=".zip,.tar,.gz,.tar.gz">
                        <el-button type="primary">选择文件</el-button>
                    </el-upload>
                    <el-button type="primary" @click="doInstallLocal" :loading="installing" style="margin-top:12px">安装</el-button>
                </el-tab-pane>
            </el-tabs>
        </el-dialog>

        <el-dialog v-model="configDialog" :title="'配置 - ' + configName" width="500px">
            <el-form label-width="120px">
                <el-form-item v-for="field in configFields" :key="field.key" :label="field.label">
                    <el-input v-if="field.type === 'string'" v-model="configData[field.key]" />
                    <el-input-number v-else-if="field.type === 'number'" v-model="configData[field.key]" />
                    <el-switch v-else-if="field.type === 'boolean'" v-model="configData[field.key]" />
                    <el-select v-else-if="field.type === 'select'" v-model="configData[field.key]">
                        <el-option v-for="o in field.options" :key="o" :label="o" :value="o" />
                    </el-select>
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="configDialog = false">取消</el-button>
                <el-button type="primary" @click="saveConfig">保存</el-button>
            </template>
        </el-dialog>

        <el-dialog v-model="logDialog" :title="'日志 - ' + logPluginName" width="700px">
            <el-select v-model="logFile" placeholder="选择日志文件" style="margin-bottom:12px" @change="loadLogContent">
                <el-option v-for="f in logFiles" :key="f" :label="f" :value="f" />
            </el-select>
            <pre style="background:#1e1e1e;color:#d4d4d4;padding:12px;border-radius:4px;max-height:400px;overflow:auto;font-size:13px;white-space:pre-wrap">{{ logContent || '暂无日志' }}</pre>
        </el-dialog>
    </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import api from '@/utils/api.js';
import { ElMessage, ElMessageBox } from 'element-plus';

const plugins = ref([]);
const loading = ref(false);
const installDialog = ref(false);
const installURL = ref('');
const installing = ref(false);
const uploadFile = ref(null);

const configDialog = ref(false);
const configName = ref('');
const configPluginId = ref('');
const configFields = ref([]);
const configData = ref({});

const logDialog = ref(false);
const logPluginName = ref('');
const logPluginId = ref('');
const logFile = ref('');
const logFiles = ref([]);
const logContent = ref('');

const loadPlugins = () => {
    loading.value = true;
    api.get('/api/plugin/list').then(res => {
        plugins.value = res || [];
    }).catch(() => {
        plugins.value = [];
    }).finally(() => {
        loading.value = false;
    });
};

const doStart = (id) => {
    api.post('/api/plugin/start/' + id).then(() => {
        ElMessage.success('启动成功');
        loadPlugins();
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '启动失败');
    });
};

const doStop = (id) => {
    api.post('/api/plugin/stop/' + id).then(() => {
        ElMessage.success('停止成功');
        loadPlugins();
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '停止失败');
    });
};

const doRestart = (id) => {
    api.post('/api/plugin/restart/' + id).then(() => {
        ElMessage.success('重启成功');
        loadPlugins();
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '重启失败');
    });
};

const doUninstall = (id) => {
    ElMessageBox.confirm('确定要卸载此插件吗？', '提示', { type: 'warning' }).then(() => {
        api.post('/api/plugin/uninstall/' + id).then(() => {
            ElMessage.success('卸载成功');
            loadPlugins();
        }).catch(err => {
            ElMessage.error(err.response?.data?.error || '卸载失败');
        });
    }).catch(() => {});
};

const doInstallURL = () => {
    if (!installURL.value) {
        ElMessage.warning('请输入插件地址');
        return;
    }
    installing.value = true;
    api.post('/api/plugin/install', { url: installURL.value }).then(() => {
        ElMessage.success('安装成功');
        installDialog.value = false;
        installURL.value = '';
        loadPlugins();
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '安装失败');
    }).finally(() => {
        installing.value = false;
    });
};

const onFileChange = (file) => {
    uploadFile.value = file.raw;
};

const doInstallLocal = () => {
    if (!uploadFile.value) {
        ElMessage.warning('请选择插件文件');
        return;
    }
    installing.value = true;
    const formData = new FormData();
    formData.append('file', uploadFile.value);
    api.post('/api/plugin/install-local', formData, {
        headers: { 'Content-Type': 'multipart/form-data' }
    }).then(() => {
        ElMessage.success('安装成功');
        installDialog.value = false;
        uploadFile.value = null;
        loadPlugins();
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '安装失败');
    }).finally(() => {
        installing.value = false;
    });
};

const openConfig = (plugin) => {
    configPluginId.value = plugin.id;
    configName.value = plugin.name;
    configFields.value = plugin.config || [];
    api.get('/api/plugin/config/' + plugin.id).then(res => {
        configData.value = res || {};
        configDialog.value = true;
    });
};

const saveConfig = () => {
    api.post('/api/plugin/config/' + configPluginId.value, configData.value).then(() => {
        ElMessage.success('配置已保存');
        configDialog.value = false;
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '保存失败');
    });
};

const openLogs = (plugin) => {
    logPluginId.value = plugin.id;
    logPluginName.value = plugin.name;
    logFile.value = '';
    logContent.value = '';
    logFiles.value = [];
    api.get('/api/plugin/logs/' + plugin.id).then(res => {
        logFiles.value = res.log_files || [];
        logContent.value = res.content || '';
        if (logFiles.value.length > 0) {
            logFile.value = logFiles.value[0];
        }
        logDialog.value = true;
    });
};

const loadLogContent = () => {
    api.get('/api/plugin/logs/' + logPluginId.value, { params: { file: logFile.value } }).then(res => {
        logContent.value = res.content || '';
    });
};

onMounted(loadPlugins);
</script>
