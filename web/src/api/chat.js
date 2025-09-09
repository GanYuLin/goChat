import { reqByJson } from './axiosFun.js'

// 用户相关 API
export const userApi = {
  // 注册
  register: (data) => reqByJson('POST', '/api/user/register', data),
  
  // 用户名密码登录
  login: (data) => reqByJson('POST', '/api/user/login', data),
  
  // 发送手机验证码
  sendVerificationCode: (data) => reqByJson('POST', '/api/user/send-code', data),
  
  // 手机验证码登录
  phoneLogin: (data) => reqByJson('POST', '/api/user/phone-login', data),
  
  // 获取用户信息
  getProfile: () => reqByJson('GET', '/api/auth/profile'),
  
  // 更新用户信息
  updateProfile: (data) => reqByJson('PUT', '/api/auth/profile', data),
  
  // 搜索用户
  searchUsers: (keyword, limit = 20) => reqByJson('GET', '/api/search', { q: keyword, type: 'users', limit }),
}

// 好友相关 API
export const friendApi = {
  // 发送好友请求
  sendRequest: (data) => reqByJson('POST', '/api/friends/request', data),
  
  // 获取好友请求列表
  getRequests: () => reqByJson('GET', '/api/friends/requests'),
  
  // 接受好友请求
  acceptRequest: (id) => reqByJson('POST', `/api/friends/${id}/accept`),
  
  // 拒绝好友请求
  rejectRequest: (id) => reqByJson('POST', `/api/friends/${id}/reject`),
  
  // 获取好友列表
  getFriends: () => reqByJson('GET', '/api/friends'),
  
  // 更新好友信息（如备注）
  updateFriend: (friendId, data) => reqByJson('PUT', `/api/friends/${friendId}`, data),
  
  // 删除好友
  deleteFriend: (friendId) => reqByJson('DELETE', `/api/friends/${friendId}`),
}

// 会话相关 API
export const conversationApi = {
  // 创建会话
  create: (data) => reqByJson('POST', '/api/chat/conversations', data),
  
  // 获取会话列表
  getList: (limit = 50) => reqByJson('GET', '/api/chat/conversations', { limit }),
  
  // 检查与指定用户的会话是否已存在
  checkExisting: (userId) => reqByJson('GET', `/api/chat/conversations/check/${userId}`),
  
  // 发送消息 (REST 回退)
  sendMessage: (conversationId, data) => reqByJson('POST', `/api/chat/conversations/${conversationId}/messages`, data),
  
  // 获取消息历史
  getMessages: (conversationId, limit = 50, cursor) => {
    const params = { limit }
    if (cursor) params.cursor = cursor
    return reqByJson('GET', `/api/chat/conversations/${conversationId}/messages`, params)
  },
  
  // 标记已读
  markRead: (conversationId, messageId) => reqByJson('POST', `/api/chat/conversations/${conversationId}/read`, { message_id: messageId }),
}

// 文件上传 API
export const uploadApi = {
  // 上传文件
  upload: (file, onProgress) => {
    const formData = new FormData()
    formData.append('file', file)
    
    return reqByJson('POST', '/api/upload/media', formData, {
      onUploadProgress: onProgress
    })
  },
  
  // 上传文件并发送消息
  uploadAndSend: (file, conversationId, clientMsgId, onProgress) => {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('conversation_id', conversationId.toString())
    if (clientMsgId) {
      formData.append('client_msg_id', clientMsgId)
    }
    
    return reqByJson('POST', '/api/upload/media/send', formData, {
      onUploadProgress: onProgress
    })
  }
}
