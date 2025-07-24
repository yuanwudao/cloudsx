<template>
    <el-card>
        <el-tabs v-model="tab" type="card" @tab-change="doSearch">
            <el-tab-pane v-for="item in tabList" :key="'tab' + item.id" :label="item.name" :name="item.id"></el-tab-pane>
        </el-tabs>
        <div>
            <el-card v-for="item in tableData" :key="'sku' + item.id" class="card" @click="showApp(item.id)">
                <div class="box">
                    <div class="left">
                        <img :src="item.image"></img>
                    </div>
                    <div class="right">
                        <div class="title">
                            <span>{{ item.name }}</span>
                            <el-button class="button" v-if="item.install" type="danger" size="small" round plain>卸载</el-button>
                            <el-button class="button" v-else type="success" size="small" round plain>安装</el-button>
                        </div>
                        <div class="desc">{{ item.des }}</div>
                    </div>
                </div>
            </el-card>
        </div>
        <div class="pagination">
            <el-pagination 
                background 
                layout="prev, pager, next" 
                :total="total" 
                :page-size="limit" 
                :current-page="page" 
                :hide-on-single-page="true"
                @current-change="handleCurrentChange" 
            />
        </div>
        <el-drawer v-if="appInfo" v-model="drawer" :title="appInfo.name" direction="rtl" size="50%">
            <div class="box">
                <div class="left">
                    <img :src="appInfo.image"></img>
                </div>
                <div class="right">
                    <div class="title">
                        <span>{{ appInfo.name }}</span>
                        <el-button class="button" v-if="appInfo.install" type="danger" size="small" round plain>卸载</el-button>
                        <el-button class="button" v-else type="success" size="small" round plain>安装</el-button>
                    </div>
                    <div class="desc">{{ appInfo.des }}</div>
                </div>
            </div>
            <div class="content" v-html="appInfo.content"></div>
        </el-drawer>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';

const tab = ref('');
const tabList = ref([]);
const tableData = ref([]);
const total = ref(0);
const page = ref(1);
const limit = ref(30);
const drawer = ref(false);
const appInfo = ref(null);

const showApp = id => {
    api.get('/api/shop/info/' + id).then(res => {
        appInfo.value = res;
        drawer.value = true;
    })
}

const handleCurrentChange = value => {
    page.value = value;
    getSkuList();
}

const doSearch = () => {
    page.value = 1;
    getSkuList();
}

const getSkuList = () => {
    api.get('/api/shop/goods',{
        offset: (page.value - 1) * limit.value,
        limit: limit.value,
        id: tab.value
    }).then(res => {
        tableData.value = res.list;
        total.value = res.total;
    })
}

const getTabList = () => {
    api.get('/api/shop/list').then(res => {
        res.reverse();
        tabList.value = res;
        tab.value = res[0].id;
        getSkuList();
    })
}

getTabList();
</script>

<style lang="less" scoped>
.pagination{
    display: flex;
    justify-content: center;
    margin:30px 0;
}
.card{
    width: 18%;
    margin-right: 1%;
    margin-bottom: 15px;
    display: inline-block;
}
.box{
    display: flex;

    .left{
        margin-right: 10px;
        height: 60px;
        line-height: 60px;
        width: 60px;
        
        img{
            width: 60px;
        }
    }

    .right{
        flex: 1;

        .title{
            line-height: 20px;
            position: relative;

            .button{
                position: absolute;
                right: 0;
                top: 0;
            }
        }
        
        .desc{
            font-size: 12px;
            color: #999;
            margin-top: 10px;
        }
    }
}
.content{
    font-size: 14px;
    line-height: 20px;
    color: #333;
    padding: 30px 0;

    img{
        max-width: 100%;
    }
}
</style>