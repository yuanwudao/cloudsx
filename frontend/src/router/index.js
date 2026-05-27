import { createRouter, createWebHistory } from 'vue-router';
import Cookies from 'js-cookie';

const getBasePath = () => {
    const pathname = window.location.pathname;
    const basePath = pathname.substring(0, pathname.lastIndexOf('/') + 1);

    return basePath;
};

const routes = [
    {
        path: '/',
        component: () => import('@/views/Layout.vue'),
        children: [
            {
                path: '',
                name: 'Home',
                component: () => import('@/views/Home.vue'),
                meta: {
                    requireAuth: true,
                    title: '概览'
                }
            },
            {
                path: 'web',
                name: 'Web',
                component: () => import('@/views/Web.vue'),
                meta: {
                    requireAuth: true,
                    title: '网站'
                }
            },
            {
                path: 'ftp',
                name: 'Ftp',
                component: () => import('@/views/Ftp.vue'),
                meta: {
                    requireAuth: true,
                    title: 'FTP'
                }
            },
            {
                path: 'database',
                name: 'Database',
                component: () => import('@/views/Database.vue'),
                meta: {
                    requireAuth: true,
                    title: '数据库'
                }
            },
            {
            {
                path: 'software',
                name: 'Software',
                component: () => import('@/views/Software.vue'),
                meta: {
                    requireAuth: true,
                    title: '软件'
                }
            },
                path: 'docker',
                name: 'Docker',
                component: () => import('@/views/Docker.vue'),
                meta: {
                    requireAuth: true,
                    title: '容器'
                }
            },
            {
                path: 'monitor',
                name: 'Monitor',
                component: () => import('@/views/Monitor.vue'),
                meta: {
                    requireAuth: true,
                    title: '监控'
                }
            },
            {
                path: 'security',
                name: 'Security',
                component: () => import('@/views/Security.vue'),
                meta: {
                    requireAuth: true,
                    title: '安全组'
                }
            },
            {
                path: 'file',
                name: 'File',
                component: () => import('@/views/File.vue'),
                meta: {
                    requireAuth: true,
                    title: '文件'
                }
            },
            {
                path: 'log',
                name: 'Log',
                component: () => import('@/views/Log.vue'),
                meta: {
                    requireAuth: true,
                    title: '日志'
                }
            },
            {
                path: 'account',
                name: 'Account',
                component: () => import('@/views/Account.vue'),
                meta: {
                    requireAuth: true,
                    title: '账户'
                }
            },
            {
                path: 'terminal',
                name: 'Terminal',
                component: () => import('@/views/Terminal.vue'),
                meta: {
                    requireAuth: true,
                    title: '终端'
                }
            },
            {
                path: 'crontab',
                name: 'Crontab',
                component: () => import('@/views/Crontab.vue'),
                meta: {
                    requireAuth: true,
                    title: '计划任务'
                }
            },
            {
                path: 'plugin',
                name: 'Plugin',
                component: () => import('@/views/Plugin.vue'),
                meta: {
                    requireAuth: true,
                    title: '插件'
                }
            },
            {
                path: 'config',
                name: 'Config',
                component: () => import('@/views/Config.vue'),
                meta: {
                    requireAuth: true,
                    title: '设置'
                }
            },
        ]
    },
    {
        path: '/login',
        name: 'Login',
        component: () => import('@/views/Login.vue'),
        meta: {
            title: '管理员登录'
        }
    },
    {
        path: '/404',
        name: 'NotFound',
        component: () => import('@/views/NotFound.vue'),
        meta: {
            title: '此页面不存在'
        }
    },
    {
        path: '/:pathMatch(.*)*',
        redirect: '/404'
    }
];

const router = createRouter({
    history: createWebHistory(getBasePath()),
    routes
});

router.beforeEach((to, from, next) => {
    if (to.meta.title) {
        document.title = to.meta.title
    }

    if(to.path !== '/login' && to.meta.requireAuth && typeof Cookies.get('Authorization') == 'undefined'){
        return next({ name: 'Login' })
    }else{
        next()
    }
})

export default router;