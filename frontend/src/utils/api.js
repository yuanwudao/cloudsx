import { ElMessage } from 'element-plus';
import axios from 'axios'
import Cookies from 'js-cookie'
import router from '../router';

let isRefreshing = false;
let refreshSubscribers = [];

const onRefreshed = (newToken) => {
    refreshSubscribers.forEach(cb => cb(newToken));
    refreshSubscribers = [];
};

const addRefreshSubscriber = (cb) => {
    refreshSubscribers.push(cb);
};

function getBaseUrl() {
    let baseUrl = `${window.location.protocol}//${window.location.host}`;
    if (import.meta.env.MODE === 'development') {
        baseUrl = `${window.location.protocol}//${window.location.hostname}:5106`;
    }
    return baseUrl;
}

const refreshAuthToken = async () => {
    const refreshToken = Cookies.get('RefreshToken');
    if (!refreshToken) {
        return null;
    }
    const res = await axios.post(getBaseUrl() + '/api/user/refresh', {
        refresh_token: refreshToken
    });
    const newAuth = 'Bearer ' + res.data.token;
    Cookies.set('Authorization', newAuth, {
        expires: new Date(res.data.expires_at * 1000),
        secure: true,
        sameSite: 'strict',
        path: '/'
    });
    Cookies.set('RefreshToken', res.data.refresh_token, {
        expires: new Date(res.data.expires_at * 1000 + 7 * 24 * 3600 * 1000),
        secure: true,
        sameSite: 'strict',
        path: '/'
    });
    return newAuth;
};

const handleTokenRefreshAndRetry = async (instance, requestConfig, resolve, reject, resolveFull = false) => {
    if (isRefreshing) {
        addRefreshSubscriber((newToken) => {
            if (!newToken) {
                router.push('/login');
                reject(new Error('token 刷新失败'));
                return;
            }
            requestConfig.headers.Authorization = newToken;
            instance(requestConfig).then(response => resolve(resolveFull ? response : response.data)).catch(reject);
        });
        return;
    }

    isRefreshing = true;
    try {
        const newAuth = await refreshAuthToken();
        if (!newAuth) {
            throw new Error('no refresh token');
        }
        isRefreshing = false;
        onRefreshed(newAuth);
        requestConfig.headers.Authorization = newAuth;
        instance(requestConfig).then(response => resolve(resolveFull ? response : response.data)).catch(reject);
    } catch (refreshErr) {
        isRefreshing = false;
        refreshSubscribers.forEach(cb => cb(null));
        refreshSubscribers = [];
        Cookies.remove('Authorization');
        Cookies.remove('RefreshToken');
        router.push('/login');
        reject(refreshErr);
    }
};

const doRequest = (method, url, params) => {
    if (!params) {
        params = {};
    }

    let authorization = Cookies.get('Authorization');

    const instance = axios.create({
        baseURL: getBaseUrl(),
        timeout: 30000,
        withCredentials: true,
    })

    return new Promise((resolve, reject) => {
        let requestConfig = {
            method,
            url,
            headers: {
                Authorization: authorization,
                'Content-Type': 'application/json'
            },
            params: method.toLowerCase() === 'get' ? params : undefined,
            data: method.toLowerCase() !== 'get' ? params : undefined
        };

        if (params instanceof FormData) {
            requestConfig.headers['Content-Type'] = 'multipart/form-data';
        } else if (method.toLowerCase() !== 'get') {
            requestConfig.data = JSON.stringify(params);
            requestConfig.headers['Content-Type'] = 'application/json';
        }

        instance(requestConfig).then(function (response) {
            let status = response.status
            let data = response.data

            if (status < 200 || status >= 300) {
                if (data.error) {
                    ElMessage.error(data.error);
                } else {
                    ElMessage.error('请求失败，状态码：' + status + '，请检查接口返回数据格式')
                }
                reject(data);
                return;
            }

            resolve(data)
        }).catch(async function (error) {
            if (error.response && error.response.status === 401) {
                await handleTokenRefreshAndRetry(instance, requestConfig, resolve, reject);
                return;
            }

            if (error.response && error.response.data && error.response.data.error) {
                ElMessage.error(error.response.data.error);
            } else {
                ElMessage.error(error.message);
            }

            reject(error)
        })
    });
}

const doDownload = (url) => {
    let config = {
        method: 'post',
        url,
        headers: { Authorization: Cookies.get('Authorization') },
        responseType: 'blob'
    };
    const instance = axios.create({ baseURL: getBaseUrl(), timeout: 300000, withCredentials: true });

    return new Promise((resolve, reject) => {
        instance(config).then(response => {
            if (response.status < 200 || response.status >= 300) {
                reject(new Error('下载失败'));
                return;
            }
            resolve(response);
        }).catch(async error => {
            if (error.response && error.response.status === 401) {
                await handleTokenRefreshAndRetry(instance, config, resolve, reject, true);
                return;
            }
            reject(error);
        });
    });
}

export default {
    get: (url, params) => doRequest('get', url, params),
    post: (url, params) => doRequest('post', url, params),
    put: (url, params) => doRequest('put', url, params),
    delete: (url, params) => doRequest('delete', url, params),
    download: (url) => doDownload(url)
}
