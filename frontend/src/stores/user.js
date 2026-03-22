import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi } from '@/api/auth'

/**
 * 用户状态管理
 * 管理用户登录状态和信息
 */
export const useUserStore = defineStore('user', () => {
  // 状态
  const token = ref(localStorage.getItem('token') || '')
  const username = ref(localStorage.getItem('username') || '')
  const role = ref(localStorage.getItem('role') || '')
  
  // 计算属性
  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => role.value === 'admin')
  
  /**
   * 登录
   * @param {string} user - 用户名
   * @param {string} pass - 密码
   */
  async function login(user, pass) {
    try {
      const res = await authApi.login(user, pass)
      token.value = res.token
      username.value = res.username
      role.value = res.role
      
      // 持久化存储
      localStorage.setItem('token', res.token)
      localStorage.setItem('username', res.username)
      localStorage.setItem('role', res.role)
      
      return { success: true }
    } catch (error) {
      return { success: false, message: error.response?.data?.error || '登录失败' }
    }
  }
  
  /**
   * 登出
   */
  function logout() {
    token.value = ''
    username.value = ''
    role.value = ''
    
    localStorage.removeItem('token')
    localStorage.removeItem('username')
    localStorage.removeItem('role')
  }
  
  return {
    token,
    username,
    role,
    isLoggedIn,
    isAdmin,
    login,
    logout
  }
})
