<template>
    <div>
        <el-descriptions title="统计" label-width="120px" class="desc">
            <el-descriptions-item label="所有容器">
                <el-tag type="primary">{{ containerTotal }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="已启动容器">
                <el-tag type="success">{{ containerRunning }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="已暂停容器">
                <el-tag type="danger">{{ containerPaused }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="已停止容器">
                <el-tag type="info">{{ containerStopped }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="容器编排">
                <el-tag type="warning">{{ composeNum }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="镜像">
                <el-tag type="warning">{{ imageNum }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="镜像仓库">
                <el-tag type="warning">{{ repositoryNum }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="网络">
                <el-tag type="warning">{{ networkNum }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="存储卷">
                <el-tag type="warning">{{ volumeNum }}</el-tag>
            </el-descriptions-item>
        </el-descriptions>
        <el-descriptions title="配置" label-width="250px" class="desc" :column="1">
            <el-descriptions-item label="Docker版本">{{ version }}</el-descriptions-item>
            <el-descriptions-item label="Socket路径">{{ socketPath }}</el-descriptions-item>
            <el-descriptions-item label="存储驱动">{{ storageDriver }}</el-descriptions-item>
            <el-descriptions-item label="调试模式">
                <el-tag type="success" v-if="debugMode">是</el-tag>
                <el-tag type="warning" v-else>否</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="实验性功能">
                <el-tag type="success" v-if="experimental">是</el-tag>
                <el-tag type="warning" v-else>否</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="是否启用内存限制">
                <el-tag type="success" v-if="memoryLimit">是</el-tag>
                <el-tag type="warning" v-else>否</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="是否启用交换分区（Swap）限制">
                <el-tag type="success" v-if="swapLimit">是</el-tag>
                <el-tag type="warning" v-else>否</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="是否启用内核内存限制">
                <el-tag type="success" v-if="kernelMemory">是</el-tag>
                <el-tag type="warning" v-else>否</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="镜像加速">
                <span v-if="repositoryMirrors.length == 0">暂无</span>
                <div v-else>
                    <el-tag type="primary" v-for="(item,index) in repositoryMirrors" :key="'mirror' + index">{{ item }}</el-tag>
                </div>
            </el-descriptions-item>
        </el-descriptions>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';

const containerTotal = ref(0);
const containerRunning = ref(0);
const containerPaused = ref(0);
const containerStopped = ref(0);
const composeNum = ref(0);
const imageNum = ref(0);
const repositoryNum = ref(0);
const networkNum = ref(0);
const volumeNum = ref(0);
const socketPath = ref('');
const repositoryMirrors = ref([]);
const debugMode = ref(false);
const experimental = ref(false);
const version = ref('');
const storageDriver = ref('');
const memoryLimit = ref(false);
const swapLimit = ref(false);
const kernelMemory = ref(false);

const getConfig = () => {
    api.get('/api/docker/tool/config').then(res => {
        containerTotal.value = res['general-info'].Containers;
        containerRunning.value = res['general-info'].ContainersRunning;
        containerPaused.value = res['general-info'].ContainersPaused;
        containerStopped.value = res['general-info'].ContainersStopped;
        imageNum.value = res['general-info'].Images;
        repositoryNum.value = res['registry-config']['registry-mirrors'].length;
        socketPath.value = res['socket-path'];
        repositoryMirrors.value = res['registry-config']['registry-mirrors'];
        debugMode.value = res['debug-mode'];
        experimental.value = res.experimental;
        version.value = res['general-info'].ServerVersion;
        storageDriver.value = res['general-info'].Driver;
        memoryLimit.value = res['general-info'].MemoryLimit;
        swapLimit.value = res['general-info'].SwapLimit;
        kernelMemory.value = res['general-info'].KernelMemory;
    })
}

const getAppNum = () => {
    api.get('/api/plugin/count').then(res => {
        composeNum.value = res.num;
    })
}

const getNetworkNum = () => {
    api.get('/api/docker/network/list').then(res => {
        networkNum.value = res.length;
    })
}

const getVolumeNum = () => {
    api.get('/api/docker/volume/list').then(res => {
        volumeNum.value = res.length;
    })
}

getConfig();
getAppNum();
getNetworkNum();
getVolumeNum();
</script>

<style scoped>
.desc{
    margin-bottom: 30px;
}
</style>