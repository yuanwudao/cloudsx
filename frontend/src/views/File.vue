<template>
    <el-card>
        <template #header>
            <div class="header-row">
                <div class="header-left">
                    <el-button size="small" :disabled="historyIndex <= 0" @click="goBack">
                        <el-icon><ArrowLeft /></el-icon>
                    </el-button>
                    <el-button size="small" :disabled="historyIndex >= historyStack.length - 1" @click="goForward">
                        <el-icon><ArrowRight /></el-icon>
                    </el-button>
                    <el-text>当前位置：</el-text>
                    <el-breadcrumb separator=">">
                        <el-breadcrumb-item
                            v-for="(item, index) in breadcrumb"
                            :key="'bc' + index"
                            :to="{ path: '/file', query: { path: getQueryPath(index) } }"
                        >{{ item }}</el-breadcrumb-item>
                    </el-breadcrumb>
                </div>
                <div class="header-right">
                    <el-select v-if="drives.length > 1" v-model="currentDrive" size="small" style="width:120px" @change="switchDrive">
                        <el-option v-for="d in drives" :key="d.path" :label="d.path" :value="d.path" />
                    </el-select>
                    <el-popover placement="bottom" :width="280" trigger="click">
                        <template #reference>
                            <el-button size="small">磁盘信息</el-button>
                        </template>
                        <div v-if="diskInfo">
                            <p>总容量：{{ formatBytes(diskInfo.total) }}</p>
                            <p>已使用：{{ formatBytes(diskInfo.used) }} ({{ diskInfo.usedPercent.toFixed(1) }}%)</p>
                            <p>可 用：{{ formatBytes(diskInfo.free) }}</p>
                            <el-progress :percentage="diskInfo.usedPercent" :color="diskInfo.usedPercent > 90 ? '#F56C6C' : '#409EFF'" />
                        </div>
                    </el-popover>
                </div>
            </div>
        </template>

        <!-- 工具栏 -->
        <div class="toolbar">
            <el-button size="small" type="danger" :disabled="selectedRows.length === 0" @click="batchDelete">删除选中</el-button>
            <el-button size="small" type="primary" @click="showCreateDialog('add')">新建文件夹</el-button>
            <el-button size="small" type="primary" @click="showCreateFileDialog">新建文件</el-button>
            <el-button size="small" type="success" :loading="uploadLoading" @click="showUpload" title="单文件最大 100MB">上传文件</el-button>
            <el-button size="small" type="success" @click="showUploadFolder">上传文件夹</el-button>
            <el-button size="small" type="warning" :disabled="!clipboardPath" @click="doPaste">粘贴</el-button>
            <el-button size="small" type="info" :disabled="selectedRows.length === 0" @click="showBatchRenameDialog">批量重命名</el-button>
            <el-input
                v-model="searchPattern"
                size="small"
                placeholder="搜索文件名"
                style="width:200px; margin-left: 12px"
                clearable
                @clear="clearSearch"
                @keyup.enter="doSearch"
            >
                <template #append>
                    <el-button @click="doSearch" :loading="searchLoading">搜索</el-button>
                </template>
            </el-input>
            <input type="file" ref="uploadRef" class="upload" multiple @change="uploadFile" />
            <input type="file" ref="uploadFolderRef" class="upload" webkitdirectory @change="uploadFolder" />
        </div>

        <!-- 搜索结果 -->
        <el-alert v-if="searchResults !== null" :title="`搜索结果：${searchResults.length} 个匹配`" type="info" show-icon closable @close="clearSearch" style="margin-bottom:12px" />

        <!-- 文件表格 -->
        <el-table
            ref="tableRef"
            :data="paginatedList"
            v-loading="loading"
            @selection-change="handleSelectionChange"
            tabindex="0"
            row-key="_uid"
            highlight-current-row
        >
            <el-table-column type="selection" width="35" />
            <el-table-column label="名称" min-width="240">
                <template #default="scope">
                    <el-icon v-if="scope.row.isDir" size="16" class="icon" color="#409EFF"><Folder /></el-icon>
                    <component v-else :is="getFileIcon(scope.row.name)" size="16" class="icon" :style="{ color: getFileIconColor(scope.row.name) }" />
                    <el-link :type="scope.row.isDir ? 'primary' : 'warning'" @click="doFile(scope.row)">{{ scope.row.name }}</el-link>
                </template>
            </el-table-column>
            <el-table-column v-if="!isWindows" label="权限" prop="mode" width="140" />
            <el-table-column label="大小" prop="size" width="120" sortable>
                <template #default="scope">
                    <span v-if="scope.row.isDir" class="dir-size" @click.stop="calcSize(scope.row)">
                        {{ scope.row._sizeLabel || '--' }}
                    </span>
                    <span v-else>{{ formatBytes(scope.row.size) }}</span>
                </template>
            </el-table-column>
            <el-table-column label="修改时间" prop="modTime" width="170" sortable />
            <el-table-column label="操作" width="340">
                <template #default="scope">
                    <el-button type="warning" link @click="showCreateDialog('rename', scope.row)">重命名</el-button>
                    <el-button v-if="!isWindows" type="primary" link @click="showMode(scope.row)">权限</el-button>
                    <el-button type="danger" link @click="deleteFile(scope.row)">删除</el-button>
                    <el-dropdown class="dropdown">
                        <el-button link>更多<el-icon><ArrowDown /></el-icon></el-button>
                        <template #dropdown>
                            <el-dropdown-menu>
                                <el-dropdown-item @click="showMoveDialog(scope.row)">移动</el-dropdown-item>
                                <el-dropdown-item @click="copyUrl(scope.row)">复制路径</el-dropdown-item>
                                <el-dropdown-item @click="storageUrl(scope.row)">复制文件</el-dropdown-item>
                                <el-dropdown-item @click="downloadAsZip(scope.row)">下载为ZIP</el-dropdown-item>
                                <el-dropdown-item @click="showZipDialog(scope.row)">压缩</el-dropdown-item>
                                <el-dropdown-item v-if="isArchivePath(scope.row.name)" @click="unzip(scope.row)">解压缩</el-dropdown-item>
                                <el-dropdown-item v-if="!scope.row.isDir && isTextFile(scope.row.name)" @click="openEditor(scope.row)">编辑</el-dropdown-item>
                                <el-dropdown-item v-if="!scope.row.isDir && isPreviewable(scope.row.name)" @click="previewFile(scope.row)">预览</el-dropdown-item>
                                <el-dropdown-item v-if="!scope.row.isDir" @click="showHashDialog(scope.row)">校验</el-dropdown-item>
                            </el-dropdown-menu>
                        </template>
                    </el-dropdown>
                </template>
            </el-table-column>
        </el-table>

        <!-- 分页 -->
        <div v-if="displayList.length > pageSize" class="pagination-row">
            <el-pagination
                small
                layout="prev, pager, next"
                :total="displayList.length"
                :page-size="pageSize"
                v-model:current-page="currentPage"
            />
        </div>

        <!-- 新建/重命名对话框 -->
        <el-dialog v-model="folderVisible" :title="folderTitle" width="500">
            <el-input v-model="folderName" :placeholder="folderType === 'add' ? '请输入文件夹名称' : '请输入新名称'" class="input" @keyup.enter="submitFolder" />
            <template #footer>
                <el-button @click="folderVisible = false">取消</el-button>
                <el-button type="primary" @click="submitFolder">提交</el-button>
            </template>
        </el-dialog>

        <!-- 新建文件对话框 -->
        <el-dialog v-model="createFileVisible" title="新建文件" width="500">
            <el-input v-model="createFileName" placeholder="请输入文件名" class="input" @keyup.enter="submitCreateFile" />
            <template #footer>
                <el-button @click="createFileVisible = false">取消</el-button>
                <el-button type="primary" @click="submitCreateFile">创建</el-button>
            </template>
        </el-dialog>

        <!-- 修改权限对话框 -->
        <el-dialog v-model="modeVisible" title="修改权限" width="500">
            <el-input v-model="mode" placeholder="请输入权限格式(如0755)" class="input" @keyup.enter="changeMode" />
            <template #footer>
                <el-button @click="modeVisible = false">取消</el-button>
                <el-button type="primary" @click="changeMode">提交</el-button>
            </template>
        </el-dialog>

        <!-- 移动对话框 -->
        <el-dialog v-model="moveVisible" title="移动" width="500">
            <el-input v-model="dstPath" placeholder="请输入目标目录路径" class="input" @keyup.enter="handleMove" />
            <div style="margin-top:8px"><el-checkbox v-model="moveOverwrite">覆盖已存在的文件</el-checkbox></div>
            <template #footer>
                <el-button @click="moveVisible = false">取消</el-button>
                <el-button type="primary" @click="handleMove">提交</el-button>
            </template>
        </el-dialog>

        <!-- 压缩对话框 -->
        <el-dialog v-model="zipVisible" title="压缩" width="500">
            <div>源：{{ zipSrcName }}</div>
            <el-input v-model="zipDstPath" placeholder="压缩文件保存路径" class="input" style="margin-top:12px" @keyup.enter="handleZip" />
            <template #footer>
                <el-button @click="zipVisible = false">取消</el-button>
                <el-button type="primary" @click="handleZip">压缩</el-button>
            </template>
        </el-dialog>

        <!-- 文件编辑器对话框 -->
        <el-dialog v-model="editorVisible" :title="'编辑 - ' + editorFileName" width="800" top="5vh" destroy-on-close :before-close="handleEditorClose">
            <el-input v-model="editorContent" type="textarea" :rows="24" :loading="editorLoading" />
            <template #footer>
                <el-button @click="cancelEditor">取消</el-button>
                <el-button type="primary" :loading="editorSaving" @click="saveEditor">保存</el-button>
            </template>
        </el-dialog>

        <!-- 文件预览对话框 -->
        <el-dialog v-model="previewVisible" :title="'预览 - ' + previewFileName" width="800" top="5vh" destroy-on-close>
            <div v-if="previewLoading" style="text-align:center;padding:40px">
                <el-icon class="is-loading" :size="32"><Loading /></el-icon>
            </div>
            <div v-show="!previewLoading" style="text-align:center">
                <el-image
                    v-if="previewType === 'image'"
                    :src="previewUrl"
                    fit="contain"
                    style="max-height:70vh;max-width:100%"
                    :preview-src-list="[previewUrl]"
                    @load="previewLoading = false"
                    @error="previewLoading = false"
                />
                <video v-else-if="previewType === 'video'" :src="previewUrl" controls style="max-width:100%;max-height:70vh" @loadeddata="previewLoading = false" @error="previewLoading = false" />
                <iframe v-else-if="previewType === 'pdf'" :src="previewUrl" style="width:100%;height:70vh;border:none" @load="previewLoading = false" />
                <audio v-else-if="previewType === 'audio'" :src="previewUrl" controls style="width:100%" @canplay="previewLoading = false" @error="previewLoading = false" />
            </div>
        </el-dialog>

        <!-- 上传进度对话框 -->
        <el-dialog v-model="uploadProgressDialogVisible" title="上传进度" width="500" :close-on-click-modal="false" :close-on-press-escape="false" :show-close="uploadAllDone">
            <div v-for="(item, idx) in uploadProgressList" :key="idx" style="margin-bottom:12px">
                <div style="display:flex;justify-content:space-between;margin-bottom:4px">
                    <span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:350px">{{ item.name }}</span>
                    <span :style="{ color: item.status === 'done' ? '#67C23A' : item.status === 'error' ? '#F56C6C' : '' }">{{ item.status === 'done' ? '完成' : item.status === 'error' ? '失败' : item.percent + '%' }}</span>
                </div>
                <el-progress :percentage="item.percent" :status="item.status === 'done' ? 'success' : item.status === 'error' ? 'exception' : ''" />
            </div>
            <template #footer v-if="uploadAllDone">
                <el-button type="primary" @click="closeUploadProgress">关闭</el-button>
            </template>
        </el-dialog>

        <!-- 哈希校验对话框 -->
        <el-dialog v-model="hashVisible" title="文件校验" width="500">
            <el-form label-width="80px">
                <el-form-item label="文件">
                    <span>{{ hashFileName }}</span>
                </el-form-item>
                <el-form-item label="算法">
                    <el-select v-model="hashAlgo" style="width:200px" @change="computeHash">
                        <el-option label="SHA256" value="sha256" />
                        <el-option label="MD5" value="md5" />
                    </el-select>
                </el-form-item>
                <el-form-item label="哈希值">
                    <el-input v-model="hashValue" readonly>
                        <template #append>
                            <el-button @click="copyHash">复制</el-button>
                        </template>
                    </el-input>
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="hashVisible = false">关闭</el-button>
            </template>
        </el-dialog>

        <!-- 批量重命名对话框 -->
        <el-dialog v-model="batchRenameVisible" title="批量重命名" width="600">
            <el-form label-width="80px">
                <el-form-item label="查找">
                    <el-input v-model="batchFind" placeholder="要替换的文本" @input="previewBatchRename" />
                </el-form-item>
                <el-form-item label="替换为">
                    <el-input v-model="batchReplace" placeholder="替换后的文本" @input="previewBatchRename" />
                </el-form-item>
            </el-form>
            <el-alert v-if="batchHasPathSeparator" title="替换结果包含路径分隔符，将跳过这些文件" type="warning" show-icon style="margin-bottom:8px" />
            <el-alert v-if="batchHasCollisions" title="存在重名冲突，冲突项将被跳过" type="warning" show-icon style="margin-bottom:8px" />
            <el-table :data="batchPreviewList" max-height="300" style="margin-top:12px">
                <el-table-column prop="original" label="原文件名" />
                <el-table-column prop="renamed" label="新文件名">
                    <template #default="scope">
                        <span :style="{ color: scope.row.renamed !== scope.row.original ? '#409EFF' : '', textDecoration: scope.row._skip ? 'line-through' : 'none', opacity: scope.row._skip ? 0.5 : 1 }">{{ scope.row.renamed }}</span>
                    </template>
                </el-table-column>
            </el-table>
            <template #footer>
                <el-button @click="batchRenameVisible = false">取消</el-button>
                <el-button type="primary" :disabled="!batchPreviewList.some(r => r.renamed !== r.original && !r._skip)" @click="submitBatchRename">执行</el-button>
            </template>
        </el-dialog>

        <!-- 覆盖确认对话框 -->
        <el-dialog v-model="overwriteVisible" title="文件已存在" width="500">
            <p>以下文件已存在，是否覆盖？</p>
            <ul style="margin-top:8px;max-height:200px;overflow:auto">
                <li v-for="name in overwriteFiles" :key="name">{{ name }}</li>
            </ul>
            <template #footer>
                <el-button @click="cancelOverwrite">跳过</el-button>
                <el-button type="primary" @click="confirmOverwrite">覆盖</el-button>
            </template>
        </el-dialog>
    </el-card>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue';
import api from '@/utils/api.js';
import axios from 'axios';
import { useRoute, useRouter } from 'vue-router';
import { Folder, Document, ArrowDown, ArrowLeft, ArrowRight, Loading,
    Picture, VideoPlay, Headset, DocumentCopy, Setting, Tickets, Download } from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import useClipboard from 'vue-clipboard3';

const { toClipboard } = useClipboard();
const route = useRoute();
const router = useRouter();

// 基础状态
const breadcrumb = ref([]);
const dir = ref(route.query.path || '');
const fileList = ref([]);
const loading = ref(false);
const uploadRef = ref(null);
const isWindows = ref(false);
const uploadFolderRef = ref(null);
const uploadLoading = ref(false);
const selectedRows = ref([]);
const tableRef = ref(null);
let uidCounter = 0;
let initialized = false;

// 导航历史
const historyStack = ref([]);
const historyIndex = ref(-1);

// 分页
const currentPage = ref(1);
const pageSize = 200;

// 磁盘
const drives = ref([]);
const currentDrive = ref('');
const diskInfo = ref(null);

// 新建/重命名
const folderVisible = ref(false);
const folderOldName = ref('');
const folderName = ref('');
const folderTitle = ref('新建文件夹');
const folderType = ref('add');
const folderRenamePath = ref('');

// 新建文件
const createFileVisible = ref(false);
const createFileName = ref('');

// 权限
const modeVisible = ref(false);
const mode = ref('');
const modePath = ref('');

// 移动
const moveVisible = ref(false);
const srcPath = ref('');
const dstPath = ref('');
const moveOverwrite = ref(false);

// 压缩
const zipVisible = ref(false);
const zipSrcPath = ref('');
const zipSrcName = ref('');
const zipDstPath = ref('');

// 编辑器
const editorVisible = ref(false);
const editorFileName = ref('');
const editorFilePath = ref('');
const editorContent = ref('');
const editorOriginalContent = ref('');
const editorLoading = ref(false);
const editorSaving = ref(false);

// 搜索
const searchPattern = ref('');
const searchLoading = ref(false);
const searchResults = ref(null);

// 剪贴板
const clipboardPath = ref(sessionStorage.getItem('filepath') || '');

// 预览
const previewVisible = ref(false);
const previewLoading = ref(false);
const previewFileName = ref('');
const previewUrl = ref('');
const previewType = ref('');

// 上传进度
const uploadProgressDialogVisible = ref(false);
const uploadProgressList = ref([]);
const uploadAllDone = ref(false);

// 哈希
const hashVisible = ref(false);
const hashFileName = ref('');
const hashFilePath = ref('');
const hashAlgo = ref('sha256');
const hashValue = ref('');

// 批量重命名
const batchRenameVisible = ref(false);
const batchFind = ref('');
const batchReplace = ref('');
const batchPreviewList = ref([]);

// 覆盖确认
const overwriteVisible = ref(false);
const overwriteFiles = ref([]);
let pendingOverwriteCallback = null;

// 展示列表：正常列表 or 搜索结果
const displayList = computed(() => {
    if (searchResults.value !== null) return searchResults.value;
    return fileList.value;
});

const paginatedList = computed(() => {
    const list = displayList.value;
    if (list.length <= pageSize) return list;
    const start = (currentPage.value - 1) * pageSize;
    return list.slice(start, start + pageSize);
});

const batchHasPathSeparator = computed(() => {
    return batchPreviewList.value.some(r => /[\/\\]/.test(r.renamed));
});

const batchHasCollisions = computed(() => {
    return batchPreviewList.value.some(r => r._skip && !/[\/\\]/.test(r.renamed));
});

// ========== 工具函数 ==========

const normalizePath = (p) => (p || '').replace(/\\/g, '/');

const getFileIcon = (name) => {
    if (!name || typeof name !== 'string') return Document;
    const dotIndex = name.lastIndexOf('.');
    const ext = dotIndex >= 0 ? name.slice(dotIndex + 1).toLowerCase() : name.toLowerCase();
    const iconMap = {
        jpg: Picture, jpeg: Picture, png: Picture, gif: Picture, bmp: Picture, svg: Picture, webp: Picture, ico: Picture,
        mp4: VideoPlay, avi: VideoPlay, mkv: VideoPlay, mov: VideoPlay, wmv: VideoPlay, flv: VideoPlay, webm: VideoPlay,
        mp3: Headset, wav: Headset, flac: Headset, aac: Headset, ogg: Headset,
        pdf: Tickets,
        zip: Download, rar: Download, '7z': Download, tar: Download, gz: Download,
        js: DocumentCopy, ts: DocumentCopy, vue: DocumentCopy, jsx: DocumentCopy, tsx: DocumentCopy,
        css: Setting, scss: Setting, less: Setting,
        go: DocumentCopy, py: DocumentCopy, java: DocumentCopy, rs: DocumentCopy, rb: DocumentCopy, php: DocumentCopy,
        sql: Tickets, sh: DocumentCopy, bash: DocumentCopy,
        dockerfile: DocumentCopy, makefile: DocumentCopy,
        html: DocumentCopy, htm: DocumentCopy, json: DocumentCopy, xml: DocumentCopy,
        md: DocumentCopy, txt: Document,
    };
    return iconMap[ext] || Document;
};

const getFileIconColor = (name) => {
    if (!name || typeof name !== 'string') return '#E6A23C';
    const dotIndex = name.lastIndexOf('.');
    const ext = dotIndex >= 0 ? name.slice(dotIndex + 1).toLowerCase() : name.toLowerCase();
    const colorMap = {
        jpg: '#67C23A', jpeg: '#67C23A', png: '#67C23A', gif: '#67C23A', bmp: '#67C23A', svg: '#67C23A', webp: '#67C23A', ico: '#67C23A',
        mp4: '#E6A23C', avi: '#E6A23C', mkv: '#E6A23C', mov: '#E6A23C',
        mp3: '#F56C6C', wav: '#F56C6C', flac: '#F56C6C',
        pdf: '#F56C6C',
        zip: '#909399', rar: '#909399', '7z': '#909399', tar: '#909399', gz: '#909399',
        js: '#E6A23C', ts: '#409EFF', vue: '#67C23A', css: '#409EFF',
        html: '#E6A23C', htm: '#E6A23C',
        json: '#E6A23C', xml: '#E6A23C',
        md: '#409EFF', txt: '#909399',
        go: '#00ADD8', py: '#3776AB', java: '#E76F00', rs: '#CE422B', sh: '#4EAA25', bash: '#4EAA25',
        sql: '#CC7832', dockerfile: '#2496ED', makefile: '#427819',
    };
    return colorMap[ext] || '#E6A23C';
};

const isPreviewable = (name) => {
    if (!name || typeof name !== 'string') return false;
    const ext = name.slice(name.lastIndexOf('.') + 1).toLowerCase();
    return ['jpg','jpeg','png','gif','bmp','svg','webp','ico','mp4','avi','mkv','mov','webm','mp3','wav','flac','aac','ogg','pdf'].includes(ext);
};

const getPreviewType = (name) => {
    const ext = name.slice(name.lastIndexOf('.') + 1).toLowerCase();
    if (['jpg','jpeg','png','gif','bmp','svg','webp','ico'].includes(ext)) return 'image';
    if (['mp4','avi','mkv','mov','webm'].includes(ext)) return 'video';
    if (['mp3','wav','flac','aac','ogg'].includes(ext)) return 'audio';
    if (ext === 'pdf') return 'pdf';
    return '';
};

const getCurrentPath = () => {
    if (dir.value && dir.value !== '/') return dir.value;
    const qp = getQueryPath(breadcrumb.value.length - 1);
    return qp === '/' ? '' : qp;
};

const buildFilePath = (row) => {
    if (row.fullPath) return normalizePath(row.fullPath);
    const base = getCurrentPath();
    return base ? base + '/' + row.name : '/' + row.name;
};

const getQueryPath = (index) => {
    return breadcrumb.value.filter((_, i) => i <= index).join('/').replace(/\/\//g, '/');
};

const formatBytes = (bytes, decimals = 2) => {
    if (!bytes || bytes <= 0) return '0 B';
    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
};

const isArchivePath = (name) => {
    if (typeof name !== 'string') return false;
    const lower = name.toLowerCase();
    return lower.endsWith('.zip') || lower.endsWith('.tar.gz') || lower.endsWith('.tgz') || lower.endsWith('.tar') || lower.endsWith('.rar');
};

const isTextFile = (name) => {
    if (typeof name !== 'string') return false;
    const ext = name.slice(name.lastIndexOf('.') + 1).toLowerCase();
    return ['txt','conf','cfg','ini','json','xml','yml','yaml','toml','md','log','sh','bash','py','js','ts','go','java','c','cpp','h','css','html','vue','jsx','tsx','sql','env','gitignore','dockerfile','makefile','properties'].includes(ext) || name.toLowerCase() === 'dockerfile' || name.toLowerCase() === 'makefile';
};

const getAuthToken = () => {
    const auth = document.cookie.match(/Authorization=([^;]+)/);
    return auth ? auth[1] : '';
};

// ========== 导航历史 ==========

const pushHistory = (path) => {
    if (historyIndex.value < historyStack.value.length - 1) {
        historyStack.value = historyStack.value.slice(0, historyIndex.value + 1);
    }
    historyStack.value.push(path);
    historyIndex.value = historyStack.value.length - 1;
};

const goBack = () => {
    if (historyIndex.value <= 0) return;
    historyIndex.value--;
    navigateToHistory();
};

const goForward = () => {
    if (historyIndex.value >= historyStack.value.length - 1) return;
    historyIndex.value++;
    navigateToHistory();
};

const navigateToHistory = () => {
    const target = historyStack.value[historyIndex.value];
    dir.value = target;
    const root = breadcrumb.value[0] || '/';
    const parts = target.split(/[/\\]/).filter(Boolean);
    breadcrumb.value = [root].concat(parts);
    searchResults.value = null;
    searchPattern.value = '';
    getFileList(true);
};

// ========== 初始化 ==========

const getHomeRoot = () => {
    api.get('/api/file/root').then(res => {
        const rootPath = normalizePath(res.root);
        isWindows.value = /^[A-Za-z]:\//.test(rootPath);
        breadcrumb.value = [rootPath];
        currentDrive.value = rootPath.replace(/\/$/, '');
        const initPath = dir.value || rootPath.replace(/\/$/, '');
        if (dir.value && dir.value !== '/') {
            breadcrumb.value = breadcrumb.value.concat(dir.value.split('/').filter(Boolean));
        }
        historyStack.value = [initPath];
        historyIndex.value = 0;
        initialized = true;
        getFileList();
        loadDrives();
    }).catch(() => {});
};

const loadDrives = () => {
    api.get('/api/file/drives').then(res => {
        drives.value = res.drives || [];
    }).catch(() => {});
};

const loadDiskInfo = () => {
    const p = getCurrentPath() || '/';
    api.get('/api/file/disk', { path: p }).then(res => {
        diskInfo.value = res;
    }).catch(() => {});
};

const switchDrive = () => {
    dir.value = currentDrive.value;
    breadcrumb.value = [currentDrive.value.replace(/\/$/, '')];
    searchResults.value = null;
    pushHistory(currentDrive.value);
    getFileList();
};

// ========== 文件列表 ==========

const getFileList = (skipHistory = false) => {
    loading.value = true;
    if (!dir.value) dir.value = breadcrumb.value[0];

    api.get('/api/file', { path: dir.value }).then(res => {
        const dirs = [], files = [];
        res.forEach(item => {
            const row = { ...item, _sizeLabel: '', _uid: ++uidCounter };
            (item.isDir ? dirs : files).push(row);
        });
        fileList.value = dirs.concat(files);
        selectedRows.value = [];
        currentPage.value = 1;
        loading.value = false;
        loadDiskInfo();
    }).catch(() => { loading.value = false; });
};

// ========== 选择 ==========

const handleSelectionChange = (rows) => { selectedRows.value = rows; };

// ========== 文件/目录操作 ==========

const doFile = (row) => {
    if (row.isDir) {
        const path = normalizePath(row.fullPath || buildFilePath(row));
        if (row.fullPath && searchResults.value !== null) {
            const root = breadcrumb.value[0] || '/';
            const parts = path.split(/[/\\]/).filter(Boolean);
            breadcrumb.value = [root].concat(parts);
            dir.value = path;
            searchResults.value = null;
            searchPattern.value = '';
            pushHistory(path);
            getFileList(true);
        } else {
            router.push({ path: '/file', query: { path } });
        }
    } else {
        if (isPreviewable(row.name)) {
            previewFile(row);
        } else if (isTextFile(row.name)) {
            openEditor(row);
        } else {
            downloadFile(row);
        }
    }
};

const downloadFile = (row) => {
    const filePath = buildFilePath(row);
    const baseUrl = `${window.location.protocol}//${window.location.host}`;
    fetch(`${baseUrl}/api/file/download?path=${encodeURIComponent(filePath)}`, {
        headers: { 'Authorization': getAuthToken() }
    }).then(res => {
        if (!res.ok) throw new Error('下载失败');
        return res.blob();
    }).then(blob => {
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url; a.download = row.name;
        document.body.appendChild(a); a.click();
        setTimeout(() => { document.body.removeChild(a); URL.revokeObjectURL(url); }, 1000);
    }).catch(err => ElMessage.error('下载失败: ' + err.message));
};

const downloadAsZip = (row) => {
    const filePath = buildFilePath(row);
    const baseUrl = `${window.location.protocol}//${window.location.host}`;
    const name = row.name + '.zip';
    fetch(`${baseUrl}/api/file/download-zip?path=${encodeURIComponent(filePath)}`, {
        headers: { 'Authorization': getAuthToken() }
    }).then(res => {
        if (!res.ok) throw new Error('下载失败');
        return res.blob();
    }).then(blob => {
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url; a.download = name;
        document.body.appendChild(a); a.click();
        setTimeout(() => { document.body.removeChild(a); URL.revokeObjectURL(url); }, 1000);
    }).catch(err => ElMessage.error('下载失败: ' + err.message));
};

// ========== 预览 ==========

const previewFile = (row) => {
    const filePath = buildFilePath(row);
    const type = getPreviewType(row.name);
    if (!type) return;

    previewFileName.value = row.name;
    previewType.value = type;
    previewLoading.value = true;
    previewVisible.value = true;

    const baseUrl = `${window.location.protocol}//${window.location.host}`;
    previewUrl.value = `${baseUrl}/api/file/stream?path=${encodeURIComponent(filePath)}&token=${encodeURIComponent(getAuthToken())}`;
};

// ========== 删除 ==========

const deleteFile = (row) => {
    ElMessageBox.confirm(`确定删除此${row.isDir ? '目录' : '文件'}？`, '系统提示', {
        confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning'
    }).then(() => {
        api.delete('/api/file', { path: buildFilePath(row) }).then(() => {
            ElMessage.success('删除成功');
            if (searchResults.value !== null) {
                doSearch();
            } else {
                getFileList();
            }
        }).catch(() => {});
    });
};

const batchDelete = () => {
    if (!selectedRows.value.length) return;
    ElMessageBox.confirm(`确定删除选中的 ${selectedRows.value.length} 项？`, '系统提示', {
        confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning'
    }).then(() => {
        const paths = selectedRows.value.map(r => buildFilePath(r));
        api.delete('/api/file/batch', { paths }).then(res => {
            if (res.failed && res.failed.length > 0) ElMessage.warning(res.message);
            else ElMessage.success('删除成功');
            if (searchResults.value !== null) {
                doSearch();
            } else {
                getFileList();
            }
        }).catch(() => {});
    });
};

// ========== 新建/重命名 ==========

const showCreateDialog = (type, row) => {
    folderType.value = type;
    if (type === 'add') {
        folderTitle.value = '新建文件夹';
        folderName.value = '';
        folderOldName.value = '';
        folderRenamePath.value = '';
    } else {
        folderTitle.value = '重命名';
        folderName.value = row.name;
        folderOldName.value = row.name;
        folderRenamePath.value = buildFilePath(row);
    }
    folderVisible.value = true;
};

const submitFolder = () => {
    const name = folderName.value.trim();
    if (!name) { ElMessage.warning('名称不能为空'); return; }
    if (/[\/\\]/.test(name)) { ElMessage.warning('名称不能包含路径分隔符'); return; }

    if (folderType.value === 'add') {
        const basePath = getCurrentPath();
        api.post('/api/file/dir', {
            path: basePath ? basePath + '/' + name : '/' + name,
            mode: '0755'
        }).then(() => {
            ElMessage.success('创建成功');
            folderVisible.value = false;
            getFileList();
        }).catch(() => {});
    } else {
        const oldPath = folderRenamePath.value;
        api.put('/api/file', {
            path: oldPath,
            name
        }).then(() => {
            ElMessage.success('重命名成功');
            folderVisible.value = false;
            if (searchResults.value !== null) {
                doSearch();
            } else {
                getFileList();
            }
        }).catch(() => {});
    }
};

// ========== 新建文件 ==========

const showCreateFileDialog = () => {
    createFileName.value = '';
    createFileVisible.value = true;
};

const submitCreateFile = () => {
    const name = createFileName.value.trim();
    if (!name) { ElMessage.warning('文件名不能为空'); return; }
    if (/[\/\\]/.test(name)) { ElMessage.warning('文件名不能包含路径分隔符'); return; }

    const basePath = getCurrentPath();
    api.post('/api/file/file', {
        path: basePath ? basePath + '/' + name : '/' + name
    }).then(() => {
        ElMessage.success('创建成功');
        createFileVisible.value = false;
        getFileList();
    }).catch(() => {});
};

// ========== 权限 ==========

const showMode = (row) => {
    modePath.value = buildFilePath(row);
    mode.value = '';
    modeVisible.value = true;
};

const changeMode = () => {
    if (!mode.value.trim()) { ElMessage.warning('请输入权限'); return; }
    api.put('/api/file/chmod', { path: modePath.value, mode: mode.value.trim() }).then(() => {
        ElMessage.success('修改成功');
        modeVisible.value = false;
        if (searchResults.value !== null) {
            doSearch();
        } else {
            getFileList();
        }
    }).catch(() => {});
};

// ========== 移动 ==========

const showMoveDialog = (row) => {
    srcPath.value = buildFilePath(row);
    const fullPath = buildFilePath(row);
    dstPath.value = fullPath.substring(0, fullPath.lastIndexOf('/')) || '/';
    moveOverwrite.value = false;
    moveVisible.value = true;
};

const handleMove = () => {
    if (!dstPath.value.trim()) { ElMessage.warning('请输入目标路径'); return; }
    api.put('/api/file/move', { src: srcPath.value, dst: dstPath.value.trim(), overwrite: moveOverwrite.value }).then(() => {
        ElMessage.success('移动成功');
        moveVisible.value = false;
        if (searchResults.value !== null) {
            doSearch();
        } else {
            getFileList();
        }
    }).catch(() => {});
};

// ========== 复制/粘贴 ==========

const storageUrl = (row) => {
    clipboardPath.value = buildFilePath(row);
    sessionStorage.setItem('filepath', clipboardPath.value);
    ElMessage.success('已复制到剪贴板');
};

const doPaste = (forceOverwrite = false) => {
    if (!clipboardPath.value) { ElMessage.error('请先复制文件'); return; }
    const name = clipboardPath.value.split('/').pop();
    const basePath = getCurrentPath();
    const dst = basePath ? basePath + '/' + name : '/' + name;
    api.post('/api/file/copy', {
        src: clipboardPath.value,
        dst,
        overwrite: forceOverwrite
    }).then(() => {
        ElMessage.success('粘贴成功');
        getFileList();
    }).catch(err => {
        if (!forceOverwrite && (err?.code === 'EXISTS' || err?.error?.includes('已存在'))) {
            ElMessageBox.confirm('目标文件已存在，是否覆盖？', '系统提示', {
                confirmButtonText: '覆盖', cancelButtonText: '跳过', type: 'warning'
            }).then(() => {
                doPaste(true);
            }).catch(() => {});
            return;
        }
        ElMessage.error(err?.message || err?.error || '粘贴失败');
    });
};

const copyUrl = (row) => {
    toClipboard(buildFilePath(row)).then(() => ElMessage.success('路径已复制')).catch(() => ElMessage.error('复制失败'));
};

// ========== 压缩/解压 ==========

const showZipDialog = (row) => {
    zipSrcPath.value = buildFilePath(row);
    zipSrcName.value = row.name;
    zipDstPath.value = buildFilePath(row) + '.zip';
    zipVisible.value = true;
};

const handleZip = () => {
    if (!zipDstPath.value.trim()) { ElMessage.warning('请输入保存路径'); return; }
    loading.value = true;
    api.post('/api/file/zip', { src: zipSrcPath.value, dst: zipDstPath.value.trim() }).then(() => {
        ElMessage.success('压缩成功');
        zipVisible.value = false;
        loading.value = false;
        getFileList();
    }).catch(() => { loading.value = false; });
};

const unzip = (row) => {
    const basePath = getCurrentPath();
    loading.value = true;
    api.post('/api/file/unzip', {
        src: buildFilePath(row),
        dst: basePath || '/'
    }).then(() => {
        ElMessage.success('解压缩成功');
        loading.value = false;
        getFileList();
    }).catch(() => { loading.value = false; });
};

// ========== 目录大小 ==========

const calcSize = (row) => {
    if (row._sizeLabel && row._sizeLabel !== '--' && row._sizeLabel !== '计算中...') return;
    row._sizeLabel = '计算中...';
    api.get('/api/file/size', { path: buildFilePath(row) }).then(res => {
        row._sizeLabel = formatBytes(res.size);
    }).catch(() => { row._sizeLabel = '--'; });
};

// ========== 搜索 ==========

const doSearch = () => {
    const pattern = searchPattern.value.trim();
    if (!pattern) { clearSearch(); return; }
    const basePath = getCurrentPath();
    searchLoading.value = true;
    api.get('/api/file/search', { path: basePath || '/', pattern }).then(res => {
        searchResults.value = (res.files || []).map(f => ({
            name: f.name,
            fullPath: f.fullPath,
            isDir: f.isDir,
            size: f.size,
            modTime: f.modTime,
            mode: f.mode,
            _sizeLabel: '',
            _uid: ++uidCounter
        }));
        selectedRows.value = [];
        currentPage.value = 1;
        searchLoading.value = false;
    }).catch(() => { searchLoading.value = false; });
};

const clearSearch = () => { searchResults.value = null; searchPattern.value = ''; };

// ========== 文件编辑器 ==========

const openEditor = (row) => {
    editorFileName.value = row.name;
    editorFilePath.value = buildFilePath(row);
    editorContent.value = '';
    editorOriginalContent.value = '';
    editorLoading.value = true;
    editorVisible.value = true;

    api.get('/api/file/content', { path: editorFilePath.value }).then(res => {
        editorContent.value = res.content;
        editorOriginalContent.value = res.content;
        editorLoading.value = false;
    }).catch(() => { editorLoading.value = false; editorVisible.value = false; });
};

const cancelEditor = () => {
    if (editorContent.value !== editorOriginalContent.value) {
        ElMessageBox.confirm('内容已修改但未保存，确定关闭？', '系统提示', {
            confirmButtonText: '放弃', cancelButtonText: '继续编辑', type: 'warning'
        }).then(() => {
            editorVisible.value = false;
        }).catch(() => {});
    } else {
        editorVisible.value = false;
    }
};

const handleEditorClose = (done) => {
    if (editorContent.value !== editorOriginalContent.value) {
        ElMessageBox.confirm('内容已修改但未保存，确定关闭？', '系统提示', {
            confirmButtonText: '放弃', cancelButtonText: '继续编辑', type: 'warning'
        }).then(() => {
            done();
        }).catch(() => {});
    } else {
        done();
    }
};

const saveEditor = () => {
    editorSaving.value = true;
    api.put('/api/file/content', { path: editorFilePath.value, content: editorContent.value }).then(() => {
        ElMessage.success('保存成功');
        editorOriginalContent.value = editorContent.value;
        editorSaving.value = false;
        editorVisible.value = false;
        getFileList();
    }).catch(() => { editorSaving.value = false; });
};

// ========== 上传 ==========

const showUpload = () => { uploadRef.value.click(); };

const showUploadFolder = () => { uploadFolderRef.value.click(); };

const uploadFile = (event) => {
    const files = event.target.files;
    if (!files || !files.length) return;
    doUploadFiles(Array.from(files));
    event.target.value = '';
};

const uploadFolder = (event) => {
    const files = event.target.files;
    if (!files || !files.length) return;
    doUploadFiles(Array.from(files));
    event.target.value = '';
};

const doUploadFiles = async (files) => {
    const basePath = getCurrentPath();

    // 检查覆盖
    const existingKeys = [];
    for (const f of files) {
        const relativePath = f.webkitRelativePath || f.name;
        const targetPath = basePath + '/' + relativePath;
        try {
            const res = await api.get('/api/file/exists', { path: targetPath });
            if (res.exists) existingKeys.push(relativePath);
        } catch {}
    }

    if (existingKeys.length > 0) {
        overwriteFiles.value = existingKeys.map(k => k.split(/[/\\]/).pop());
        overwriteVisible.value = true;
        pendingOverwriteCallback = (confirmed) => {
            overwriteVisible.value = false;
            if (confirmed) {
                executeUpload(files, basePath);
            } else {
                // 跳过已存在的文件，上传其余的
                const filtered = files.filter(f => {
                    const rp = f.webkitRelativePath || f.name;
                    return !existingKeys.includes(rp);
                });
                if (filtered.length > 0) {
                    executeUpload(filtered, basePath);
                }
            }
        };
        return;
    }

    executeUpload(files, basePath);
};

const confirmOverwrite = () => {
    if (pendingOverwriteCallback) pendingOverwriteCallback(true);
};

const cancelOverwrite = () => {
    if (pendingOverwriteCallback) pendingOverwriteCallback(false);
};

const executeUpload = (files, basePath) => {
    uploadProgressList.value = files.map(f => ({ name: f.name, percent: 0, status: 'uploading' }));
    uploadAllDone.value = false;
    uploadProgressDialogVisible.value = true;
    uploadLoading.value = true;

    let doneCount = 0;
    const total = files.length;

    files.forEach((file, idx) => {
        const formData = new FormData();
        formData.append('file', file);
        formData.append('path', basePath || '/');

        const baseUrl = `${window.location.protocol}//${window.location.host}`;
        axios.post(`${baseUrl}/api/file`, formData, {
            headers: { 'Authorization': getAuthToken() },
            onUploadProgress: (progressEvent) => {
                if (progressEvent.total > 0) {
                    uploadProgressList.value[idx].percent = Math.round((progressEvent.loaded / progressEvent.total) * 100);
                }
            }
        }).then(() => {
            uploadProgressList.value[idx].status = 'done';
            uploadProgressList.value[idx].percent = 100;
            doneCount++;
            if (doneCount === total) {
                uploadAllDone.value = true;
                uploadLoading.value = false;
                getFileList();
            }
        }).catch(() => {
            uploadProgressList.value[idx].status = 'error';
            doneCount++;
            if (doneCount === total) {
                uploadAllDone.value = true;
                uploadLoading.value = false;
                getFileList();
            }
        });
    });
};

const closeUploadProgress = () => {
    uploadProgressDialogVisible.value = false;
    uploadProgressList.value = [];
};

// ========== 哈希校验 ==========

const showHashDialog = (row) => {
    hashFileName.value = row.name;
    hashFilePath.value = buildFilePath(row);
    hashAlgo.value = 'sha256';
    hashValue.value = '';
    hashVisible.value = true;
    computeHash();
};

const computeHash = () => {
    api.get('/api/file/hash', { path: hashFilePath.value, algo: hashAlgo.value }).then(res => {
        hashValue.value = res.hash;
    }).catch(() => { hashValue.value = '计算失败'; });
};

const copyHash = () => {
    toClipboard(hashValue.value).then(() => ElMessage.success('已复制')).catch(() => ElMessage.error('复制失败'));
};

// ========== 批量重命名 ==========

const showBatchRenameDialog = () => {
    if (!selectedRows.value.length) return;
    batchFind.value = '';
    batchReplace.value = '';
    batchPreviewList.value = selectedRows.value.map(r => ({
        path: buildFilePath(r),
        original: r.name,
        renamed: r.name
    }));
    batchRenameVisible.value = true;
};

const previewBatchRename = () => {
    const updated = batchPreviewList.value.map(item => ({
        ...item,
        renamed: item.original.replaceAll(batchFind.value, batchReplace.value),
        _skip: false
    }));
    // 标记含路径分隔符的项
    updated.forEach(item => {
        if (/[\/\\]/.test(item.renamed)) item._skip = true;
    });
    // 标记重名冲突的项
    const nameCount = {};
    updated.forEach(item => {
        if (!item._skip) {
            nameCount[item.renamed] = (nameCount[item.renamed] || 0) + 1;
        }
    });
    updated.forEach(item => {
        if (!item._skip && nameCount[item.renamed] > 1) item._skip = true;
    });
    batchPreviewList.value = updated;
};

const submitBatchRename = async () => {
    const toRename = batchPreviewList.value.filter(r => r.renamed !== r.original && !r._skip);
    if (!toRename.length) return;

    const failedItems = [];
    for (const item of toRename) {
        try {
            await api.put('/api/file', { path: item.path, name: item.renamed });
        } catch {
            failedItems.push(item.original);
        }
    }

    if (failedItems.length > 0) ElMessage.warning(`${failedItems.length} 项重命名失败: ${failedItems.join(', ')}`);
    else ElMessage.success('批量重命名完成');
    batchRenameVisible.value = false;
    getFileList();
};

// ========== 键盘快捷键 ==========

const handleTableKeydown = (e) => {
    if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') return;

    if (e.key === 'Delete' || e.key === 'Backspace') {
        if (selectedRows.value.length > 0) {
            e.preventDefault();
            batchDelete();
        }
        return;
    }

    if (e.key === 'F2') {
        if (selectedRows.value.length === 1) {
            e.preventDefault();
            showCreateDialog('rename', selectedRows.value[0]);
        }
        return;
    }

    if (e.key === 'c' && (e.ctrlKey || e.metaKey) && selectedRows.value.length === 1) {
        e.preventDefault();
        storageUrl(selectedRows.value[0]);
        return;
    }

    if (e.key === 'v' && (e.ctrlKey || e.metaKey) && clipboardPath.value) {
        e.preventDefault();
        doPaste();
        return;
    }

    if (e.key === 'a' && (e.ctrlKey || e.metaKey)) {
        e.preventDefault();
        nextTick(() => {
            if (tableRef.value) {
                tableRef.value.toggleAllSelection();
            }
        });
        return;
    }
};

const globalKeydown = (e) => {
    if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') return;
    handleTableKeydown(e);
};

// ========== 启动 ==========

onMounted(() => {
    document.addEventListener('keydown', globalKeydown);
});

onUnmounted(() => {
    document.removeEventListener('keydown', globalKeydown);
});

router.afterEach((to) => {
    if (!initialized) return;
    if (to.path === '/file' && to.query.path) {
        dir.value = to.query.path;
        const root = breadcrumb.value[0] || '/';
        const parts = to.query.path.split(/[/\\]/).filter(Boolean);
        breadcrumb.value = [root].concat(parts);
        pushHistory(to.query.path);
        searchResults.value = null;
        searchPattern.value = '';
        getFileList(true);
    }
});

getHomeRoot();
</script>

<style scoped>
.header-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
}
.header-left {
    display: flex;
    align-items: center;
    gap: 4px;
}
.header-right {
    display: flex;
    align-items: center;
    gap: 8px;
}
:deep(.el-breadcrumb) {
    display: inline-block;
}
.toolbar {
    margin-bottom: 12px;
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
}
.icon {
    vertical-align: middle;
    margin-right: 5px;
    font-size: 16px;
    width: 16px;
    height: 16px;
}
.dropdown {
    vertical-align: middle;
    margin-left: 8px;
}
.upload {
    display: none;
}
.input {
    width: 300px;
}
.dir-size {
    cursor: pointer;
    color: #909399;
}
.dir-size:hover {
    color: #409EFF;
}
.pagination-row {
    margin-top: 12px;
    display: flex;
    justify-content: center;
}
</style>
