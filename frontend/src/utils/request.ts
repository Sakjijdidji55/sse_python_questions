import axios, { AxiosInstance, AxiosRequestConfig, AxiosResponse, AxiosError } from 'axios'
import { useAuthStore } from '@/stores/auth'
import { useToast } from 'vue-toastification'
import type { ApiResponse } from '@/types'

// 创建axios实例
const request: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: parseInt(import.meta.env.VITE_API_TIMEOUT) || 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器
request.interceptors.request.use(
  (config: AxiosRequestConfig) => {
    // 添加认证token
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers = config.headers || {}
      config.headers.Authorization = `Bearer ${authStore.token}`
    }

    // 添加请求ID用于追踪
    config.headers = config.headers || {}
    config.headers['X-Request-ID'] = generateRequestId()

    return config
  },
  (error: AxiosError) => {
    console.error('Request interceptor error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    const { data } = response

    // 检查业务状态码
    if (data.code && data.code !== 200) {
      const toast = useToast()
      
      // 根据错误码处理不同情况
      switch (data.code) {
        case 401:
          // 未授权，清除登录状态
          const authStore = useAuthStore()
          authStore.logout()
          toast.error(data.message || '登录已过期，请重新登录')
          // 跳转到登录页
          window.location.href = '/login'
          break
        case 403:
          toast.error(data.message || '权限不足')
          break
        case 404:
          toast.error(data.message || '资源不存在')
          break
        case 429:
          toast.warning(data.message || '请求过于频繁，请稍后再试')
          break
        default:
          toast.error(data.message || '请求失败')
      }

      return Promise.reject(new Error(data.message || '请求失败'))
    }

    return response
  },
  (error: AxiosError<ApiResponse>) => {
    const toast = useToast()
    
    if (error.response) {
      // 服务器响应了错误状态码
      const { status, data } = error.response
      
      switch (status) {
        case 400:
          toast.error(data?.message || '请求参数错误')
          break
        case 401:
          const authStore = useAuthStore()
          authStore.logout()
          toast.error('登录已过期，请重新登录')
          window.location.href = '/login'
          break
        case 403:
          toast.error('权限不足')
          break
        case 404:
          toast.error('资源不存在')
          break
        case 422:
          toast.error(data?.message || '数据验证失败')
          break
        case 429:
          toast.warning('请求过于频繁，请稍后再试')
          break
        case 500:
          toast.error('服务器内部错误')
          break
        case 502:
          toast.error('网关错误')
          break
        case 503:
          toast.error('服务暂时不可用')
          break
        default:
          toast.error(data?.message || `请求失败 (${status})`)
      }
    } else if (error.request) {
      // 请求已发出但没有收到响应
      if (error.code === 'ECONNABORTED') {
        toast.error('请求超时，请稍后重试')
      } else {
        toast.error('网络连接失败，请检查网络设置')
      }
    } else {
      // 请求配置出错
      toast.error('请求配置错误')
    }

    console.error('Response interceptor error:', error)
    return Promise.reject(error)
  }
)

// 生成请求ID
function generateRequestId(): string {
  return `req_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
}

// 封装常用请求方法
export const http = {
  get<T = any>(url: string, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
    return request.get<ApiResponse<T>>(url, config).then(res => res.data)
  },

  post<T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
    return request.post<ApiResponse<T>>(url, data, config).then(res => res.data)
  },

  put<T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
    return request.put<ApiResponse<T>>(url, data, config).then(res => res.data)
  },

  delete<T = any>(url: string, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
    return request.delete<ApiResponse<T>>(url, config).then(res => res.data)
  },

  patch<T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
    return request.patch<ApiResponse<T>>(url, data, config).then(res => res.data)
  },

  // 上传文件
  upload<T = any>(url: string, file: File | FormData, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
    const formData = file instanceof FormData ? file : new FormData()
    if (file instanceof File) {
      formData.append('file', file)
    }

    return request.post<ApiResponse<T>>(url, formData, {
      ...config,
      headers: {
        ...config?.headers,
        'Content-Type': 'multipart/form-data',
      },
    }).then(res => res.data)
  },

  // 下载文件
  download(url: string, filename?: string, config?: AxiosRequestConfig): Promise<void> {
    return request.get(url, {
      ...config,
      responseType: 'blob',
    }).then(response => {
      const blob = new Blob([response.data])
      const downloadUrl = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = downloadUrl
      link.download = filename || 'download'
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(downloadUrl)
    })
  }
}

export default request