<template>
    <div class="login">
        <div class="login_box">
            <div class="title">管理员登录</div>
            <el-form ref="formRef" :inline="true" :model="form" :rules="rules">
                <el-form-item prop="username">
                    <el-input v-model="form.username" placeholder="用户名" class="input" size="large"></el-input>
                </el-form-item>
                <el-form-item prop="password">
                    <el-input v-model="form.password" placeholder="登录密码" show-password class="input" size="large"></el-input>
                </el-form-item>
                <el-form-item>
                    <el-button type="primary" size="large" class="submit" @click="onSubmit">登录</el-button>
                </el-form-item>
            </el-form>
        </div>
    </div>
</template>

<script setup>
import Cookies from 'js-cookie';
import { ref } from 'vue';
import { ElMessage } from 'element-plus';
import { useRouter } from 'vue-router';
import api from '@/utils/api.js';

const router = useRouter();
const formRef = ref(null);
const form = ref({
    username: '',
    password: ''
});

const rules = ref({
    username: [
        { required: true, message: '请输入用户名', trigger: 'blur' },
    ],
    password: [
        { required: true, message: '请输入登录密码', trigger: 'blur' }
    ]
});

const onSubmit = () => {
    formRef.value.validate(valid => {
        if(valid){
            api.post('/api/user/account',form.value).then(res => {
                ElMessage.success('登录成功');

                const expiration = new Date();
                expiration.setTime(res.expires_at * 1000);
                const isSecure = window.location.protocol === 'https:';
                Cookies.set('Authorization', 'Bearer ' + res.token, {
                    expires: expiration,
                    secure: isSecure,
                    sameSite: 'strict',
                    path: '/'
                });

                if (res.refresh_token) {
                    const refreshExp = new Date(res.expires_at * 1000 + 7 * 24 * 3600 * 1000);
                    Cookies.set('RefreshToken', res.refresh_token, {
                        expires: refreshExp,
                        secure: isSecure,
                        sameSite: 'strict',
                        path: '/'
                    });
                }

                router.push({
                    path: '/'
                });
            });
        }
    });
}
</script>

<style lang="less" scoped>
.login{
    background:#1C2B36;
    height:100vh;
    overflow: hidden;

    .login_box{
        width:670px;
        margin:150px auto;

        .title{
            color:#fff;
            font-size:24px;
            line-height:50px;
        }

        .input{
            width:240px;
        }

        :deep(.el-form-item){
            margin-right: 5px;
        }
    }
}
</style>
