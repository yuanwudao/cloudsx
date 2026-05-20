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
        <el-card>
            <el-tabs v-model="tab" type="card" @tab-change="getList">
                <el-tab-pane label="出站规则" name="outbound"></el-tab-pane>
                <el-tab-pane label="入站规则" name="inbound"></el-tab-pane>
            </el-tabs>
            <el-table :data="tableData" :style="{ opacity: securityAvailable ? 1 : 0.5, pointerEvents: securityAvailable ? 'auto' : 'none' }">
                <el-table-column label="协议" prop="Protocol" width="180" />
                <el-table-column label="动作" prop="Policy" width="180" />
                <el-table-column label="端口" prop="Port" width="180" />
                <el-table-column label="源IP" prop="SourceIp" width="180" />
                <el-table-column label="目标IP" prop="DestIp" width="180" />
                <el-table-column label="备注" prop="Comment" />
                <el-table-column label="操作" align="right" width="180">
                    <template #header>
                        <el-button size="small" type="primary" :disabled="!securityAvailable" @click="add">新增</el-button>
                        <el-button size="small" type="danger" :disabled="!securityAvailable" @click="clear">清空</el-button>
                    </template>
                    <template #default="scope">
                        <el-button size="small" type="danger" :disabled="!securityAvailable" @click="del(scope.row)">删除</el-button>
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
import { ElMessage,ElMessageBox } from 'element-plus';

const securityAvailable = ref(true);
const currentOs = ref('');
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
    }).catch(() => {
        securityAvailable.value = false;
    });
}

const clear = () => {
    ElMessageBox.confirm('确定要清除所有规则？一旦清除无法恢复！', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
    }).then(() => {
        api.delete('/api/security/clear', { direction: tab.value, version: 'ipv4' }).then(res => {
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
        api.delete('/api/security', { id: row.id }).then(res => {
            ElMessage.success('删除成功');
            getList();
        })
    }).catch(() => {})
}

const handleSubmit = () => {
    api.post('/api/security', form.value).then(res => {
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
    api.get('/api/security/' + tab.value).then(res => {
        tableData.value = res;
    })
}

getStatus();
getList();
</script>

<style scoped>
.tips{
    margin-bottom: 10px;
}
</style>
