<template>
    <el-card v-loading="loading">
        <el-table :data="tableData">
            <el-table-column prop="Name" label="任务名称" />
            <el-table-column prop="Description" label="任务描述" />
            <el-table-column prop="Command" label="执行命令" />
            <el-table-column prop="Schedule" label="执行计划" />
            <el-table-column label="操作" width="160">
                <template #header>
                    <el-button type="primary" size="small" @click="addTask">新增</el-button>
                </template>
                <template #default="scope">
                    <el-button type="primary" size="small" @click="editTask(scope.row)">编辑</el-button>
                    <el-button type="danger" size="small" @click="delTask(scope.row.Name)">删除</el-button>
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
        <el-dialog v-model="dialogVisible" :title="isEditing ? '编辑定时任务' : '新增定时任务'" width="500" @close="resetForm">
            <el-form ref="formRef" :model="form" :rules="rules" label-width="auto">
                <el-form-item label="任务名称" required>
                    <el-input v-model="form.name" placeholder="仅支持英文名称和数字且不能重复" :disabled="isEditing" @input="handleInput" />
                </el-form-item>
                <el-form-item label="任务描述" required>
                    <el-input v-model="form.des" />
                </el-form-item>
                <el-form-item label="执行命令" required>
                    <el-input v-model="form.command" />
                </el-form-item>
                <el-form-item label="执行计划" prop="schedule" required>
                    <el-input v-model="form.schedule" placeholder="请输入Crontab表达式，如* * * * *" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="dialogVisible = false">取消</el-button>
                <el-button type="primary" @click="onSubmit">提交</el-button>
            </template>
        </el-dialog>
    </el-card>
</template>

<script setup>
import { ref } from 'vue';
import api from '@/utils/api.js';
import { ElMessage,ElMessageBox } from 'element-plus';

const tableData = ref([]);
const total = ref(0);
const limit = ref(10);
const loading = ref(false);
const page = ref(1);
const dialogVisible = ref(false);
const formRef = ref(null);
const isEditing = ref(false);
const editingName = ref('');
const form = ref({
    name: '',
    des: '',
    command: '',
    schedule: ''
});

const crontabRegex = /^(\*|(\d+(-\d+)?)(,\d+(-\d+)?)*)(\/\d+)?\s+(\*|(\d+(-\d+)?)(,\d+(-\d+)?)*)(\/\d+)?\s+(\*|(\d+(-\d+)?)(,\d+(-\d+)?)*)(\/\d+)?\s+(\*|(\d+(-\d+)?)(,\d+(-\d+)?)*)(\/\d+)?\s+(\*|(\d+(-\d+)?)(,\d+(-\d+)?)*)(\/\d+)?$/

const validateField = (field, min, max) => {
    if (field === '*') return true

    if (field.includes('/')) {
        const [base, interval] = field.split('/')
        if (base === '*') return !isNaN(Number(interval)) && Number(interval) > 0
        return validateField(base, min, max) && !isNaN(Number(interval)) && Number(interval) > 0
    }

    if (field.includes(',')) {
        const items = field.split(',')
        return items.every(item => validateField(item, min, max))
    }

    if (field.includes('-')) {
        const [start, end] = field.split('-').map(Number)
        return !isNaN(start) && !isNaN(end) && start >= min && end <= max && start <= end
    }

    const num = Number(field)
    return !isNaN(num) && num >= min && num <= max
}

const validateCrontab = (value) => {
    if (!value) return { valid: true, message: '' }

    if (!crontabRegex.test(value)) {
        return { valid: false, message: '格式错误：Crontab表达式应由5个字段组成' }
    }

    const parts = value.split(/\s+/)

    const validators = [
        { part: parts[0], min: 0, max: 59, name: '分钟' },
        { part: parts[1], min: 0, max: 23, name: '小时' },
        { part: parts[2], min: 1, max: 31, name: '日期' },
        { part: parts[3], min: 1, max: 12, name: '月份' },
        { part: parts[4], min: 0, max: 7, name: '星期' }
    ]

    for (const { part, min, max, name } of validators) {
        if (!validateField(part, min, max)) {
        return { valid: false, message: `${name}字段错误：范围超出允许值` }
        }
    }

    return { valid: true, message: '' }
}

const crontabValidator = (rule, value, callback) => {
    const { valid, message } = validateCrontab(value)

    if (valid) {
        callback()
    } else {
        callback(new Error(message))
    }
}

const rules = ref({
    schedule: [
        { required: true, message: '请输入Crontab表达式', validator: crontabValidator, trigger: ['blur', 'input', 'change'] }
    ]
});

const resetForm = () => {
    form.value = { name: '', des: '', command: '', schedule: '' }
    isEditing.value = false
    editingName.value = ''
    if (formRef.value) {
        formRef.value.resetFields()
    }
}

const delTask = name => {
    ElMessageBox.confirm('确定删除此定时任务？', '系统提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
    }).then(() => {
        api.delete('/api/crontab/' + name).then(res => {
            ElMessage.success('删除成功');
            getList();
        }).catch(() => {});
    });
}

const handleInput = value => {
    form.value.name = value.replace(/[^a-zA-Z0-9_]/g, '');
}

const onSubmit = () => {
    formRef.value.validate(valid => {
        if (valid) {
            if (isEditing.value) {
                api.put('/api/crontab/' + editingName.value, form.value).then(res => {
                    ElMessage.success('更新成功');
                    dialogVisible.value = false;
                    getList();
                }).catch(() => {})
            } else {
                api.post('/api/crontab', form.value).then(res => {
                    ElMessage.success('新增成功');
                    dialogVisible.value = false;
                    getList();
                }).catch(() => {})
            }
        }
    })
}

const addTask = () => {
    isEditing.value = false
    editingName.value = ''
    form.value = { name: '', des: '', command: '', schedule: '' }
    dialogVisible.value = true
}

const editTask = row => {
    isEditing.value = true
    editingName.value = row.Name
    form.value = {
        name: row.Name,
        des: row.Description,
        command: row.Command,
        schedule: row.Schedule
    }
    dialogVisible.value = true
}

const handleCurrentChange = value => {
    page.value = value;
    getList();
}

const getList = () => {
    loading.value = true;
    api.get('/api/crontab',{
        page: page.value,
        size: limit.value
    }).then(res => {
        total.value = res.total;
        tableData.value = res.list;
    }).catch(() => {}).finally(() => {
        loading.value = false;
    })
}

getList();
</script>

<style lang="less" scoped>
.pagination{
    display: flex;
    justify-content: center;
    margin:30px 0;
}
</style>
