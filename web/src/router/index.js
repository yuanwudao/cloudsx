import { createRouter, createWebHistory } from 'vue-router';
import Cookies from 'js-cookie';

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
                    requireAuth: true
                }
            },
        ]
    },
    {
        path: '/login',
        name: 'Login',
        component: () => import('@/views/Login.vue')
    },
    {
        path: '/404',
        name: 'NotFound',
        component: () => import('@/views/NotFound.vue')
    },
    {
        path: '/:pathMatch(.*)*',
        redirect: '/404'
    }
];

const router = createRouter({
    history: createWebHistory(),
    routes
});

router.beforeEach((to, from) => {
    if (to.meta.title) {
        document.title = to.meta.title
    }
    
    if (to.meta.requireAuth && typeof Cookies.get('AccessToken') == 'undefined'){
        return { name: 'Login' }
    }
})

export default router;