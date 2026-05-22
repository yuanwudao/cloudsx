<template>
    <div>
        <el-alert
            v-if="!securityAvailable"
            class="tips"
            :title="'安全组功能仅支持 Linux 系统，当前系统为 ' + currentOs + '，功能不可用。'"
            type="warning"
            :closable="false"
            show-icon
        />
        <el-alert
            v-if="securityAvailable && !firewallInstalled"
            class="tips"
            title="未检测到可用的防火墙（firewalld/ufw/iptables），安全组功能不可用。"
            type="error"
            :closable="false"
            show-icon
        />
        <el-card>
            <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
                <div style="display:flex;align-items:center;gap:12px">
                    <span v-if="firewallInstalled" style="font-size:14px">
                        当前防火墙：<el-tag size="small" :type="firewallRunning ? 'success' : 'info'">{{ firewallType }}</el-tag>
                        <span style="margin-left:8px;color:#909399">{{ firewallRunning ? '运行中' : '已停止' }}</span>
                    </span>
                </div>
                <div v-if="securityAvailable && firewallInstalled" style="display:flex;gap:8px">
                    <el-button size="small" type="success" :disabled="firewallRunning || fwLoading" :loading="fwLoading" @click="startFirewall">启动防火墙</el-button>
                    <el-button size="small" type="danger" :disabled="!firewallRunning || fwLoading" :loading="fwLoading" @click="stopFirewall">停止防火墙</el-button>
                </div>
            </div>
            <el-tabs v-model="tab" type="card" @tab-change="getList">
                <el-tab-pane label="出站规则" name="outbound"></el-tab-pane>
                <el-tab-pane label="入站规则" name="inbound"></el-tab-pane>
            </el-tabs>
            <el-table :data="tableData" :style="{ opacity: securityAvailable && firewallRunning ? 1 : 0.5, pointerEvents: securityAvailable && firewallRunning ? 'auto' : 'none' }">
                <el-table-column label="协议" prop="protocol" width="180" />
                <el-table-column label="动作" prop="policy" width="180" />
                <el-table-column label="端口" prop="port" width="180" />
                <el-table-column label="源IP" prop="source_ip" width="180" />
                <el-table-column label="目标IP" prop="dest_ip" width="180" />
                <el-table-column label="备注" prop="comment" />
                <el-table-column label="操作" align="right" width="180">
                    <template #header>
                        <el-button size="small" type="primary" :disabled="!securityAvailable || !firewallRunning" @click="add">新增</el-button>
                        <el-button size="small" type="danger" :disabled="!securityAvailable || !firewallRunning" @click="clear">清空</el-button>
                    </template>
                    <template #default="scope">
                        <el-button size="small" type="danger" :disabled="!securityAvailable || !firewallRunning" @click="del(scope.row)">删除</el-button>
                    </template>
                </el-table-column>
            </el-table>
            <el-dialog v-model="dialogVisible" title="新增规则" width="500">
                <el-form :model="form" label-width="auto">
                    <el-form-item label="协议" required>
                        <el-select v-model="form.protocol" placeholder="请选择协议">
                            <el-option label="TCP" value="tcp"></el-option>
                            <el-option label="UDP" value="udp"></el-option>
                            <el-option label="ICMP" value="icmp"></el-option>
                            <el-option label="ALL" value="all"></el-option>
                        </el-select>
                    </el-form-item>
                    <el-form-item label="动作">
                        <el-select v-model="form.policy" placeholder="请选择动作">
                            <el-option label="允许" value="accept"></el-option>
                            <el-option label="拒绝" value="drop"></el-option>
                        </el-select>
                    </el-form-item>
                    <el-form-item label="端口" required>
                        <el-input-number v-model="form.port" :min="1" :max="65535" />
                    </el-form-item>
                    <el-form-item label="来源IP">
                        <el-input v-model="form.source_ip" />
                    </el-form-item>
                    <el-form-item label="目标IP">
                        <el-input v-model="form.dest_ip" />
                    </el-form-item>
                    <el-form-item label="备注">
                        <el-input v-model="form.comment" placeholder="可输入备注内容" />
                    </el-form-item>
                </el-form>
                <template #footer>
                    <el-button @click="dialogVisible = false">取消</el-button>
                    <el-button type="primary" @click="handleSubmit">提交</el-button>
                </template>
            </el-dialog>
        </el-card>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage, ElMessageBox } from 'element-plus';

const securityAvailable = ref(true);
const currentOs = ref('');
const firewallInstalled = ref(false);
const firewallRunning = ref(false);
const firewallType = ref('');
const fwLoading = ref(false);
const tab = ref('outbound');
const tableData = ref([]);
const dialogVisible = ref(false);
const form = ref({
    direction: '',
    protocol: '',
    port: 1,
    source_ip: '',
    dest_ip: '',
    policy: '',
    comment: '',
    version: 'ipv4',
});

const getStatus = () => {
    api.get('/api/security/status').then(res => {
        securityAvailable.value = !!res.available;
        currentOs.value = res.os || '';
        firewallInstalled.value = !!res.firewall_installed;
        firewallRunning.value = !!res.firewall_running;
        firewallType.value = res.firewall_type || '';
        getList();
    }).catch(() => {
        securityAvailable.value = false;
    });
}

const startFirewall = () => {
    fwLoading.value = true;
    api.post('/api/security/start').then(() => {
        ElMessage.success('防火墙已启动');
        getStatus();
    }).catch(err => {
        ElMessage.error(err.response?.data?.error || '启动失败');
    }).finally(() => {
        fwLoading.value = false;
    });
}

const stopFirewall = () => {
    ElMessageBox.confirm('确定要停止防火墙？停止后所有规则将失效。', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
    }).then(() => {
        fwLoading.value = true;
        api.post('/api/security/stop').then(() => {
            ElMessage.success('防火墙已停止');
            getStatus();
        }).catch(err => {
            ElMessage.error(err.response?.data?.error || '停止失败');
        }).finally(() => {
            fwLoading.value = false;
        });
    }).catch(() => {});
}

const clear = () => {
    ElMessageBox.confirm('确定要清除所有规则？一旦清除无法恢复！', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
    }).then(() => {
        api.delete('/api/security/clear?direction=' + tab.value).then(() => {
            ElMessage.success('清除成功');
            getList();
        })
    }).catch(() => {})
}

const del = row => {
    ElMessageBox.confirm('确定要删除此规则？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
    }).then(() => {
        api.delete('/api/security', {
            direction: tab.value,
            protocol: row.protocol,
            port: row.port,
            source_ip: row.source_ip,
            dest_ip: row.dest_ip,
            policy: row.policy,
            comment: row.comment,
            version: 'ipv4',
        }).then(() => {
            ElMessage.success('删除成功');
            getList();
        })
    }).catch(() => {})
}

const handleSubmit = () => {
    api.post('/api/security', form.value).then(() => {
        ElMessage.success('添加成功');
        dialogVisible.value = false;
        getList();
    })
}

const add = () => {
    form.value = {
        direction: tab.value,
        protocol: 'all',
        port: 1,
        source_ip: '',
        dest_ip: '',
        policy: 'accept',
        comment: '',
        version: 'ipv4',
    }
    dialogVisible.value = true;
}

const getList = () => {
    if (!firewallRunning.value) {
        tableData.value = [];
        return;
    }
    api.get('/api/security/' + tab.value).then(res => {
        tableData.value = res;
    })
}

getStatus();
</script>

<style scoped>
.tips {
    margin-bottom: 10px;
}
</style>
