import axios from 'axios'

const API_BASE = '/api'

const client = axios.create({
  baseURL: API_BASE,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

client.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response) {
      const message = error.response.data?.message || error.response.statusText
      return Promise.reject(new Error(message))
    }
    if (error.request) {
      return Promise.reject(new Error('网络错误，请检查服务器连接'))
    }
    return Promise.reject(error)
  }
)

export default client