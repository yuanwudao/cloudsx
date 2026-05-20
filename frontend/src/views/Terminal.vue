<template>
    <div>
        <el-alert
            v-if="!terminalAvailable"
            class="tips"
            :title="'终端功能仅支持 Linux 系统，当前系统为 ' + currentOs + '，功能不可用。'"
            type="warning"
            :closable="false"
            show-icon
        />
        <el-card :style="{ opacity: terminalAvailable ? 1 : 0.5, pointerEvents: terminalAvailable ? 'auto' : 'none' }">
            <el-tabs v-model="tab" type="card" editable @edit="handleEdit">
                <el-tab-pane v-for="(item, index) in tabs" :name="item.name" :key="index" :label="'Terminal ' + (parseInt(item.name) + 1).toString()">
                    <Xterm />
                </el-tab-pane>
            </el-tabs>
        </el-card>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import Xterm from '@/components/Xterm.vue';
import { ElMessage } from 'element-plus';
import api from '@/utils/api.js';

const terminalAvailable = ref(true);
const currentOs = ref('');
const tab = ref('0');
const tabs = ref([
    {
        name: '0'
    }
]);

const getStatus = () => {
    api.get('/api/ws/status').then(res => {
        terminalAvailable.value = !!res.available;
        currentOs.value = res.os || '';
    }).catch(() => {
        terminalAvailable.value = false;
    });
}

const handleEdit = (name,action) => {
    if (action === 'add') {
        tabs.value.push({
            name: (parseInt(tabs.value[tabs.value.length - 1].name) + 1).toString()
        });

        tab.value = tabs.value[tabs.value.length - 1].name;
    }else{
        if(tabs.value.length == 1){
            ElMessage.error('至少保留一个终端');
            return;
        }

        tabs.value.splice(tabs.value.findIndex(item => item.name === name), 1);

        if(name == tab.value){
            tab.value = tabs.value[tabs.value.length - 1].name;
        }
    }
}

getStatus();
</script>

<style scoped>
.tips{
    margin-bottom: 10px;
}
</style>
