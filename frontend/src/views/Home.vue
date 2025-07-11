<template>
    <el-container>
        <el-main class="main">
            <el-card class="card">
                <template #header>概览</template>
                <el-row class="stat">
                    <el-col :span="4">
                        <el-statistic :value="webNum" :value-style="numberStyle">
                            <template #title>
                                <span class="name">网站</span>
                            </template>
                        </el-statistic>
                    </el-col>
                    <el-col :span="4">
                        <el-statistic :value="ftpUserNum" :value-style="numberStyle">
                            <template #title>
                                <span class="name">FTP</span>
                            </template>
                        </el-statistic>
                    </el-col>
                    <el-col :span="4">
                        <el-statistic :value="dbNum" :value-style="numberStyle">
                            <template #title>
                                <span class="name">数据库</span>
                            </template>
                        </el-statistic>
                    </el-col>
                    <el-col :span="4">
                        <el-statistic :value="crontabNum" :value-style="numberStyle">
                            <template #title>
                                <span class="name">计划任务</span>
                            </template>
                        </el-statistic>
                    </el-col>
                    <el-col :span="4">
                        <el-statistic :value="appNum" :value-style="numberStyle">
                            <template #title>
                                <span class="name">已安装应用</span>
                            </template>
                        </el-statistic>
                    </el-col>
                    <el-col :span="4">
                        <el-statistic :value="dockerNum" :value-style="numberStyle">
                            <template #title>
                                <span class="name">运行中容器</span>
                            </template>
                        </el-statistic>
                    </el-col>
                </el-row>
            </el-card>
            <el-card class="card">
                <template #header>状态</template>
                <SystemStatus />
            </el-card>
            <NetList />
        </el-main>
        <el-aside width="400px">
            <el-card>
                <template #header>
                    <span></span>
                    <span>系统信息</span>
                </template>
                <el-form v-if="systemInfo" :model="systemInfo" label-width="auto">
                    <el-form-item label="主机名称">{{ systemInfo.hostname }}</el-form-item>
                    <el-form-item label="发行版本">{{ systemInfo.os_release }}</el-form-item>
                    <el-form-item label="内核版本">{{ systemInfo.kernel_version }}</el-form-item>
                    <el-form-item label="系统类型">{{ systemInfo.os_type }}</el-form-item>
                    <el-form-item label="启动时间">{{ systemInfo.boot_time }}</el-form-item>
                    <el-form-item label="运行时间">{{ systemInfo.uptime }}</el-form-item>
                    <el-form-item label="内网地址">{{ internal }}</el-form-item>
                    <el-form-item label="外网地址">{{ internet }}</el-form-item>
                </el-form>
            </el-card>
        </el-aside>
    </el-container>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import SystemStatus from '@/components/monitor/Status.vue';
import NetList from '@/components/monitor/NetList.vue';

const systemInfo = ref(null);
const internet = ref('');
const internal = ref('');
const ftpUserNum = ref(0);
const dbNum = ref(0);
const dockerNum = ref(0);
const appNum = ref(0);
const crontabNum = ref(0);
const webNum = ref(0);
const numberStyle = ref({
    color: '#409EFF',
    fontSize: '24px'
});

const getSystemInfo = () => {
    api.get('/api/config/system').then(res => {
        systemInfo.value = res;
    })
}

const getIpAddress = () => {
    api.get('/api/config/ip').then(res => {
        internet.value = res.internet;
        internal.value = res.internal;
    })
}

const getFtpUserNum = () => {
    api.get('/api/ftp/list',{
        limit: 1
    }).then(res => {
        ftpUserNum.value = res.total;
    })
}

const getDbNum = () => {
    api.get('/api/db',{
        limit: 1
    }).then(res => {
        dbNum.value = res.total;
    })
}

const getDockerNum = () => {
    api.get('/api/docker/container').then(res => {
        dockerNum.value = res.filter(item => item.Running).length;
    })
}

const getAppNum = () => {
    api.get('/api/shop/install').then(res => {
        appNum.value = res.num;
    })
}

const getCrontabNum = () => {
    api.get('/api/crontab',{
        limit: 1
    }).then(res => {
        crontabNum.value = res.total;
    })
}

const getWebNum = () => {
    api.get('/api/web/list',{
        limit: 1
    }).then(res => {
        webNum.value = res.total;
    })
}

getSystemInfo();
getIpAddress();
getFtpUserNum();
getDbNum();
getAppNum();
getDockerNum();
getCrontabNum();
getWebNum();
</script>

<style lang="less" scoped>
.main{
    padding: 0 20px 0 0;

    .card{
        margin-bottom: 20px;

        .stat{
            text-align: center;

            .name{
                font-size: 16px;
            }
        }
    }
}
</style>