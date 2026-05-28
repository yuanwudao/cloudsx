import { ElMessage } from 'element-plus';
import axios from 'axios'
import router from '../router';

let isRefreshing = false;
let refreshSubscribers = [];

function getCookie(name) {
    const match = document.cookie.match(new RegExp('(^| )' + name + '=([^;]+)'));
    return match ? decodeURIComponent(match[2]) : null;
}

function setAuthCookie(name, value, expiresDate) {
    const parts = [
        name + '=' + encodeURIComponent(value),
        'expires=' + expiresDate.toUTCString(),
        'path=/'
    ];
    if (window.location.protocol === 'https:') {
        parts.push('secure');
    }
    document.cookie = parts.join('; ');
}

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
    const refreshToken = getCookie('RefreshToken');
    if (!refreshToken) {
        return null;
    }
    const res = await axios.post(getBaseUrl() + '/api/user/refresh', {
        refresh_token: refreshToken
    });
    const newAuth = 'Bearer ' + res.data.token;
    setAuthCookie('Authorization', newAuth, new Date(res.data.expires_at * 1000));
    setAuthCookie('RefreshToken', res.data.refresh_token, new Date(res.data.expires_at * 1000 + 7 * 24 * 3600 * 1000));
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
        document.cookie = 'Authorization=; expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/';
        document.cookie = 'RefreshToken=; expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/';
        router.push('/login');
        reject(refreshErr);
    }
};

const doRequest = (method, url, params, timeout) => {
    if (!params) {
        params = {};
    }

    let authorization = getCookie('Authorization');

    const instance = axios.create({
        baseURL: getBaseUrl(),
        timeout: timeout || 30000,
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

            reject(error)
        })
    });
}

const doDownload = (url) => {
    let config = {
        method: 'post',
        url,
        headers: { Authorization: getCookie('Authorization') },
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
    get: (url, params, timeout) => doRequest('get', url, params, timeout),
    post: (url, params, timeout) => doRequest('post', url, params, timeout),
    put: (url, params, timeout) => doRequest('put', url, params, timeout),
    delete: (url, params, timeout) => doRequest('delete', url, params, timeout),
    download: (url) => doDownload(url)
}
