<template>
    <div>
        <el-alert
            v-if="!nginxAvailable"
            class="tips"
            title="未检测到 Nginx，网站管理功能不可用。请先安装 Nginx 或使用 Docker 部署 Nginx 容器。"
            type="warning"
            :closable="false"
            show-icon
        />
        <el-alert
            v-else-if="nginxStatus"
            class="tips"
            :title="'已检测到 Nginx，配置目录：' + nginxStatus.config + '，部署方式：' + (nginxStatus.isDocker ? 'Docker' : '本机安装')"
            type="success"
            :closable="false"
            show-icon
        />
        <el-card v-loading="loading">
            <el-table :data="tableData" :style="{ opacity: nginxAvailable ? 1 : 0.5, pointerEvents: nginxAvailable ? 'auto' : 'none' }">
                <el-table-column label="网站类型" prop="type" width="180" />
                <el-table-column label="域名" prop="name" width="220" />
                <el-table-column label="配置文件路径" prop="path" />
                <el-table-column label="操作" width="220">
                    <template #header>
                        <el-button size="small" type="success" :disabled="!nginxAvailable" @click="add">新增</el-button>
                    </template>
                    <template #default="scope">
                        <el-button size="small" type="primary" :disabled="!nginxAvailable" @click="edit(scope.row)">编辑</el-button>
                        <el-button size="small" type="danger" :disabled="!nginxAvailable" @click="del(scope.row)">删除</el-button>
                    </template>
                </el-table-column>
            </el-table>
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
            <el-dialog v-model="dialogVisible" :title="(isEdit ? '编辑' : '新增') + '网站'" width="700">
                <el-form :model="form" label-width="auto">
                    <el-form-item label="伺服类型">
                        <el-select v-model="form.type" placeholder="请选择伺服器类型" class="select">
                            <el-option label="Nginx" value="nginx" />
                        </el-select>
                    </el-form-item>
                    <el-form-item label="域名">
                        <div class="list" v-for="(item,index) in form.domain" :key="'domain' + index">
                            <el-input v-model="item.domain" placeholder="请输入域名" size="small" class="input" />
                            <el-icon class="del" @click="delDomain(index)"><Delete /></el-icon>
                        </div>
                        <p><el-link type="primary" @click="addDomain">添加域名</el-link></p>
                    </el-form-item>
                    <el-form-item label="端口">
                        <el-input-number v-model="form.port" :min="1" :max="65535" />
                    </el-form-item>
                    <el-form-item label="监听IPV6">
                        <el-switch v-model="form.ipv6" />
                    </el-form-item>
                    <el-form-item label="根目录">
                        <el-input v-model="form.root" placeholder="请输入网站根目录路径" />
                    </el-form-item>
                    <el-form-item label="日志路径">
                        <el-input v-model="form.access_log" placeholder="不填表示关闭日志功能" />
                    </el-form-item>
                    <el-form-item label="图片缓存时间">
                        <el-input-number v-model="form.image_cache_time" :min="1" /><span class="unit">天</span>
                    </el-form-item>
                    <el-form-item label="JS/CSS文件缓存时间">
                        <el-input-number v-model="form.js_css_time" :min="1" /><span class="unit">小时</span>
                    </el-form-item>
                    <el-form-item label="默认首页">
                        <div class="list" v-for="(item,index) in form.home" :key="'home' + index">
                            <el-input v-model="item.value" placeholder="请输入默认首页文件名" size="small" class="input" />
                            <el-icon class="del" @click="delHome(index)"><Delete /></el-icon>
                        </div>
                        <p><el-link type="primary" @click="addHome">添加默认首页文件名</el-link></p>
                    </el-form-item>
                    <el-form-item label="SSL证书验证目录">
                        <el-select v-model="form.well_known" placeholder="请选择SSL证书验证目录权限" class="select">
                            <el-option label="允许所有访问" value="all" />
                            <el-option label="指定根目录" value="root" />
                            <el-option label="限制访问来源" value="source" />
                            <el-option label="禁止执行脚本" value="script" />
                            <el-option label="代理转发" value="proxy" />
                            <el-option label="缓存控制" value="cache" />
                            <el-option label="拒绝所有访问" value="drop" />
                        </el-select>
                    </el-form-item>
                    <el-form-item label="SSL证书验证根目录" v-if="form.well_known == 'root'">
                        <el-input v-model="form.well_known_root" placeholder="请填写SSL证书验证根目录路径" />
                    </el-form-item>
                    <el-form-item label="允许SSL证书验证IP" v-else-if="form.well_known == 'source'">
                        <div class="list" v-for="(item,index) in form.well_known_allow_ips" :key="'source' + index">
                            <el-input v-model="item.ip" placeholder="请输入允许访问IP" size="small" class="input" />
                            <el-icon class="del" @click="delWellKnownSource(index)"><Delete /></el-icon>
                        </div>
                        <p><el-link type="primary" @click="addWellKnownSource">添加允许IP</el-link></p>
                    </el-form-item>
                    <el-form-item label="SSL证书目录转发路径" v-else-if="form.well_known == 'proxy'">
                        <el-input v-model="form.well_known_proxy" placeholder="请填写SSL证书目录转发路径" />
                    </el-form-item>
                    <el-form-item label="SSL证书目录缓存时间" v-else-if="form.well_known == 'cache'">
                        <el-input-number v-model="form.well_known_cache" :min="1" /><span class="unit">分钟</span>
                    </el-form-item>
                    <el-form-item label="允许隐藏文件访问">
                        <el-switch v-model="form.env" />
                    </el-form-item>
                    <el-form-item label="允许目录浏览">
                        <el-switch v-model="form.autoindex" />
                    </el-form-item>
                    <el-form-item label="是否全局转发">
                        <el-switch v-model="form.proxy" />
                    </el-form-item>
                    <el-form-item label="全局转发" v-if="form.proxy">
                        <el-input v-model="form.proxy_url" placeholder="请填写全局转发路径" />
                    </el-form-item>
                    <el-form-item label="指定路径转发">
                        <div class="list" v-for="(item,index) in form.url_proxy" :key="'proxy' + index">
                            <el-input v-model="item.url" placeholder="请输入要转发的路径" size="small" class="short" />
                            <span>转发到</span>
                            <el-input v-model="item.proxy" placeholder="请输入转发到的路径" size="small" class="short" />
                            <el-icon class="del" @click="delProxyUrl(index)"><Delete /></el-icon>
                        </div>
                        <p><el-link type="primary" @click="addProxyUrl">添加转发路径</el-link></p>
                    </el-form-item>
                    <el-form-item label="是否使用HTTPS">
                        <el-switch v-model="form.https" />
                    </el-form-item>
                    <el-form-item label="HTTPS端口" v-if="form.https">
                        <el-input-number v-model="form.ssl_port" :min="1" :max="65535" />
                    </el-form-item>
                    <el-form-item label="SSL/TLS加密套件" v-if="form.https">
                        <el-input v-model="form.ssl_ciphers" placeholder="请填写SSL/TLS加密套件指令" />
                    </el-form-item>
                    <el-form-item label="TLS协议版本" v-if="form.https">
                        <el-select v-model="form.ssl_protocols" placeholder="请选择TLS协议版本" class="select" multiple>
                            <el-option label="TLSv1" value="TLSv1" />
                            <el-option label="TLSv1.1" value="TLSv1.1" />
                            <el-option label="TLSv1.2" value="TLSv1.2" />
                            <el-option label="TLSv1.3" value="TLSv1.3" />
                        </el-select>
                    </el-form-item>
                    <el-form-item label="公钥证书路径" v-if="form.https">
                        <el-input v-model="form.public_cert" placeholder="请填写公钥证书路径" />
                    </el-form-item>
                    <el-form-item label="私钥证书路径" v-if="form.https">
                        <el-input v-model="form.private_cert" placeholder="请填写私钥证书路径" />
                    </el-form-item>
                    <el-form-item label="是否强制使用HTTPS" v-if="form.https">
                        <el-switch v-model="form.ssl_force" />
                    </el-form-item>
                </el-form>
                <template #footer>
                    <el-button @click="dialogVisible = false">取消</el-button>
                    <el-button type="primary" @click="handleSubmit">提交</el-button>
                </template>
            </el-dialog>
        </el-card>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';
import { Delete } from '@element-plus/icons-vue';

const loading = ref(false);
const tableData = ref([]);
const page = ref(1);
const limit = ref(30);
const total = ref(0);
const nginxStatus = ref(null);
const nginxAvailable = ref(true);
const dialogVisible = ref(false);
const isEdit = ref(false);
const editName = ref('');

const defaultForm = () => ({
    type: 'nginx',
    domain: [],
    port: 80,
    root: '',
    access_log: 'off',
    ipv6: false,
    https: false,
    ssl_port: 443,
    image_cache_time: 30,
    js_css_time: 12,
    home: [{value: 'index.html'},{value: 'index.htm'}],
    well_known: 'all',
    well_known_root: '',
    well_known_cache: 10,
    well_known_proxy: '',
    well_known_allow_ips: [],
    env: false,
    autoindex: false,
    proxy: false,
    proxy_url: '/index.html',
    ssl_ciphers: 'HIGH:!aNULL:!MD5',
    ssl_protocols: ['TLSv1','TLSv1.1','TLSv1.2'],
    public_cert: '',
    private_cert: '',
    ssl_force: false,
    url_proxy: []
});

const form = ref(defaultForm());

const handleSubmit = () => {
    if (form.value.domain.length === 0 || form.value.domain.some(d => !d.domain.trim())) {
        ElMessage.warning('请填写至少一个有效域名');
        return;
    }
    if (!form.value.root.trim()) {
        ElMessage.warning('请填写根目录');
        return;
    }

    const data = {
        type: form.value.type,
        domain: form.value.domain.map(item => item.domain),
        port: form.value.port.toString(),
        root: form.value.root,
        access_log: form.value.access_log,
        ipv6: form.value.ipv6,
        https: form.value.https,
        ssl_port: form.value.ssl_port.toString(),
        image_cache_time: form.value.image_cache_time.toString(),
        js_css_time: form.value.js_css_time.toString(),
        home: form.value.home.map(item => item.value),
        well_known: form.value.well_known,
        well_known_root: form.value.well_known_root,
        well_known_cache: form.value.well_known_cache.toString(),
        well_known_proxy: form.value.well_known_proxy,
        well_known_allow_ips: form.value.well_known_allow_ips.map(item => item.ip),
        env: form.value.env,
        autoindex: form.value.autoindex,
        proxy: form.value.proxy,
        proxy_url: form.value.proxy_url,
        ssl_ciphers: form.value.ssl_ciphers,
        ssl_protocols: form.value.ssl_protocols,
        public_cert: form.value.public_cert,
        private_cert: form.value.private_cert,
        ssl_force: form.value.ssl_force,
        url_proxy: form.value.url_proxy,
    };

    if (isEdit.value) {
        api.put('/api/web/' + editName.value + '?path=' + encodeURIComponent(form.value._path || ''), data).then(() => {
            ElMessage.success('更新成功');
            dialogVisible.value = false;
            getList();
        }).catch(err => {
            ElMessage.error(err.response?.data?.error || '更新失败');
        });
    } else {
        api.post('/api/web', data).then(() => {
            ElMessage.success('创建成功');
            dialogVisible.value = false;
            getList();
        }).catch(err => {
            ElMessage.error(err.response?.data?.error || '创建失败');
        });
    }
};

const del = row => {
    ElMessageBox.confirm('确定删除网站 ' + row.name + '？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/web/' + row.name + '?path=' + encodeURIComponent(row.path)).then(() => {
            ElMessage.success('删除成功');
            getList();
        }).catch(err => {
            ElMessage.error(err.response?.data?.error || '删除失败');
        });
    });
};

const findArg = (block, directive, argIndex) => {
    const item = block.find(b => b.Directive === directive);
    if (!item || !item.Args || item.Args.length <= argIndex) return null;
    return item.Args[argIndex];
};

const parseHTTPBlock = (block, formData) => {
    const listen = findArg(block, 'listen', 0);
    if (listen) {
        formData.port = parseInt(listen) || 80;
        if (listen.includes('[::]:')) formData.ipv6 = true;
    }
    const names = (block.find(b => b.Directive === 'server_name') || {}).Args;
    if (names && names.length > 0) {
        formData.domain = names.map(d => ({ domain: d }));
    }
    formData.root = findArg(block, 'root', 0) || '';
    const indexItem = block.find(b => b.Directive === 'index');
    if (indexItem && indexItem.Args) {
        formData.home = indexItem.Args.map(v => ({ value: v }));
    }
    formData.access_log = findArg(block, 'access_log', 0) || 'off';
    const autoindex = findArg(block, 'autoindex', 0);
    formData.autoindex = autoindex === 'on';
    const tryFiles = block.find(b => b.Directive === 'try_files');
    if (tryFiles && tryFiles.Args && tryFiles.Args.length >= 3) {
        formData.proxy = true;
        formData.proxy_url = tryFiles.Args[2];
    }
    // Parse location blocks
    const urlProxies = [];
    let envParsed = false;
    for (const b of block) {
        if (b.Directive === 'location' && b.Block) {
            if (b.Args && b.Args.length >= 1 && b.Args[0] === '~' && b.Args.length >= 2) {
                const pattern = b.Args[1];
                if (pattern.includes('gif|jpg|jpeg|png|bmp|swf')) {
                    const expires = findArg(b.Block, 'expires', 0);
                    if (expires) formData.image_cache_time = parseInt(expires) || 30;
                } else if (pattern.includes('js|css')) {
                    const expires = findArg(b.Block, 'expires', 0);
                    if (expires) formData.js_css_time = parseInt(expires) || 12;
                } else if (pattern === '/\\.' || pattern === '/\\\\.') {
                    const allow = b.Block.find(x => x.Directive === 'allow');
                    formData.env = !!allow;
                    envParsed = true;
                }
            } else if (b.Args && b.Args.length === 1 && b.Block) {
                const hasProxyPass = b.Block.find(x => x.Directive === 'proxy_pass');
                if (hasProxyPass) {
                    urlProxies.push({
                        url: b.Args[0],
                        proxy: hasProxyPass.Args ? hasProxyPass.Args[0] : ''
                    });
                }
            }
            // well-known location
            if (b.Args.includes('/.well-known') || (b.Args.length >= 2 && b.Args[1] === '/.well-known')) {
                const hasAllow = b.Block.find(x => x.Directive === 'allow' && x.Args && x.Args[0] === 'all');
                const hasDeny = b.Block.find(x => x.Directive === 'deny' && x.Args && x.Args[0] === 'all');
                const hasProxyPass = b.Block.find(x => x.Directive === 'proxy_pass');
                if (hasDeny && !hasAllow) {
                    formData.well_known = 'drop';
                } else if (hasAllow && b.Block.find(x => x.Directive === 'location' && x.Args.includes('\\.(php|php5|py|pl|sh|cgi|asp|aspx)'))) {
                    formData.well_known = 'script';
                } else if (hasProxyPass && hasAllow && !hasDeny) {
                    formData.well_known = 'cache';
                    formData.well_known_proxy = hasProxyPass.Args ? hasProxyPass.Args[0] : '';
                } else {
                    const allowIPs = b.Block.filter(x => x.Directive === 'allow' && x.Args && x.Args[0] !== 'all');
                    if (allowIPs.length > 0 && hasDeny) {
                        formData.well_known = 'source';
                        formData.well_known_allow_ips = allowIPs.map(x => ({ ip: x.Args[0] }));
                    } else if (hasAllow) {
                        const rootItem = b.Block.find(x => x.Directive === 'root');
                        if (rootItem) {
                            formData.well_known = 'root';
                            formData.well_known_root = rootItem.Args ? rootItem.Args[0] : '';
                        } else {
                            formData.well_known = 'all';
                        }
                    }
                }
            }
        }
    }
    if (!envParsed) formData.env = false;
    formData.url_proxy = urlProxies;
    // Check for force HTTPS redirect
    const return301 = block.find(b => b.Directive === 'return' && b.Args && b.Args[0] === '301' && b.Args[1] && b.Args[1].includes('https://'));
    if (return301) formData.ssl_force = true;
};

const parseSSLBlock = (block, formData) => {
    formData.https = true;
    const listen = findArg(block, 'listen', 0);
    if (listen) {
        formData.ssl_port = parseInt(listen) || 443;
    }
    formData.public_cert = findArg(block, 'ssl_certificate', 0) || '';
    formData.private_cert = findArg(block, 'ssl_certificate_key', 0) || '';
    const protocols = (block.find(b => b.Directive === 'ssl_protocols') || {}).Args;
    if (protocols) formData.ssl_protocols = protocols;
    formData.ssl_ciphers = findArg(block, 'ssl_ciphers', 0) || 'HIGH:!aNULL:!MD5';
};

const edit = row => {
    isEdit.value = true;
    editName.value = row.name;
    const formData = defaultForm();
    formData.type = row.type || 'nginx';
    formData.domain = [{ domain: row.name }];
    api.get('/api/web/info/' + row.name + '?path=' + encodeURIComponent(row.path)).then(res => {
        if (res && res.Config) {
            for (const item of res.Config) {
                if (item.Directive === 'server') {
                    const block = item.Block || [];
                    const hasSSLCert = block.some(b => b.Directive === 'ssl_certificate');
                    if (hasSSLCert) {
                        parseSSLBlock(block, formData);
                    } else {
                        parseHTTPBlock(block, formData);
                    }
                }
            }
        }
        formData._path = row.path;
        form.value = formData;
        dialogVisible.value = true;
    }).catch(() => {
        formData._path = row.path;
        form.value = formData;
        dialogVisible.value = true;
    });
};

const add = () => {
    isEdit.value = false;
    form.value = defaultForm();
    dialogVisible.value = true;
};

const delProxyUrl = index => {
    form.value.url_proxy.splice(index,1)
}

const addProxyUrl = () => {
    form.value.url_proxy.push({
        url: '',
        proxy: ''
    })
}

const delWellKnownSource = index => {
    form.value.well_known_allow_ips.splice(index,1)
}

const addWellKnownSource = () => {
    form.value.well_known_allow_ips.push({
        ip: ''
    })
}

const delHome = index => {
    form.value.home.splice(index, 1)
}

const addHome = () => {
    form.value.home.push({
        value: ''
    })
}

const addDomain = () => {
    form.value.domain.push({
        domain: ''
    })
}

const delDomain = index => {
    form.value.domain.splice(index,1);
}

const handleCurrentChange = value => {
    page.value = value;
    getList();
}

const getList = () => {
    loading.value = true;
    api.get('/api/web/list',{
        page: page.value,
        size: limit.value
    }).then(res => {
        total.value = res.total;
        tableData.value = res.list;
    }).finally(() => {
        loading.value = false;
    })
}

const getNginx = () => {
    api.get('/api/web/nginx').then(res => {
        nginxStatus.value = res;
        nginxAvailable.value = res.available;
    })
}

getNginx();
getList();
</script>

<style lang="less" scoped>
.unit{
    margin-left: 10px;
}
.pagination{
    display: flex;
    justify-content: center;
    margin:30px 0;
}
.tips{
    margin-bottom: 10px;
}
.select{
    width: 180px;
}
.list{
    width: 100%;

    .input{
        width: 80%;
    }

    .del{
        vertical-align: middle;
        margin-left: 10px;
        cursor: pointer;
    }

    .del:hover{
        color: #F56C6C;
    }

    .short{
        width: 40%;
    }

    span{
        margin: 0 10px;
    }
}
</style>