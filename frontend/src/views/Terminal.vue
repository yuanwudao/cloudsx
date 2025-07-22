<template>
    <el-card>
        <el-tabs v-model="tab" type="card" editable @edit="handleEdit">
            <el-tab-pane v-for="(item, index) in tabs" :name="item.name" :key="index" :label="'Terminal ' + (parseInt(item.name) + 1).toString()">
                <Xterm />
            </el-tab-pane>
        </el-tabs>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import Xterm from '@/components/Xterm.vue';
import { ElMessage } from 'element-plus';

const tab = ref('0');
const tabs = ref([
    {
        name: '0'
    }
]);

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
</script>