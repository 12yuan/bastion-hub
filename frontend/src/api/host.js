import api from './index'

/**
 * 主机相关 API
 */
export const hostApi = {
  /**
   * 获取主机列表
   * @param {Object} params - 查询参数
   * @returns {Promise} 主机列表
   */
  getList(params) {
    return api.get('/hosts', { params })
  },
  
  /**
   * 获取主机详情
   * @param {number} id - 主机 ID
   * @returns {Promise} 主机详情
   */
  getDetail(id) {
    return api.get(`/hosts/${id}`)
  },
  
  /**
   * 创建主机
   * @param {Object} data - 主机信息
   * @returns {Promise} 创建结果
   */
  create(data) {
    return api.post('/hosts', data)
  },
  
  /**
   * 更新主机
   * @param {number} id - 主机 ID
   * @param {Object} data - 更新数据
   * @returns {Promise} 更新结果
   */
  update(id, data) {
    return api.put(`/hosts/${id}`, data)
  },
  
  /**
   * 删除主机
   * @param {number} id - 主机 ID
   * @returns {Promise} 删除结果
   */
  delete(id) {
    return api.delete(`/hosts/${id}`)
  },
  
  /**
   * 测试主机连接
   * @param {number} id - 主机 ID
   * @returns {Promise} 测试结果
   */
  testConnection(id) {
    return api.post(`/hosts/${id}/test`)
  }
}
