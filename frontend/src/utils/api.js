import { ElMessage } from 'element-plus';
import qs from 'qs'
import axios from 'axios'
import Cookies from 'js-cookie'
import router from '../router';

const doRequest = (method, url,params) => {
    if(!params){
        params = {};
    }
    
    let authorization = Cookies.get('Authorization')
    let baseUrl = `${window.location.protocol}//${window.location.host}`

    if (import.meta.env.MODE === 'development') {
        baseUrl = `${window.location.protocol}//${window.location.hostname}:5106`;
    }

    let instance = axios.create({
        baseURL: baseUrl,
        timeout: 10000,
        headers: {
            Authorization: authorization,
            'Content-Type': 'application/json'
        },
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
            // let contentType = response.headers.get('content-type');
            // console.log(contentType);
            if (status == 401) {
                router.push('/login');
            }

            if (status != 200) {
                if(data.error){
                    ElMessage.error(data.error);
                }else{
                    ElMessage.error('请求失败，状态码：' + status + '，请检查接口返回数据格式')
                }
            }
            
            resolve(data)
        }).catch(function (error) {
            if(error.response && error.response.status && error.response.status == 401){
                router.push('/login');
            }
            
            if(error.response && error.response.data && error.response.data.error){
                ElMessage.error(error.response.data.error);
            }else{
                ElMessage.error(error.message);
            }
            
            reject(error)
        })
    });
}

export default {
    get: (url,params) => doRequest('get',url,params),
    post: (url, params) => doRequest('post', url, params),
    put: (url, params) => doRequest('put', url, params),
    delete: (url, params) => doRequest('delete', url, params)
}