<template>
    <el-card>
        <el-tabs v-model="tab" type="card" @tab-change="doSearch">
            <el-tab-pane v-for="item in tabList" :key="'tab' + item.id" :label="item.name" :name="item.id"></el-tab-pane>
        </el-tabs>
        <div>
            <el-card v-for="item in tableData" :key="'sku' + item.id" class="card">
                <div class="box">
                    <div class="left">
                        <img :src="item.image"></img>
                    </div>
                    <div class="right">
                        <div class="title">
                            <span>{{ item.name }}</span>
                            <el-button type="success" size="small" round plain>安装</el-button>
                            <el-button type="danger" size="small" round plain>卸载</el-button>
                        </div>
                        <div class="desc">2342434423</div>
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
                @current-change="handleCurrentChange" 
            />
        </div>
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
    
    .box{
        display: flex;

        .left{
            margin-right: 10px;
            height: 60px;
            line-height: 60px;
            
            img{
                width: 60px;
            }
        }

        .right{
            .title{
                line-height: 20px;
            }
            
            .desc{
                font-size: 12px;
                color: #999;
                margin-top: 10px;
            }
        }
    }
}
</style>