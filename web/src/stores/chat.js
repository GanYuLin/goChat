import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useChatStore = defineStore('chat', () => {
  const conversations = ref([])
  const currentConversation = ref(null)
  const messages = ref({}) // 按会话ID存储消息
  const ws = ref(null)
  const isConnected = ref(false)
  
  // 重连相关状态
  const isReconnecting = ref(false)
  const reconnectAttempts = ref(0)
  const maxReconnectAttempts = ref(10)
  const reconnectInterval = ref(1000) // 初始重连间隔 1 秒
  const maxReconnectInterval = ref(30000) // 最大重连间隔 30 秒
  const reconnectTimer = ref(null)
  const connectionToken = ref(null)

  // WebSocket 相关
  const connectWebSocket = (token, isReconnect = false) => {
    if (ws.value && ws.value.readyState === WebSocket.OPEN) {
      return // 已经连接，不需要重复连接
    }
    
    // 保存token用于重连
    connectionToken.value = token
    
    if (!isReconnect) {
      // 首次连接，重置重连相关状态
      reconnectAttempts.value = 0
      isReconnecting.value = false
      clearReconnectTimer()
    }
    
    if (ws.value) {
      ws.value.close()
    }
    
    // 使用正确的后端端口
    const wsUrl = `ws://localhost:8092/ws?token=${token}`
    
    try {
      ws.value = new WebSocket(wsUrl)
      
      ws.value.onopen = () => {
        console.log('WebSocket 连接成功')
        isConnected.value = true
        isReconnecting.value = false
        reconnectAttempts.value = 0
        reconnectInterval.value = 1000 // 重置重连间隔
        clearReconnectTimer()
        
        // 触发连接成功事件
        const event = new CustomEvent('websocketConnected')
        window.dispatchEvent(event)
      }
      
      ws.value.onclose = (event) => {
        console.log('WebSocket 连接关闭', event.code, event.reason)
        isConnected.value = false
        
        // 检查是否是认证失败导致的关闭（通常是1008或4001等错误码）
        if (event.code === 1008 || event.code === 4001 || event.code === 4401) {
          console.log('WebSocket认证失败，可能是token过期')
          // 触发token过期事件
          const tokenExpiredEvent = new CustomEvent('tokenExpired', {
            detail: { 
              source: 'websocket',
              code: event.code, 
              reason: event.reason 
            }
          })
          window.dispatchEvent(tokenExpiredEvent)
          return // 不尝试重连
        }
        
        // 只有在非正常关闭且有token的情况下才尝试重连
        if (event.code !== 1000 && connectionToken.value && !isReconnecting.value) {
          handleReconnect()
        }
      }
      
      ws.value.onmessage = (event) => {
        const data = JSON.parse(event.data)
        handleWebSocketMessage(data)
      }
      
      ws.value.onerror = (error) => {
        console.error('WebSocket 连接错误:', error)
        isConnected.value = false
        
        // 连接错误时也尝试重连
        if (connectionToken.value && !isReconnecting.value) {
          handleReconnect()
        }
      }
    } catch (error) {
      console.error('创建 WebSocket 连接失败:', error)
      if (connectionToken.value && !isReconnecting.value) {
        handleReconnect()
      }
    }
  }

  // 处理重连逻辑
  const handleReconnect = () => {
    if (!connectionToken.value || isReconnecting.value) {
      return
    }
    
    if (reconnectAttempts.value >= maxReconnectAttempts.value) {
      console.log('达到最大重连次数，停止重连')
      isReconnecting.value = false
      
      // 触发重连失败事件
      const event = new CustomEvent('websocketReconnectFailed')
      window.dispatchEvent(event)
      return
    }
    
    isReconnecting.value = true
    reconnectAttempts.value++
    
    console.log(`准备第 ${reconnectAttempts.value} 次重连，${reconnectInterval.value / 1000} 秒后开始...`)
    
    // 触发重连开始事件
    const event = new CustomEvent('websocketReconnecting', {
      detail: {
        attempt: reconnectAttempts.value,
        maxAttempts: maxReconnectAttempts.value,
        delay: reconnectInterval.value
      }
    })
    window.dispatchEvent(event)
    
    clearReconnectTimer()
    reconnectTimer.value = setTimeout(() => {
      console.log(`开始第 ${reconnectAttempts.value} 次重连...`)
      connectWebSocket(connectionToken.value, true)
      
      // 指数退避：每次重连间隔翻倍，但不超过最大间隔
      reconnectInterval.value = Math.min(reconnectInterval.value * 2, maxReconnectInterval.value)
    }, reconnectInterval.value)
  }

  // 清除重连定时器
  const clearReconnectTimer = () => {
    if (reconnectTimer.value) {
      clearTimeout(reconnectTimer.value)
      reconnectTimer.value = null
    }
  }

  // 手动重连
  const manualReconnect = () => {
    if (!connectionToken.value) {
      console.warn('没有可用的连接token，无法重连')
      return false
    }
    
    console.log('手动触发重连...')
    reconnectAttempts.value = 0 // 重置重连次数
    reconnectInterval.value = 1000 // 重置重连间隔
    isReconnecting.value = false
    clearReconnectTimer()
    
    connectWebSocket(connectionToken.value, false)
    return true
  }

  const disconnectWebSocket = () => {
    console.log('主动断开 WebSocket 连接')
    
    // 清除重连相关状态和定时器
    isReconnecting.value = false
    reconnectAttempts.value = 0
    connectionToken.value = null
    clearReconnectTimer()
    
    if (ws.value) {
      // 设置为正常关闭状态，避免触发重连
      ws.value.onclose = null
      ws.value.onerror = null
      ws.value.onmessage = null
      ws.value.onopen = null
      ws.value.close(1000, 'Normal closure')
      ws.value = null
    }
    
    isConnected.value = false
  }

  // 处理token过期，清理所有WebSocket相关状态
  const handleTokenExpired = () => {
    console.log('WebSocket处理token过期，清理连接状态')
    disconnectWebSocket()
    // 清理本地消息缓存（可选）
    // messages.value = {}
    // conversations.value = []
    // currentConversation.value = null
  }

  const sendMessage = (message) => {
    if (ws.value && isConnected.value) {
      ws.value.send(JSON.stringify(message))
    }
  }

  const handleWebSocketMessage = (data) => {
    switch (data.type) {
      case 'message_ack':
        // 处理消息确认
        if (data.client_msg_id && data.payload) {
          updateMessageStatus(data.client_msg_id, 'sent', data.payload.server_msg_id)
        }
        break
      case 'message_receive':
        // 接收新消息
        handleNewMessage(data.payload)
        break
      case 'message_push':
        // 兼容旧的消息类型
        handleNewMessage(data.payload)
        break
      case 'conversation_new':
        // 处理新会话创建通知
        handleNewConversation(data.payload)
        break
      case 'conversation_update':
        // 处理会话更新通知
        handleConversationUpdate(data.payload)
        break
      case 'friend_request':
        // 处理好友请求通知
        handleFriendRequest(data.payload)
        break
      case 'friend_request_result':
        // 处理好友请求结果通知
        handleFriendRequestResult(data.payload)
        break
      case 'error':
        console.error('WebSocket error:', data.payload || data.error)
        break
      default:
        console.log('未处理的WebSocket消息类型:', data.type)
        break
    }
  }

  // 消息管理
  const addMessage = (message) => {
    const convId = message.conversation_id
    if (!messages.value[convId]) {
      messages.value[convId] = []
    }
    // 添加到末尾，保持时间顺序
    messages.value[convId].push(message)
  }

  // 处理新收到的消息
  const handleNewMessage = (message) => {
    const convId = message.conversation_id
    
    // 先检查是否有这个会话
    const existingConv = conversations.value.find(conv => conv.id === convId)
    
    if (!existingConv) {
      // 如果没有这个会话，先尝试添加一个占位会话
      // 这种情况通常发生在：用户A创建会话并发送消息，但用户B还没收到会话创建通知
      console.log('收到未知会话的消息，创建临时会话:', convId)
      
      // 创建一个临时会话对象
      const tempConversation = {
        id: convId,
        type: 'single', // 暂时假设是单聊，后续会话创建通知会更新
        title: message.sender?.nickname || `用户${message.sender_id}`,
        owner_id: message.sender_id,
        created_at: message.created_at,
        updated_at: message.created_at,
        avatar: message.sender?.avatar,
        other_user_id: message.sender_id,
        last_message: {
          id: message.id,
          sender_id: message.sender_id,
          type: message.type,
          content: message.content,
          created_at: message.created_at
        },
        unread_count: 1 // 新消息，设置未读数为1
      }
      
      // 添加到会话列表的开头（最新的在前）
      conversations.value.unshift(tempConversation)
    } else {
      // 更新现有会话的最后消息信息
      existingConv.last_message = {
        id: message.id,
        sender_id: message.sender_id,
        type: message.type,
        content: message.content,
        created_at: message.created_at
      }
      existingConv.updated_at = message.created_at
      
      // 如果不是自己发的消息，增加未读数
      if (!message.is_my_message) {
        existingConv.unread_count = (existingConv.unread_count || 0) + 1
      }
      
      // 将会话移到列表顶部
      const convIndex = conversations.value.findIndex(conv => conv.id === convId)
      if (convIndex > 0) {
        const [conv] = conversations.value.splice(convIndex, 1)
        conversations.value.unshift(conv)
      }
    }
    
    // 添加消息到消息列表
    addMessage(message)
  }

  // 处理新会话创建通知
  const handleNewConversation = (payload) => {
    console.log('收到新会话创建通知:', payload)
    
    const conversationData = payload.conversation_data || {}
    const newConversation = {
      id: payload.conversation_id,
      type: payload.type,
      title: conversationData.title || payload.title,
      owner_id: payload.owner_id,
      created_at: payload.created_at,
      updated_at: conversationData.updated_at || payload.created_at,
      avatar: conversationData.avatar,
      other_user_id: conversationData.other_user_id,
      unread_count: 0
    }
    
    // 检查是否已经存在（避免重复）
    const existingIndex = conversations.value.findIndex(conv => conv.id === payload.conversation_id)
    if (existingIndex >= 0) {
      // 如果是临时会话，用完整数据替换
      conversations.value[existingIndex] = newConversation
      console.log('更新现有会话数据:', newConversation)
    } else {
      // 添加到会话列表的开头
      conversations.value.unshift(newConversation)
      console.log('添加新会话到列表:', newConversation)
    }
  }

  // 处理会话更新通知
  const handleConversationUpdate = (payload) => {
    console.log('收到会话更新通知:', payload)
    
    const convIndex = conversations.value.findIndex(conv => conv.id === payload.conversation_id)
    if (convIndex >= 0) {
      const conversation = conversations.value[convIndex]
      
      // 根据更新类型处理
      switch (payload.update_type) {
        case 'title_change':
          conversation.title = payload.update_data.title
          break
        case 'participant_add':
          // 处理参与者添加
          break
        case 'participant_remove':
          // 处理参与者移除
          break
        default:
          // 通用更新
          Object.assign(conversation, payload.update_data)
          break
      }
      
      conversation.updated_at = payload.updated_at
    }
  }

  const updateMessageStatus = (clientMsgId, status, serverId = null) => {
    // 遍历所有会话的消息，查找匹配的客户端消息ID
    for (const convId in messages.value) {
      const convMessages = messages.value[convId]
      const messageIndex = convMessages.findIndex(msg => msg.id === clientMsgId)
      if (messageIndex !== -1) {
        // 创建新的消息对象以触发响应式更新
        const updatedMessage = { ...convMessages[messageIndex] }
        updatedMessage.status = status
        if (serverId) {
          // 更新为服务器端ID
          updatedMessage.id = serverId
        }
        // 替换数组中的消息以触发响应式更新
        convMessages.splice(messageIndex, 1, updatedMessage)
        break
      }
    }
  }

  const setMessages = (conversationId, messageList) => {
    messages.value[conversationId] = messageList
  }

  const getMessages = (conversationId) => {
    return messages.value[conversationId] || []
  }

  // 会话管理
  const setConversations = (convs) => {
    conversations.value = convs
  }

  const setCurrentConversation = (conv) => {
    currentConversation.value = conv
    
    // 如果设置了当前会话，清除该会话的未读数
    if (conv && conv.id) {
      clearUnreadCount(conv.id)
    }
  }

  // 清除指定会话的未读数
  const clearUnreadCount = (conversationId) => {
    const conv = conversations.value.find(c => c.id === conversationId)
    if (conv) {
      conv.unread_count = 0
    }
  }

  // 处理好友请求通知
  const handleFriendRequest = (payload) => {
    console.log('收到好友请求通知:', payload)
    
    // 触发自定义事件，通知Vue组件有新的好友请求
    const event = new CustomEvent('friendRequestReceived', {
      detail: payload
    })
    window.dispatchEvent(event)
  }

  // 处理好友请求结果通知
  const handleFriendRequestResult = (payload) => {
    console.log('收到好友请求结果通知:', payload)
    
    // 触发自定义事件，通知Vue组件好友请求已被处理
    const event = new CustomEvent('friendRequestResult', {
      detail: payload
    })
    window.dispatchEvent(event)
  }

  return {
    conversations,
    currentConversation,
    messages,
    isConnected,
    isReconnecting,
    reconnectAttempts,
    maxReconnectAttempts,
    connectWebSocket,
    disconnectWebSocket,
    handleTokenExpired,
    manualReconnect,
    sendMessage,
    addMessage,
    updateMessageStatus,
    setMessages,
    getMessages,
    setConversations,
    setCurrentConversation,
    clearUnreadCount,
    handleNewMessage,
    handleNewConversation,
    handleConversationUpdate,
    handleFriendRequest,
    handleFriendRequestResult
  }
})
