import api from './index'

/**
 * 认证相关 API
 */
export const authApi = {
  /**
   * 用户登录
   * @param {string} username - 用户名
   * @param {string} password - 密码
   * @returns {Promise} 登录结果
   */
  login(username, password) {
    return api.post('/auth/login', { username, password })
  },
  
  /**
   * 用户注册
   * @param {Object} data - 注册信息
   * @returns {Promise} 注册结果
   */
  register(data) {
    return api.post('/auth/register', data)
  },
  
  /**
   * 获取当前用户信息
   * @returns {Promise} 用户信息
   */
  getUserInfo() {
    return api.get('/user/info')
  },
  
  /**
   * 修改密码
   * @param {string} oldPassword - 原密码
   * @param {string} newPassword - 新密码
   * @returns {Promise} 修改结果
   */
  changePassword(oldPassword, newPassword) {
    return api.put('/user/password', { old_password: oldPassword, new_password: newPassword })
  }
}
