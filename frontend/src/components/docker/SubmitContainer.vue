<template>
    <el-dialog v-model="dialogVisible" title="创建容器" width="600">
        <el-form :model="form" label-width="auto">
            <el-form-item label="名称" required>
                <el-input v-model="form.name" placeholder="请输入名称" class="short" />
            </el-form-item>
            <el-form-item label="镜像" required>
                <el-select v-model="imageSelected" placeholder="请选择镜像" class="long">
                    <el-option v-for="item in imageList" :key="'image' + item.ID" :label="item.RepoTags[0]" :value="item.ID" />
                </el-select>
            </el-form-item>
            <el-form-item label="启动参数">
                <p class="box" v-for="(item,index) in form.env" :key="'env' + index">
                    <el-input size="small" v-model="item.value" class="input" />
                    <el-icon size="16" class="delete" @click="delEnv(index)"><Delete /></el-icon>
                </p>
                <p><el-button link type="primary" :icon="Plus" @click="addEnv">新增参数</el-button></p>
            </el-form-item>
            <el-form-item label="端口映射">
                <p><el-button link type="primary" :icon="Plus">新增端口映射</el-button></p>
            </el-form-item>
            <el-form-item label="挂载映射">
                <p><el-button link type="primary" :icon="Plus">新增挂载映射</el-button></p>
            </el-form-item>
            <el-form-item label="网络配置">
                <p><el-button link type="primary" :icon="Plus">新增网络配置</el-button></p>
            </el-form-item>
        </el-form>
        <template #footer>
            <el-button @click="dialogVisible = false">取消</el-button>
            <el-button type="primary" :loading="loading" @click="handleSubmit">提交</el-button>
        </template>
    </el-dialog>
</template>

<script setup>
import { ref,computed } from 'vue';
import api from '@/utils/api.js';
import { Plus,Delete } from '@element-plus/icons-vue';

const emit = defineEmits(['update:modelValue']);
const props = defineProps({
    modelValue: {
        type: Boolean,
        default: false
    },
    image: {
        type: String,
        default: ''
    }
});

const imageSelected = ref(props.image);
const loading = ref(false);
const imageList = ref([]);
const form = ref({
    image: '',
    name: '',
    env: [],
    portMappings: {},
    mounts: {},
    networks: []
});

const dialogVisible = computed({
    get() {
        return props.modelValue;
    },
    set(value) {
        emit('update:modelValue', value);
    }
});

const delEnv = index => {
    form.value.env.splice(index, 1);
}

const addEnv = () => {
    form.value.env.push({
        value: ''
    });
}

const handleSubmit = () => {

}

const getImageList = () => {
    api.get('/api/docker/image').then(res => {
        imageList.value = res;
    })
}

getImageList();
</script>

<style scoped>
.short{
    width: 300px;
}
.long{
    width: 400px;
}
.input{
    width: 300px;
}
.box{
    width: 100%;
}
.delete{
    vertical-align: middle;
    margin-left: 5px;
    cursor: pointer;
}
.delete:hover{
    color: #F56C6C;
}
</style>