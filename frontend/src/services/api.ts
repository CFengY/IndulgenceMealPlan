import axios from 'axios'
import { API_BASE_URL, withBase } from '../utils/base'

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器：添加 JWT token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器：处理 token 过期等
api.interceptors.response.use(
  (response) => response,
  (error) => {
    // 登录表单自己显示凭据错误，避免 401 导致输入内容被刷新清空。
    if (error.response?.status === 401 && !error.config?.url?.startsWith('/api/v1/auth/')) {
      // token 过期或无效
      localStorage.removeItem('token')
      window.location.href = withBase('/login')
    }
    return Promise.reject(error)
  }
)

export default api