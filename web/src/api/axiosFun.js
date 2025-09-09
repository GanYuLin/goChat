import axios from 'axios';

// 配置axios基础URL
const axiosInstance = axios.create({
  baseURL: 'http://localhost:8092'
});

// 响应拦截器 - 处理token过期
axiosInstance.interceptors.response.use(
  (response) => {
    return response;
  },
  (error) => {
    if (error.response && error.response.data) {
      const { code, message } = error.response.data;
      
      // 处理token过期或无效的情况
      if (code === '10003' || code === 401 || code === 10003 || 
          message?.includes('token') || message?.includes('Token') ||
          message?.includes('登录') || message?.includes('认证') ||
          message?.includes('unauthorized') || message?.includes('Unauthorized')) {
        
        console.log('检测到token过期，清除本地数据');
        
        // 清除本地存储的所有认证相关数据
        localStorage.removeItem('auth_token');
        localStorage.removeItem('logintoken');
        localStorage.removeItem('user_data');
        localStorage.removeItem('user');
        localStorage.removeItem('device_id');
        sessionStorage.clear(); // 清除会话存储
        
        // 触发全局token过期事件
        const event = new CustomEvent('tokenExpired', {
          detail: { code, message }
        });
        window.dispatchEvent(event);
        
        // 如果在浏览器环境中，尝试跳转到登录页面
        if (typeof window !== 'undefined' && window.location) {
          // 延迟一下执行，确保事件能被监听到
          setTimeout(() => {
            // 如果当前不在登录页面，则跳转
            if (!window.location.pathname.includes('/login')) {
              window.location.href = '/login';
            }
          }, 100);
        }
      }
    }
    return Promise.reject(error);
  }
);

// 登录请求方法
const loginreq = (method, url, params) => {
    return axiosInstance({
        method: method,
        url: url,
        headers: {
            'Content-Type': 'application/x-www-form-urlencoded',
        },
        data: params,
        traditional: true,
        transformRequest: [
            function(data) {
                let ret = ''
                for (let it in data) {
                    ret +=
                        encodeURIComponent(it) +
                        '=' +
                        encodeURIComponent(data[it]) +
                        '&'
                }
                return ret
            }
        ]
    }).then(res => res.data);
};
const reqByJson = (method, url, params, options = {}) => {
    const defaultHeaders = {
        'Authorization': 'Bearer ' + localStorage.getItem('auth_token')
    };
    
    // 合并自定义headers
    let headers = { ...defaultHeaders, ...(options.headers || {}) };
    
    // 如果是FormData，不要设置Content-Type，让浏览器自动设置
    if (params instanceof FormData) {
        // 从headers中删除Content-Type，让浏览器自动设置正确的multipart/form-data boundary
        delete headers['Content-Type'];
    }
    
    if (method === "get" || method === "GET") {
        // 拼接参数到url
        let query = '';
        if (params && Object.keys(params).length > 0) {
            query = '?' + Object.keys(params).map(key => `${encodeURIComponent(key)}=${encodeURIComponent(params[key])}`).join('&');
        }
        return axiosInstance({
            method: method,
            url: url + query,
            headers: headers,
            onUploadProgress: options.onUploadProgress
        }).then(res => res.data);
    } else if (method === "put" || method === "delete") {
        return axiosInstance({
            method: method,
            url: url + params['id'],
            headers: headers,
            data: params,
            onUploadProgress: options.onUploadProgress
        }).then(res => res);
    } else {
        return axiosInstance({
            method: method,
            url: url,
            headers: headers,
            data: params,
            onUploadProgress: options.onUploadProgress
        }).then(res => res.data);
    }
};



// 通用公用方法
const req = (method, url, params) => {
    return axiosInstance({
        method: method,
        url: url,
        headers: {
            'Content-Type': 'application/x-www-form-urlencoded',
            token: localStorage.getItem('auth_token')
        },
        data: params,
        traditional: true,
        transformRequest: [
            function(data) {
                let ret = ''
                for (let it in data) {
                    ret +=
                        encodeURIComponent(it) +
                        '=' +
                        encodeURIComponent(data[it]) +
                        '&'
                }
                return ret
            }
        ]
    }).then(res => res.data);
};

export {
    loginreq,
    req,
    reqByJson
}
