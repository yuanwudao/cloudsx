<template>
    <el-container class="container">
        <el-aside :width="isCollapse ? '64px' : '217px'" class="side">
            <div class="ip-fixed">
                <div class="ipm" v-if="isCollapse">
                    <el-icon size="18"><Platform /></el-icon>
                </div>
                <div class="ip" v-else>
                    <p>
                        <el-icon size="14" class="endpoint"><Platform /></el-icon>
                        <span class="ip-text">{{ internet }}</span>
                        <el-tag type="success" size="small" class="tag" effect="plain" color="#1C2B36">公网</el-tag>
                    </p>
                    <p>
                        <el-icon size="14" class="endpoint"><Platform /></el-icon>
                        <span class="ip-text">{{ internal }}</span>
                        <el-tag type="warning" size="small" class="tag" effect="plain" color="#1C2B36">内网</el-tag>
                    </p>
                </div>
            </div>
            <el-menu 
                :default-active="defaultActive" 
                background-color="#1C2B36" 
                text-color="#fff" 
                active-text-color="#ffd04b" 
                :router="true" 
                :collapse="isCollapse" 
                unique-opened 
                :collapse-transition="false"
            >
                <el-menu-item index="/">
                    <el-icon><Odometer /></el-icon>
                    <span>概览</span>
                </el-menu-item>
                <el-menu-item index="/web">
                    <el-icon><Monitor /></el-icon>
                    <span>网站</span>
                </el-menu-item>
                <el-menu-item index="/ftp">
                    <el-icon><Switch /></el-icon>
                    <span>FTP</span>
                </el-menu-item>
                <el-menu-item index="/database">
                    <el-icon><Coin /></el-icon>
                    <span>数据库</span>
                </el-menu-item>
                <el-menu-item index="/software">
                    <el-icon><Goods /></el-icon>
                    <span>软件</span>
                </el-menu-item>
                <el-menu-item index="/docker">
                    <el-icon><Cpu /></el-icon>
                    <span>容器</span>
                </el-menu-item>
                <el-menu-item index="/monitor">
                    <el-icon><DataAnalysis /></el-icon>
                    <span>监控</span>
                </el-menu-item>
                <el-menu-item index="/security">
                    <el-icon><Lock /></el-icon>
                    <span>安全组</span>
                </el-menu-item>
                <el-menu-item index="/file">
                    <el-icon><Folder /></el-icon>
                    <span>文件</span>
                </el-menu-item>
                <el-menu-item index="/log">
                    <el-icon><Document /></el-icon>
                    <span>日志</span>
                </el-menu-item>
                <el-menu-item index="/account">
                    <el-icon><User /></el-icon>
                    <span>账户</span>
                </el-menu-item>
                <el-menu-item index="/terminal">
                    <el-icon><Notification /></el-icon>
                    <span>终端</span>
                </el-menu-item>
                <el-menu-item index="/crontab">
                    <el-icon><AlarmClock /></el-icon>
                    <span>计划任务</span>
                </el-menu-item>
                <el-menu-item index="/plugin">
                    <el-icon><Grid /></el-icon>
                    <span>插件</span>
                </el-menu-item>
                <el-menu-item index="/config">
                    <el-icon><Setting /></el-icon>
                    <span>设置</span>
                </el-menu-item>
            </el-menu>
        </el-aside>
        <el-container>
            <el-header class="header">
                <el-row>
                    <el-col :span="12">
                        <div class="grid-left">
                            <el-icon v-if="isCollapse" size="30" color="#909399" class="side-button" @click="isCollapse = false"><Expand /></el-icon>
                            <el-icon v-else size="30" color="#909399" class="side-button" @click="isCollapse = true"><Fold /></el-icon>
                            <span>{{ pageName }}</span>
                        </div>
                    </el-col>
                    <el-col :span="12">
                        <div class="grid-right">
                            <img :src="avatar" />
                            <span>{{ username }}</span>
                            <el-icon size="18" color="#909399" title="退出登录" class="logout" @click="logout"><SwitchButton /></el-icon>
                        </div>
                    </el-col>
                </el-row>
            </el-header>
            <el-main>
                <router-view :key="route.fullPath"></router-view>
            </el-main>
        </el-container>
    </el-container>
</template>

<script setup>
import { ref,watch } from 'vue';
import api from '@/utils/api.js';
import { useRoute,useRouter } from 'vue-router';
import avatar from '@/assets/images/avatar.png';
import {
    Platform,
    Expand,
    Fold,
    Monitor,
    Setting,
    User,
    Cpu,
    AlarmClock,
    Folder,
    Switch,
    Lock,
    Notification,
    Document,
    DataAnalysis,
    Odometer,
    Grid,
    Goods,
    Coin,
    SwitchButton
} from '@element-plus/icons-vue';

const router = useRouter();
const route = useRoute();
const isCollapse = ref(false);
const internet = ref('');
const internal = ref('');
const defaultActive = ref(route.path);
const pageName = ref(route.meta.title || 'CloudsX');
const username = ref('');

const getIpAddress = () => {
    api.get('/api/config/ip').then(res => {
        internet.value = res.internet;
        internal.value = res.internal;
    })
}

const logout = () => {
    api.post('/api/user/logout');
    document.cookie = 'Authorization=; expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/';
    document.cookie = 'RefreshToken=; expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/';
    router.push('/login');
}

const getCurrentUser = () => {
    api.get('/api/user').then(res => {
        username.value = res.name;
    })
}

getIpAddress();
getCurrentUser();
watch(() => route.path,value => {
    pageName.value = route.meta.title || 'CloudsX';
    defaultActive.value = value;
});
</script>

<style lang="less" scoped>
.container{
    height: 100vh;

    .side{
        background:#1C2B36;
        display: flex;
        flex-direction: column;
        overflow: hidden;

        :deep(.el-menu){
            border-right: 0;
            flex: 1;
            overflow-y: auto;
            scrollbar-width: thin;
            scrollbar-color: rgba(241,241,241,0.3) #1C2B36;
        }

        :deep(.el-menu-item){
            height: 52px;
            line-height: 52px;
        }

        .ip-fixed{
            flex-shrink: 0;
        }

        .ip{
            color: #999;
            padding: 8px 10px;
            border-bottom: 1px solid #585b67;
            font-size: 13px;

            p{
                display: flex;
                align-items: center;
                height: 22px;
                line-height: 22px;
            }

            .endpoint{
                flex-shrink: 0;
                margin-right: 6px;
            }

            .ip-text{
                flex: 1;
                overflow: hidden;
                text-overflow: ellipsis;
                white-space: nowrap;
            }

            .tag{
                flex-shrink: 0;
                margin-left: 6px;
                font-size: 10px;
            }
        }

        .ipm{
            height: 50px;
            border-bottom: 1px solid #585b67;
            line-height: 50px;
            color: #999;
            text-align: center;
        }
    }

    .side :deep(.el-menu::-webkit-scrollbar) {
        width: 6px;
    }

    .side :deep(.el-menu::-webkit-scrollbar-track) {
        background: transparent;
    }

    .side :deep(.el-menu::-webkit-scrollbar-thumb) {
        background: rgba(255,255,255,0.15);
        border-radius: 3px;
    }

    .side :deep(.el-menu::-webkit-scrollbar-thumb:hover) {
        background: rgba(255,255,255,0.3);
    }

    .header{
        background:#fff;

        .grid-left{
            height:60px;
            line-height:60px;

            span{
                font-size:16px;
                margin-left:10px;
                vertical-align: 15%;
                color: #303133;
            }

            .side-button{
                cursor: pointer;
            }

            .side-button:hover{
                color:#409EFF;
            }
        }

        .grid-right{
            height:60px;
            line-height:70px;
            text-align:right;

            img{
                width:30px;
                height:30px;
                vertical-align: -10%;
                border-radius: 50%;
            }

            span{
                font-size:14px;
                color:#666;
                margin-left:5px;
                vertical-align: 5%;
            }

            .logout{
                font-size:18px;
                cursor: pointer;
                margin-left:10px;
            }

            .logout:hover{
                color: #409EFF;
            }
        }
    }
}
</style>