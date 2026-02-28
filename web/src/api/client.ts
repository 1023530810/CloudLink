import axios from 'axios';
import type { AxiosInstance, AxiosError } from 'axios';

const API_BASE_URL = 'http://localhost:5247/api/v1';

const client: AxiosInstance = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
});

// 请求拦截器：自动注入 API Token
client.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('cloudlink_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// 响应拦截器：错误处理
client.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    if (error.response?.status === 401) {
      // Token 过期或无效，清除并提示重新输入
      localStorage.removeItem('cloudlink_token');
      window.location.reload();
    }
    return Promise.reject(error);
  }
);

export default client;
