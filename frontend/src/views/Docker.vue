<template>
    <el-card>
        <el-tabs v-model="tab" type="card">
            <el-tab-pane label="概览" name="index">
                <DockerIndex :key="tab" />
            </el-tab-pane>
            <el-tab-pane label="容器" name="container">
                <DockerContainer :key="tab" />
            </el-tab-pane>
            <!-- <el-tab-pane label="编排" name="compose">
                <DockerCompose :key="tab" />
            </el-tab-pane> -->
            <el-tab-pane label="镜像" name="image">
                <DockerImage :key="tab" />
            </el-tab-pane>
            <el-tab-pane label="网络" name="network">
                <DockerNetwork :key="tab" />
            </el-tab-pane>
            <el-tab-pane label="存储卷" name="volume">
                <DockerVolume :key="tab" />
            </el-tab-pane>
            <!-- <el-tab-pane label="仓库" name="repository">
                <DockerRepository :key="tab" />
            </el-tab-pane> -->
            <!-- <el-tab-pane label="配置" name="config">
                <DockerConfig :key="tab" />
            </el-tab-pane> -->
        </el-tabs>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import DockerIndex from '@/components/docker/DockerIndex.vue';
import DockerContainer from '@/components/docker/DockerContainer.vue';
import DockerCompose from '@/components/docker/DockerCompose.vue';
import DockerImage from '@/components/docker/DockerImage.vue';
import DockerNetwork from '@/components/docker/DockerNetwork.vue';
import DockerVolume from '@/components/docker/DockerVolume.vue';
import DockerRepository from '@/components/docker/DockerRepository.vue';
import DockerConfig from '@/components/docker/DockerConfig.vue';

const tab = ref('index');
</script>