<template>
    <el-card>
        <template #header>
            <el-text>当前位置：</el-text>
            <el-breadcrumb separator=">">
                <el-breadcrumb-item 
                    v-for="(item, index) in breadcrumb" 
                    :key="'breadcrumb' + index" 
                    :to="{
                        path: '/file',
                        query: {
                            path: getQueryPath(index)
                        }
                    }"
                >{{ item }}</el-breadcrumb-item>
            </el-breadcrumb>
        </template>
        <el-table :data="fileList" v-loading="loading">
            <el-table-column type="selection" width="35" />
            <el-table-column label="名称">
                <template #header>
                    <el-button size="small" type="danger">删除</el-button>
                    <el-button size="small" type="primary" @click="folderVisible = true">创建文件夹</el-button>
                    <el-button size="small" type="success" :loading="uploadLoading" @click="showUpload">上传文件</el-button>
                    <el-button size="small" type="warning" @click="doPaste">粘贴</el-button>
                    <input type="file" ref="uploadRef" class="upload" multiple @change="uploadFile" />
                </template>
                <template #default="scope">
                    <el-icon v-if="scope.row.isDir" size="16" class="icon" color="#409EFF"><Folder /></el-icon>
                    <el-icon v-else size="16" class="icon" color="#E6A23C"><Document /></el-icon>
                    <el-link :type="scope.row.isDir ? 'primary' : 'warning'" @click="doFile(scope.row)">{{ scope.row.name }}</el-link>
                </template>
            </el-table-column>
            <el-table-column label="权限" prop="mode" width="180" />
            <el-table-column label="大小" prop="size" width="180" sortable>
                <template #default="scope">{{ formatBytes(scope.row.size) }}</template>
            </el-table-column>
            <el-table-column label="修改时间" prop="modTime" width="180" sortable />
            <el-table-column label="操作" width="260">
                <template #default="scope">
                    <el-button type="warning" link @click="rename(scope.row)">重命名</el-button>
                    <el-button type="primary" link @click="showMode(scope.row)">编辑权限</el-button>
                    <el-button type="danger" link @click="deleteFile(scope.row)">删除</el-button>
                    <el-dropdown class="dropdown">
                        <el-button link>
                            更多
                            <el-icon>
                                <ArrowDown />
                            </el-icon>
                        </el-button>
                        <template #dropdown>
                            <el-dropdown-menu>
                                <el-dropdown-item v-if="!scope.row.isDir" @click="showMove(scope.row)">移动</el-dropdown-item>
                                <el-dropdown-item @click="copyUrl(scope.row)">复制路径</el-dropdown-item>
                                <el-dropdown-item v-if="!scope.row.isDir" @click="storageUrl(scope.row)">复制文件</el-dropdown-item>
                                <el-dropdown-item @click="zip(scope.row)">压缩</el-dropdown-item>
                                <el-dropdown-item v-if="isZipPath(scope.row.name)" @click="unzip(scope.row)">解压缩</el-dropdown-item>
                            </el-dropdown-menu>
                        </template>
                    </el-dropdown>
                </template>
            </el-table-column>
        </el-table>
        <el-dialog v-model="folderVisible" :title="folderTitle" width="500">
            <span>文件夹名称：</span>
            <el-input v-model="folderName" placeholder="请输入文件夹名称" class="input" />
            <template #footer>
                <el-button @click="folderVisible = false">取消</el-button>
                <el-button type="primary" @click="createFolder">提交</el-button>
            </template>
        </el-dialog>
        <el-dialog v-model="modeVisible" title="修改权限" width="500">
            <span>权限格式：</span>
            <el-input v-model="mode" placeholder="请输入权限格式(如0755)" class="input" />
            <template #footer>
                <el-button @click="modeVisible = false">取消</el-button>
                <el-button type="primary" @click="changeMode">提交</el-button>
            </template>
        </el-dialog>
        <el-dialog v-model="moveVisible" title="移动文件" width="500">
            <span>要移动到的目录：</span>
            <el-input v-model="dstPath" placeholder="请输入要移动到的目录路径" class="input" />
            <template #footer>
                <el-button @click="moveVisible = false">取消</el-button>
                <el-button type="primary" @click="handleMove">提交</el-button>
            </template>
        </el-dialog>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { useRoute,useRouter } from 'vue-router';
import { Folder,Document,ArrowDown } from '@element-plus/icons-vue';
import { ElMessage,ElMessageBox } from 'element-plus';
import useClipboard from 'vue-clipboard3';

const { toClipboard } = useClipboard();
const route = useRoute();
const router = useRouter();
const breadcrumb = ref([]);
const dir = ref(route.query.path || '');
const fileList = ref([]);
const loading = ref(false);
const uploadRef = ref(null);
const uploadLoading = ref(false);
const folderVisible = ref(false);
const folderOldName = ref('');
const folderName = ref('');
const folderTitle = ref('新建文件夹');
const folderType = ref('add');
const modeVisible = ref(false);
const mode = ref('');
const modePath = ref('');
const moveVisible = ref(false);
const srcPath = ref('');
const dstPath = ref('');

const unzip = row => {
    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    if(queryPath == '/'){
        queryPath = '';
    }

    loading.value = true;
    api.post('/api/file/unzip',{
        src: queryPath + '/' + row.name,
        dst: queryPath 
    }).then(res => {
        ElMessage.success('解压缩成功');
        loading.value = false;
        getFileList();
    })
}

const zip = row => {
    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    if(queryPath == '/'){
        queryPath = '';
    }

    loading.value = true;
    api.post('/api/file/zip',{
        src: queryPath + '/' + row.name,
        dst: queryPath + '/' + row.name + '.zip'
    }).then(res => {
        ElMessage.success('压缩成功');
        loading.value = false;
        getFileList();
    })
}

function isZipPath(path) {
    if (typeof path!== 'string') {
        return false;
    }
    
    const ext = path.slice(path.lastIndexOf('.') + 1).toLowerCase();
    
    return ext === 'zip';
}

const handleMove = () => {
    api.put('/api/file/move',{
        src: srcPath.value,
        dst: dstPath.value
    }).then(res => {
        ElMessage.success('移动成功');
        moveVisible.value = false;
        getFileList();
    })
}

const showMove = row => {
    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    if(queryPath == '/'){
        queryPath = '';
    }

    srcPath.value = queryPath + '/' + row.name;
    dstPath.value = queryPath + '/' + row.name;
    moveVisible.value = true;
}

const doPaste = () => {
    const url = sessionStorage.getItem('filepath');
    const name = url.split('/').pop();
    
    if(!url || url == ''){
        ElMessage.error('请先复制文件');
        return;
    }

    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    if(queryPath == '/'){
        queryPath = '';
    }

    api.post('/api/file/copy',{
        src: url,
        dst: queryPath + '/' + name
    }).then(res => {
        ElMessage.success('粘贴成功');
        getFileList();
    })
}

const storageUrl = row => {
    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    if(queryPath == '/'){
        queryPath = '';
    }

    sessionStorage.setItem('filepath', queryPath + '/' + row.name);
    ElMessage.success('复制成功');
}

const copyUrl = row => {
    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    if(queryPath == '/'){
        queryPath = '';
    }

    doCopy(queryPath + '/' + row.name);
}

const doCopy = async (value) => {
    try {
        await toClipboard(value)
        
        ElMessage({
            type: 'success',
            message: '复制成功'
        });
    } catch (e) {
        ElMessage({
            type: 'error',
            message: '复制失败'
        });
    }
}

const deleteFile = row => {
    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    if(queryPath == '/'){
        queryPath = '';
    }
    
    ElMessageBox.confirm('确定删除此' + (row.isDir ? '目录' : '文件') + '？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/file',{
            path: queryPath + '/' + row.name
        }).then(res => {
            ElMessage.success('删除成功');
            getFileList();
        });
    });
}

const changeMode = () => {
    api.put('/api/file/chmod',{
        path: modePath.value,
        mode: mode.value
    }).then(res => {
        ElMessage.success('修改成功');
        modeVisible.value = false;
        getFileList();
    })
}

const showMode = row => {
    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    if(queryPath == '/'){
        queryPath = '';
    }

    modeVisible.value = true;
    mode.value = '';
    modePath.value = queryPath + '/' + row.name;
}

const rename = row => {
    folderVisible.value = true;
    folderTitle.value = ref('重命名文件夹');
    folderOldName.value = row.name;
    folderName.value = row.name;
    folderType.value = 'rename';
}

const createFolder = () => {
    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    if(queryPath == '/'){
        queryPath = '';
    }

    if(folderType.value == 'add'){
        api.post('/api/file/dir',{
            path: queryPath + '/' + folderName.value,
            mode: '0755'
        }).then(res => {
            ElMessage.success('创建成功');
            folderVisible.value = false;
            getFileList();
        })
    }else{
        api.put('/api/file',{
            path: queryPath + '/' + folderOldName.value,
            name: folderName.value
        }).then(res => {
            ElMessage.success('重命名成功');
            folderType.value = 'add';
            folderTitle.value = '新建文件夹';
            folderVisible.value = false;
            folderName.value = '';
            getFileList();
        })
    }
}

const uploadFile = event => {
    let queryPath = dir.value;
    let loading = [];

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }

    uploadLoading.value = true;
    
    for(let i = 0; i < event.target.files.length; i++) {
        const formData = new FormData();
        formData.append('file', event.target.files[i]);
        formData.append('path', queryPath);
        
        loading[i] = true;
        api.post('/api/file',formData).then(res => {
            loading[i] = false;
            getFileList();

            if(loading.filter(item => item).length == 0){
                uploadLoading.value = false;
            }
        })
    }
}

const showUpload = () => {
    uploadRef.value.click();
}

function isBlob(obj) {
    return obj instanceof Blob;
}

const doFile = row => {
    let queryPath = dir.value;

    if(queryPath == ''){
        queryPath = getQueryPath(breadcrumb.value.length - 1);
    }
    
    if(queryPath == '/'){
        queryPath = '';
    }
    
    if(row.isDir){
        router.push({
            path: '/file',
            query: {
                path: queryPath + '/' + row.name
            }
        })
    }else{
        api.get('/api/file/download',{
            path: queryPath + '/' + row.name
        }).then(res => {
            console.log(res);
            if(!isBlob(res)){
                res = new Blob([res], { type: 'application/octet-stream' });
            }
            
            const url = URL.createObjectURL(res);
            const a = document.createElement('a');
            
            a.href = url;
            a.download = row.name;
            document.body.appendChild(a);
            a.click();
            
            setTimeout(() => {
                document.body.removeChild(a);
                URL.revokeObjectURL(url);
            }, 100);
        })
    }
}

const formatBytes = (bytes, decimals = 2) => {
    if (bytes === 0) return '0 B';

    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];

    const i = Math.floor(Math.log(bytes) / Math.log(k));

    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
}

const getQueryPath = index => {
    return breadcrumb.value.filter((item,i) => i <= index).join('/').replace('//','/');
}

const getHomeRoot = () => {
    api.get('/api/file/root').then(res => {
        breadcrumb.value = [res.root];
        
        if(dir.value != '' && dir.value != '/'){
            breadcrumb.value = breadcrumb.value.concat(dir.value.split('/').filter(Boolean));
        }

        getFileList();
    })
}

const getFileList = () => {
    loading.value = true;

    if(dir.value == ''){
        dir.value = breadcrumb.value[0];
    }

    api.get('/api/file',{
        path: dir.value
    }).then(res => {
        let files = [];
        let dirs = [];

        res.map(item => {
            if(item.isDir){
                dirs.push(item);
            }else{
                files.push(item);
            }
        })
        
        fileList.value = dirs.concat(files);
        loading.value = false;
    })
}

getHomeRoot();
</script>

<style scoped>
:deep(.el-breadcrumb){
    width: 70%;
    display: inline-block;
}
.icon{
    vertical-align: middle;
    margin-right: 5px;
}
.dropdown{
    vertical-align: middle;
    margin-left: 15px;
}
.upload{
    display: none;
}
.input{
    width: 300px;
}
</style>