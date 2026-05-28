<template>
    <el-card v-loading="loading">
        <el-tabs v-model="tab" type="card" @tab-change="doSearch">
            <el-tab-pane label="管理员账户" name="admin"></el-tab-pane>
            <el-tab-pane label="系统账户" name="system"></el-tab-pane>
        </el-tabs>

        <!-- 管理员账户 -->
        <div v-if="tab === 'admin'">
            <div class="toolbar">
                <el-input v-model="search.name" size="small" placeholder="搜索用户名" class="input" @keyup.enter="doSearch" clearable @clear="doSearch" />
                <el-button size="small" type="success" @click="doSearch">搜索</el-button>
                <el-button size="small" type="primary" @click="addAdmin">新增</el-button>
            </div>
            <el-table :data="tableData">
                <el-table-column label="用户名">
                    <template #default="scope">
                        <span class="name">{{ scope.row.name }}</span>
                        <el-tag v-if="scope.row.locked" type="danger" size="small">已锁定</el-tag>
                    </template>
                </el-table-column>
                <el-table-column label="最后登录时间">
                    <template #default="scope">
                        <span v-if="scope.row.last_login_at">{{ relativeTime(scope.row.last_login_at) }}</span>
                        <span v-else class="text-muted">从未登录</span>
                    </template>
                </el-table-column>
                <el-table-column label="最后登录IP">
                    <template #default="scope">
                        <span v-if="scope.row.last_login_ip">{{ scope.row.last_login_ip }}</span>
                        <span v-else class="text-muted">-</span>
                    </template>
                </el-table-column>
                <el-table-column label="创建时间" prop="created_at" />
                <el-table-column label="操作" align="right" width="260">
                    <template #default="scope">
                        <el-button size="small" @click="updateAdmin(scope.row)">编辑</el-button>
                        <el-button v-if="scope.row.name === currentAdmin" size="small" type="warning" @click="showChangePassword">改密码</el-button>
                        <el-button size="small" type="danger" @click="deleteAdmin(scope.row)">删除</el-button>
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
                    @current-change="handleCurrentChange"
                />
            </div>
        </div>

        <!-- 系统账户 -->
        <div v-else>
            <div class="toolbar">
                <el-input v-model="systemSearch" size="small" placeholder="搜索用户名" class="input" clearable @clear="doSystemSearch" @keyup.enter="doSystemSearch" />
                <el-button size="small" type="success" @click="doSystemSearch">搜索</el-button>
                <el-button size="small" type="primary" @click="addAccount">创建用户</el-button>
                <template v-if="systemSelection.length > 0">
                    <span class="selected-hint">已选 {{ systemSelection.length }} 项</span>
                    <el-button size="small" type="danger" @click="batchDelete">批量删除</el-button>
                    <el-button size="small" type="warning" @click="batchLock">批量锁定</el-button>
                    <el-button size="small" type="success" @click="batchUnlock">批量解锁</el-button>
                </template>
            </div>
            <el-table :data="systemTableData" @selection-change="onSystemSelectionChange" ref="systemTableRef">
                <el-table-column type="selection" width="40" />
                <el-table-column label="用户名" prop="username">
                    <template #default="scope">
                        <span class="name">{{ scope.row.username }}</span>
                        <el-tag size="small" type="warning" v-if="scope.row.username === currentAccount">当前用户</el-tag>
                    </template>
                </el-table-column>
                <el-table-column label="全名或注释" prop="full_name" />
                <el-table-column label="主目录" prop="home_dir" />
                <el-table-column label="状态" width="80">
                    <template #default="scope">
                        <el-tag v-if="scope.row.locked" type="danger" size="small">已锁定</el-tag>
                        <el-tag v-else type="success" size="small">正常</el-tag>
                    </template>
                </el-table-column>
                <el-table-column label="操作" align="right" width="200">
                    <template #default="scope">
                        <el-button size="small" @click="showDetail(scope.row)">详情</el-button>
                        <el-button size="small" @click="editAccount(scope.row)">编辑</el-button>
                        <el-button size="small" type="danger" @click="deleteAccount(scope.row)">删除</el-button>
                    </template>
                </el-table-column>
            </el-table>
            <div class="pagination">
                <el-pagination
                    background
                    layout="prev, pager, next"
                    :total="systemTotal"
                    :page-size="systemLimit"
                    :current-page="systemPage"
                    @current-change="handleSystemCurrentChange"
                />
            </div>
        </div>

        <!-- 新增管理员对话框 -->
        <el-dialog v-model="adminCreateVisible" title="新增管理员" width="500">
            <el-form :model="formAdmin" label-width="auto">
                <el-form-item label="用户名" required>
                    <el-input v-model="formAdmin.username" placeholder="仅支持英文名称和数字" @input="handleInput" />
                </el-form-item>
                <el-form-item label="登录密码" required>
                    <el-input v-model="formAdmin.password" type="password" show-password placeholder="至少6位" />
                </el-form-item>
                <el-form-item label="确认密码" required>
                    <el-input v-model="formAdmin.confirmPassword" type="password" show-password />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="adminCreateVisible = false">取消</el-button>
                <el-button type="primary" :loading="adminCreateLoading" @click="adminCreateSubmit">提交</el-button>
            </template>
        </el-dialog>

        <!-- 编辑管理员对话框 -->
        <el-dialog v-model="adminUpdateVisible" title="编辑管理员" width="500">
            <el-form :model="formAdmin" label-width="auto">
                <el-form-item label="用户名" required>
                    <el-input v-model="formAdmin.username" placeholder="仅支持英文名称和数字" @input="handleInput" />
                </el-form-item>
                <el-form-item label="新密码">
                    <el-input v-model="formAdmin.password" type="password" show-password placeholder="留空则不修改密码，填写则至少6位" />
                </el-form-item>
                <el-form-item v-if="formAdmin.password" label="确认新密码">
                    <el-input v-model="formAdmin.confirmPassword" type="password" show-password />
                </el-form-item>
                <el-divider v-if="formAdmin.isLocked" />
                <el-form-item v-if="formAdmin.isLocked" label="账户状态">
                    <el-tag type="danger" size="small">已锁定</el-tag>
                    <el-button size="small" type="warning" style="margin-left:12px" @click="formAdmin.unlock = true; formAdmin.isLocked = false">解锁此账户</el-button>
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="adminUpdateVisible = false">取消</el-button>
                <el-button type="primary" :loading="adminUpdateLoading" @click="adminUpdateSubmit">提交</el-button>
            </template>
        </el-dialog>

        <!-- 修改我的密码对话框 -->
        <el-dialog v-model="changePasswordVisible" title="修改我的密码" width="500">
            <el-form :model="formChangePassword" label-width="auto">
                <el-form-item label="旧密码" required>
                    <el-input v-model="formChangePassword.old_password" type="password" show-password />
                </el-form-item>
                <el-form-item label="新密码" required>
                    <el-input v-model="formChangePassword.new_password" type="password" show-password placeholder="至少6位" />
                </el-form-item>
                <el-form-item label="确认新密码" required>
                    <el-input v-model="formChangePassword.confirm_password" type="password" show-password />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="changePasswordVisible = false">取消</el-button>
                <el-button type="primary" :loading="changePasswordLoading" @click="changePasswordSubmit">提交</el-button>
            </template>
        </el-dialog>

        <!-- 新增系统账户对话框 -->
        <el-dialog v-model="accountCreateVisible" title="新增系统账户" width="500">
            <el-form :model="formAccount" label-width="auto">
                <el-form-item label="用户名" required>
                    <el-input v-model="formAccount.username" placeholder="仅支持小写字母和数字" @input="handleAccountInput" />
                </el-form-item>
                <el-form-item label="全名 / 注释">
                    <el-input v-model="formAccount.display_name" placeholder="用户全名或注释，留空则使用用户名" />
                </el-form-item>
                <el-form-item label="密码">
                    <el-input v-model="formAccount.password" type="password" show-password placeholder="留空则随机生成(Linux下将锁定账户)" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="accountCreateVisible = false">取消</el-button>
                <el-button type="primary" :loading="accountCreateLoading" @click="accountCreateSubmit">提交</el-button>
            </template>
        </el-dialog>

        <!-- 编辑系统账户对话框 -->
        <el-dialog v-model="accountEditVisible" title="编辑系统账户" width="500">
            <el-form :model="formAccountEdit" label-width="auto">
                <el-form-item label="用户名">
                    <el-input :model-value="editingUsername" disabled />
                </el-form-item>
                <el-form-item label="全名 / 注释">
                    <el-input v-model="formAccountEdit.full_name" placeholder="用户全名或注释" />
                </el-form-item>
                <el-form-item label="新密码">
                    <el-input v-model="formAccountEdit.password" type="password" show-password placeholder="留空则不修改" />
                </el-form-item>
                <el-form-item label="账户状态">
                    <el-switch
                        v-model="formAccountEdit.unlocked"
                        active-text="解锁"
                        inactive-text="锁定"
                        :active-value="true"
                        :inactive-value="false"
                    />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="accountEditVisible = false">取消</el-button>
                <el-button type="primary" :loading="accountEditLoading" @click="accountEditSubmit">提交</el-button>
            </template>
        </el-dialog>

        <!-- 系统账户详情 Drawer -->
        <el-drawer v-model="drawerVisible" title="系统账户详情" size="420">
            <template v-if="drawerUser">
                <el-descriptions :column="1" border>
                    <el-descriptions-item label="用户名">{{ drawerUser.username }}</el-descriptions-item>
                    <el-descriptions-item label="UID">{{ drawerUser.uid }}</el-descriptions-item>
                    <el-descriptions-item label="GID">{{ drawerUser.gid }}</el-descriptions-item>
                    <el-descriptions-item label="全名">{{ drawerUser.full_name }}</el-descriptions-item>
                    <el-descriptions-item label="主目录">{{ drawerUser.home_dir }}</el-descriptions-item>
                    <el-descriptions-item label="Shell">{{ drawerUser.shell }}</el-descriptions-item>
                    <el-descriptions-item label="账户状态">
                        <el-tag v-if="drawerUser.locked" type="danger">已锁定</el-tag>
                        <el-tag v-else type="success">正常</el-tag>
                    </el-descriptions-item>
                    <el-descriptions-item label="用户组">
                        <div class="group-manager">
                            <div class="group-tags">
                                <el-tag
                                    v-for="g in drawerGroups"
                                    :key="g"
                                    size="small"
                                    closable
                                    class="group-tag"
                                    @close="removeGroup(g)"
                                >{{ g }}</el-tag>
                                <span v-if="drawerGroups.length === 0" class="text-muted">无</span>
                            </div>
                            <div class="group-add">
                                <el-input v-model="newGroupName" size="small" placeholder="输入组名" class="group-input" @keyup.enter="addGroup" />
                                <el-button size="small" type="primary" @click="addGroup" :loading="groupLoading">添加</el-button>
                            </div>
                        </div>
                    </el-descriptions-item>
                </el-descriptions>
            </template>
        </el-drawer>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage, ElMessageBox } from 'element-plus';

const tab = ref('admin');
const loading = ref(false);

// 管理员账户状态
const tableData = ref([]);
const page = ref(1);
const limit = ref(10);
const total = ref(0);
const adminCreateVisible = ref(false);
const adminCreateLoading = ref(false);
const adminUpdateVisible = ref(false);
const adminUpdateLoading = ref(false);
const adminId = ref(0);
const search = ref({ name: '' });

// 修改密码状态
const changePasswordVisible = ref(false);
const changePasswordLoading = ref(false);

// 系统账户状态
const systemTableData = ref([]);
const systemPage = ref(1);
const systemLimit = ref(20);
const systemTotal = ref(0);
const systemSearch = ref('');
const systemSelection = ref([]);
const systemTableRef = ref(null);
const accountCreateVisible = ref(false);
const accountCreateLoading = ref(false);
const accountEditVisible = ref(false);
const accountEditLoading = ref(false);
const editingUsername = ref('');
const originalLocked = ref(false);
const currentAccount = ref('');
const currentAdmin = ref('');

// 详情 Drawer
const drawerVisible = ref(false);
const drawerUser = ref(null);
const drawerGroups = ref([]);
const newGroupName = ref('');
const groupLoading = ref(false);

const formAdmin = ref({
    username: '',
    password: '',
    confirmPassword: '',
    isLocked: false,
    unlock: false
});

const formChangePassword = ref({
    old_password: '',
    new_password: '',
    confirm_password: ''
});

const formAccount = ref({
    username: '',
    display_name: '',
    password: ''
});

const formAccountEdit = ref({
    full_name: '',
    password: '',
    unlocked: true
});

// ========== 工具函数 ==========

const relativeTime = (dateStr) => {
    if (!dateStr) return '从未登录';
    const date = new Date(dateStr.replace(' ', 'T'));
    const now = new Date();
    const diff = now - date;
    const minutes = Math.floor(diff / 60000);
    if (minutes < 1) return '刚刚';
    if (minutes < 60) return `${minutes}分钟前`;
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return `${hours}小时前`;
    const days = Math.floor(hours / 24);
    if (days < 30) return `${days}天前`;
    return dateStr;
};

// ========== 通用 ==========

const doSearch = () => {
    page.value = 1;
    systemPage.value = 1;
    getList();
};

const getList = () => {
    loading.value = true;
    if (tab.value === 'admin') {
        api.get('/api/user/list', {
            ...search.value,
            offset: (page.value - 1) * limit.value,
            limit: limit.value
        }).then(res => {
            total.value = res.total;
            tableData.value = res.list;
        }).catch(() => {}).finally(() => {
            loading.value = false;
        });
    } else {
        api.get('/api/account/list', {
            offset: (systemPage.value - 1) * systemLimit.value,
            limit: systemLimit.value,
            search: systemSearch.value
        }).then(res => {
            systemTotal.value = res.total;
            systemTableData.value = res.list || [];
            systemSelection.value = [];
        }).catch(() => {}).finally(() => {
            loading.value = false;
        });
    }
};

const getCurrentSystemUser = () => {
    api.get('/api/account/current').then(res => {
        currentAccount.value = res.username;
    }).catch(() => {});
};

const getCurrentAdmin = () => {
    api.get('/api/user').then(res => {
        currentAdmin.value = res.name;
    }).catch(() => {});
};

// ========== 管理员账户 ==========

const handleInput = value => {
    formAdmin.value.username = value.replace(/[^a-zA-Z0-9]/g, '');
};

const handleCurrentChange = value => {
    page.value = value;
    getList();
};

const addAdmin = () => {
    adminCreateVisible.value = true;
    formAdmin.value = { username: '', password: '', confirmPassword: '', isLocked: false, unlock: false };
};

const adminCreateSubmit = () => {
    if (!formAdmin.value.username || !formAdmin.value.password) {
        ElMessage.warning('请填写用户名和密码');
        return;
    }
    if (formAdmin.value.password.length < 6) {
        ElMessage.warning('密码长度不能少于6位');
        return;
    }
    if (formAdmin.value.password !== formAdmin.value.confirmPassword) {
        ElMessage.warning('两次输入的密码不一致');
        return;
    }
    adminCreateLoading.value = true;
    api.post('/api/user', {
        username: formAdmin.value.username,
        password: formAdmin.value.password
    }).then(() => {
        ElMessage.success('添加成功');
        adminCreateVisible.value = false;
        getList();
    }).catch((err) => {
        const msg = err?.response?.data?.error || err?.message || '创建失败';
        ElMessage.error(msg);
    }).finally(() => {
        adminCreateLoading.value = false;
    });
};

const updateAdmin = row => {
    adminUpdateVisible.value = true;
    adminId.value = row.id;
    formAdmin.value = {
        username: row.name,
        password: '',
        confirmPassword: '',
        isLocked: !!row.locked,
        unlock: false
    };
};

const adminUpdateSubmit = () => {
    if (!formAdmin.value.username) {
        ElMessage.warning('用户名不能为空');
        return;
    }
    if (formAdmin.value.password && formAdmin.value.password !== formAdmin.value.confirmPassword) {
        ElMessage.warning('两次输入的新密码不一致');
        return;
    }
    adminUpdateLoading.value = true;
    const body = {
        username: formAdmin.value.username,
        password: formAdmin.value.password,
    };
    if (formAdmin.value.unlock) {
        body.unlock = true;
    }
    api.put('/api/user/' + adminId.value, body).then(() => {
        ElMessage.success('修改成功');
        adminUpdateVisible.value = false;
        getList();
    }).catch((err) => {
        const msg = err?.response?.data?.error || err?.message || '修改失败';
        ElMessage.error(msg);
    }).finally(() => {
        adminUpdateLoading.value = false;
    });
};

const deleteAdmin = row => {
    ElMessageBox.confirm('确定删除此管理员账户？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/user/' + row.id).then(() => {
            ElMessage.success('删除成功');
            getList();
        }).catch((err) => {
            const msg = err?.response?.data?.error || err?.message || '删除失败';
            ElMessage.error(msg);
        });
    });
};

// ========== 修改我的密码 ==========

const showChangePassword = () => {
    formChangePassword.value = { old_password: '', new_password: '', confirm_password: '' };
    changePasswordVisible.value = true;
};

const changePasswordSubmit = () => {
    if (!formChangePassword.value.old_password || !formChangePassword.value.new_password) {
        ElMessage.warning('请填写旧密码和新密码');
        return;
    }
    if (formChangePassword.value.new_password !== formChangePassword.value.confirm_password) {
        ElMessage.warning('两次输入的新密码不一致');
        return;
    }
    changePasswordLoading.value = true;
    api.put('/api/user/password', {
        old_password: formChangePassword.value.old_password,
        new_password: formChangePassword.value.new_password
    }).then(() => {
        ElMessage.success('密码修改成功');
        changePasswordVisible.value = false;
    }).catch((err) => {
        const msg = err?.response?.data?.error || err?.message || '修改失败';
        ElMessage.error(msg);
    }).finally(() => {
        changePasswordLoading.value = false;
    });
};

// ========== 系统账户 ==========

const handleAccountInput = value => {
    formAccount.value.username = value.replace(/[^a-z0-9]/g, '');
};

const handleSystemCurrentChange = value => {
    systemPage.value = value;
    getList();
};

const doSystemSearch = () => {
    systemPage.value = 1;
    getList();
};

const addAccount = () => {
    accountCreateVisible.value = true;
    formAccount.value = { username: '', display_name: '', password: '' };
};

const accountCreateSubmit = () => {
    if (!formAccount.value.username) {
        ElMessage.warning('请填写用户名');
        return;
    }
    accountCreateLoading.value = true;
    const body = { username: formAccount.value.username };
    if (formAccount.value.display_name) {
        body.display_name = formAccount.value.display_name;
    }
    if (formAccount.value.password) {
        body.password = formAccount.value.password;
    }
    api.post('/api/account', body).then(res => {
        if (res.password) {
            ElMessageBox.alert('密码: ' + res.password, '账户创建成功', {
                confirmButtonText: '我已记录密码',
                type: 'success',
            });
        } else {
            ElMessage.success('添加成功');
        }
        accountCreateVisible.value = false;
        getList();
    }).catch(() => {}).finally(() => {
        accountCreateLoading.value = false;
    });
};

const editAccount = row => {
    editingUsername.value = row.username;
    originalLocked.value = row.locked === true;
    formAccountEdit.value = {
        full_name: row.full_name || '',
        password: '',
        unlocked: !originalLocked.value
    };
    accountEditVisible.value = true;
};

const accountEditSubmit = () => {
    accountEditLoading.value = true;
    const body = {};
    if (formAccountEdit.value.full_name !== '') {
        body.display_name = formAccountEdit.value.full_name;
    }
    if (formAccountEdit.value.password !== '') {
        body.password = formAccountEdit.value.password;
    }
    const newLocked = !formAccountEdit.value.unlocked;
    if (newLocked !== originalLocked.value) {
        body.locked = newLocked;
    }

    api.put('/api/account/' + editingUsername.value, body).then(() => {
        ElMessage.success('修改成功');
        accountEditVisible.value = false;
        getList();
    }).catch(() => {}).finally(() => {
        accountEditLoading.value = false;
    });
};

const deleteAccount = row => {
    ElMessageBox.confirm('确定删除此系统账户？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/account/' + row.username).then(() => {
            ElMessage.success('删除成功');
            getList();
        }).catch(() => {});
    });
};

// ========== 系统账户详情 ==========

const showDetail = row => {
    api.get('/api/account/info/' + row.username).then(res => {
        drawerUser.value = res;
        drawerGroups.value = res.groups || [];
        drawerVisible.value = true;
    }).catch(() => {});
};

const addGroup = () => {
    const name = newGroupName.value;
    if (!name) return;
    groupLoading.value = true;
    api.post('/api/account/' + drawerUser.value.username + '/groups', {
        group: name
    }).then(() => {
        drawerGroups.value = [...drawerGroups.value, name];
        newGroupName.value = '';
        ElMessage.success('已添加到组');
    }).catch(() => {
        ElMessage.error('添加组失败');
    }).finally(() => {
        groupLoading.value = false;
    });
};

const removeGroup = group => {
    ElMessageBox.confirm(`确定将用户从组 ${group} 中移除？`, '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        const prev = [...drawerGroups.value];
        drawerGroups.value = prev.filter(g => g !== group);
        api.delete('/api/account/' + drawerUser.value.username + '/groups/' + group).then(() => {
            ElMessage.success('已从组移除');
        }).catch(() => {
            drawerGroups.value = prev;
            ElMessage.error('移除组失败');
        });
    }).catch(() => {});
};

// ========== 批量操作 ==========

const onSystemSelectionChange = selection => {
    systemSelection.value = selection.map(s => s.username);
};

const batchAction = (action, label) => {
    if (systemSelection.value.length === 0) {
        ElMessage.warning('请先选择用户');
        return;
    }
    ElMessageBox.confirm(`确定${label}选中的 ${systemSelection.value.length} 个用户？`, '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.post('/api/account/batch', {
            action,
            usernames: systemSelection.value
        }).then(res => {
            if (res.failed && res.failed.length > 0) {
                ElMessage.warning('部分操作失败: ' + res.failed.join(', '));
            } else {
                ElMessage.success('操作成功');
            }
            getList();
        }).catch(() => {});
    });
};

const batchDelete = () => batchAction('delete', '删除');
const batchLock = () => batchAction('lock', '锁定');
const batchUnlock = () => batchAction('unlock', '解锁');

// ========== 初始化 ==========

getList();
getCurrentSystemUser();
getCurrentAdmin();
</script>

<style lang="less" scoped>
.toolbar {
    margin-bottom: 12px;
    display: flex;
    align-items: center;
    gap: 8px;
}
.selected-hint {
    font-size: 13px;
    color: #666;
    margin-right: 4px;
}
.pagination {
    display: flex;
    justify-content: center;
    margin: 30px 0;
}
.input {
    width: 200px;
    margin-right: 5px;
}
.name {
    margin-right: 10px;
}
.text-muted {
    color: #bbb;
}
.group-manager {
    width: 100%;
}
.group-tags {
    margin-bottom: 8px;
}
.group-tag {
    margin: 2px;
}
.group-add {
    display: flex;
    gap: 6px;
}
.group-input {
    width: 140px;
}
</style>
