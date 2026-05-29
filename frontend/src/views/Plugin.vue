<template>
    <div>
        <el-card v-loading="loading">
            <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
                <span style="font-size:16px;font-weight:bold">插件管理</span>
                <el-button type="primary" @click="installDialog = true">安装插件</el-button>
            </div>
            <el-tabs v-model="activeCategory" @tab-change="onCategoryChange">
                <el-tab-pane v-for="cat in categories" :key="cat.key" :label="cat.label" :name="cat.key">
                    <template #label>
                        <span>{{ cat.label }} <el-badge :value="getCategoryCount(cat.key)" type="info" :hidden="getCategoryCount(cat.key) === 0" /></span>
                    </template>
                </el-tab-pane>
            </el-tabs>
            <el-row :gutter="16" style="margin-top:8px">
                <el-col :span="8" v-for="p in filteredPlugins" :key="p.id" style="margin-bottom:16px">
                    <el-card shadow="hover" class="plugin-card">
                        <div style="display:flex;flex-direction:column;height:100%">
                            <div style="display:flex;justify-content:space-between;align-items:center">
                                <span style="font-weight:bold">{{ p.name }}</span>
                                <el-tag :type="p.status === 'running' ? 'success' : p.status === 'error' ? 'danger' : !p.installed ? 'info' : 'warning'" size="small">
                                    {{ p.status === 'running' ? '运行中' : p.status === 'error' ? '错误' : !p.installed ? '未安装' : '已停用' }}
                                </el-tag>
                            </div>
                            <div style="color:#909399;font-size:13px;margin:8px 0 12px">{{ p.description }}</div>
                            <div style="margin-top:auto;display:flex;align-items:center;flex-wrap:nowrap;overflow:hidden">
                                <el-button-group>
                                    <el-button size="small" type="success" @click="doStart(p)" :disabled="p.status==='running' || actionLoading[p.id]" :loading="actionLoading[p.id]">启动</el-button>
                                    <el-button size="small" type="warning" @click="doStop(p)" :disabled="p.status==='stopped' || actionLoading[p.id]" :loading="actionLoading[p.id]">停止</el-button>
                                    <el-button size="small" @click="doRestart(p)" :disabled="actionLoading[p.id]" :loading="actionLoading[p.id]">重启</el-button>
                                </el-button-group>
                                <el-button size="small" @click="openConfig(p)" style="margin-left:8px" :disabled="!p.config || p.config.length===0">配置</el-button>
                                <el-button size="small" @click="openLogs(p)">日志</el-button>
                                <el-button size="small" type="danger" @click="doUninstall(p)" style="margin-left:8px" :disabled="!p.installed || actionLoading[p.id]">卸载</el-button>
                                <span v-if="p.author" style="margin-left:auto;color:#c0c4cc;font-size:12px;white-space:nowrap">{{ p.author }}</span>
                            </div>
                        </div>
                    </el-card>
                </el-col>
            </el-row>
            <el-empty v-if="filteredPlugins.length === 0" description="暂无插件" />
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
            <el-form label-width="140px">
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

        <el-dialog v-model="logDialog" :title="'日志 - ' + logPluginName" width="700px" @close="stopLogRefresh">
            <el-select v-model="logFile" placeholder="选择日志文件" style="margin-bottom:12px" @change="onLogFileChange">
                <el-option v-for="f in logFiles" :key="f" :label="f" :value="f" />
            </el-select>
            <pre ref="logPre" style="background:#1e1e1e;color:#d4d4d4;padding:12px;border-radius:4px;max-height:400px;overflow:auto;font-size:13px;white-space:pre-wrap">{{ logContent || '暂无日志' }}</pre>
        </el-dialog>
    </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue';
import api from '@/utils/api.js';
import { ElMessage, ElMessageBox } from 'element-plus';

const plugins = ref([]);
const loading = ref(false);
const activeCategory = ref('all');

const categories = [
    { key: 'all', label: '全部' },
    { key: '数据库', label: '数据库' },
    { key: 'Web服务', label: 'Web服务' },
    { key: '基础设施', label: '基础设施' },
    { key: '网络工具', label: '网络工具' },
    { key: '开发工具', label: '开发工具' },
];

const filteredPlugins = computed(() => {
    if (activeCategory.value === 'all') return plugins.value;
    return plugins.value.filter(p => p.category === activeCategory.value);
});

const getCategoryCount = (key) => {
    if (key === 'all') return plugins.value.length;
    return plugins.value.filter(p => p.category === key).length;
};

const onCategoryChange = () => {};
const installDialog = ref(false);
const installURL = ref('');
const installing = ref(false);
const uploadFile = ref(null);
const actionLoading = reactive({});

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
const logPre = ref(null);
let logRefreshTimer = null;

const scrollLogToBottom = () => {
    setTimeout(() => {
        if (logPre.value) {
            logPre.value.scrollTop = logPre.value.scrollHeight;
        }
    }, 50);
};

const startLogRefresh = () => {
    stopLogRefresh();
    logRefreshTimer = setInterval(() => {
        loadLogContent();
    }, 3000);
};

const stopLogRefresh = () => {
    if (logRefreshTimer) {
        clearInterval(logRefreshTimer);
        logRefreshTimer = null;
    }
};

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

const openLogsAndSelect = (pluginId, pluginName, targetLog) => {
    logPluginId.value = pluginId;
    logPluginName.value = pluginName;
    logFile.value = targetLog || '';
    logContent.value = '';
    logFiles.value = [];
    stopLogRefresh();
    api.get('/api/plugin/logs/' + pluginId).then(res => {
        logFiles.value = res.log_files || [];
        // 确保目标日志文件在列表中（即使还没生成）
        if (targetLog && !logFiles.value.includes(targetLog)) {
            logFiles.value.unshift(targetLog);
        }
        if (logFile.value) {
            loadLogContent();
        }
        logDialog.value = true;
        startLogRefresh();
    });
};

const onLogFileChange = () => {
    loadLogContent();
};

const doStart = (plugin) => {
    actionLoading[plugin.id] = true;
    openLogsAndSelect(plugin.id, plugin.name, 'start.log');
    api.post('/api/plugin/start/' + plugin.id, null, 600000).then(() => {
        ElMessage.success('启动成功');
        loadPlugins();
        stopLogRefresh();
        logDialog.value = false;
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '启动失败');
        stopLogRefresh();
    }).finally(() => {
        actionLoading[plugin.id] = false;
    });
};

const doStop = (plugin) => {
    actionLoading[plugin.id] = true;
    openLogsAndSelect(plugin.id, plugin.name, 'stop.log');
    api.post('/api/plugin/stop/' + plugin.id, null, 600000).then(() => {
        ElMessage.success('停止成功');
        loadPlugins();
        stopLogRefresh();
        logDialog.value = false;
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '停止失败');
        stopLogRefresh();
    }).finally(() => {
        actionLoading[plugin.id] = false;
    });
};

const doRestart = (plugin) => {
    actionLoading[plugin.id] = true;
    openLogsAndSelect(plugin.id, plugin.name, 'restart.log');
    api.post('/api/plugin/restart/' + plugin.id, null, 600000).then(() => {
        ElMessage.success('重启成功');
        loadPlugins();
        stopLogRefresh();
        logDialog.value = false;
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '重启失败');
        stopLogRefresh();
    }).finally(() => {
        actionLoading[plugin.id] = false;
    });
};

const doUninstall = (plugin) => {
    ElMessageBox.confirm('确定要卸载此插件吗？', '提示', { type: 'warning' }).then(() => {
        actionLoading[plugin.id] = true;
        openLogsAndSelect(plugin.id, plugin.name, 'uninstall.log');
        api.post('/api/plugin/uninstall/' + plugin.id, null, 600000).then(() => {
            ElMessage.success('卸载成功');
            loadPlugins();
            stopLogRefresh();
            logDialog.value = false;
        }).catch(err => {
            ElMessage.error(err.response?.data?.error || '卸载失败');
            stopLogRefresh();
        }).finally(() => {
            actionLoading[plugin.id] = false;
        });
    }).catch(() => {});
};

const doInstallURL = () => {
    if (!installURL.value) {
        ElMessage.warning('请输入插件地址');
        return;
    }
    installing.value = true;
    api.post('/api/plugin/install', { url: installURL.value }, 600000).then(() => {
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
    stopLogRefresh();
    api.get('/api/plugin/logs/' + plugin.id).then(res => {
        logFiles.value = res.log_files || [];
        logContent.value = res.content || '';
        if (logFiles.value.length > 0) {
            logFile.value = logFiles.value[0];
        }
        logDialog.value = true;
        startLogRefresh();
    });
};

const loadLogContent = () => {
    if (!logFile.value) return;
    const atBottom = logPre.value ? (logPre.value.scrollHeight - logPre.value.scrollTop - logPre.value.clientHeight < 30) : true;
    api.get('/api/plugin/logs/' + logPluginId.value, { params: { file: logFile.value } }).then(res => {
        logContent.value = res.content || '';
        if (atBottom) {
            scrollLogToBottom();
        }
    });
};

onMounted(loadPlugins);
onUnmounted(stopLogRefresh);
</script>

<style scoped>
.plugin-card {
    height: 100%;
}
.plugin-card :deep(.el-card__body) {
    height: 100%;
    box-sizing: border-box;
}
</style>
