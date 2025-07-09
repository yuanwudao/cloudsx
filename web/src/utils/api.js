import CryptoJS from 'crypto-js'
import qs from 'qs'
import axios from 'axios'
import Cookies from 'js-cookie'
import { useRouter } from 'vue-router';

export default (url,params) => {
    if(!params){
        params = {};
    }
    
    let nowDate = new Date()
    let dateTime = nowDate.toUTCString()
    let SecretId = 'AKID7JzubIQjNmy0edU40eH2slymyjfN6DN0JY0'
    let SecretKey = 'IQtwE6is1f9nj75bx6Xcb7kGskv62Fic214mzc6Y'
    let source = 'shop'
    let auth = 'hmac id="' + SecretId + '", algorithm="hmac-sha1", headers="x-date source", signature="'
    let signStr = 'x-date: ' + dateTime + '\n' + 'source: ' + source
    let sign = CryptoJS.HmacSHA1(signStr, SecretKey)
    let AccessToken = Cookies.get('AccessToken')
    let baseUrl = 'http://service-o0mqnadh-1251116573.sh.apigw.tencentcs.com'

    sign = CryptoJS.enc.Base64.stringify(sign)
    sign = auth + sign + '"'

    if (import.meta.env.MODE === 'development') {
        baseUrl = '/api'
    }

    let instance = axios.create({
        baseURL: baseUrl,
        timeout: 10000,
        headers: {
            Source: source,
            'X-Date': dateTime,
            Authorization: sign,
            ShopToken: AccessToken
        },
        withCredentials: true,
    })
    
    return new Promise((resolve, reject) => {
        instance.post(url, qs.stringify(params)).then(function (response) {
            let status = response.status
            let data = response.data
            let router = useRouter()

            if (status != 200) {
                console.log('请求失败，状态码：' + status)
            }

            if (data.code == 10036) {
                router.push('/login');
            }

            resolve(data)
        }).catch(function (error) {
            reject(error)
        })
    });
}