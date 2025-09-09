<template>
  <div class="chat-container">
    <!-- 顶部导航栏 -->
    <header class="chat-header">
      <div class="header-left">
        <el-button circle class="back-btn" @click="goBack">
          <el-icon><ArrowLeft /></el-icon>
        </el-button>
        <!-- 当前登录用户信息 -->
        <div class="avatar-container" @click="showUserProfileDialog = true" style="cursor: pointer;">
          <el-avatar :size="40" :src="authStore.user?.avatar_url || authStore.user?.avatar">
            {{ (authStore.user?.nickname || authStore.user?.username || '用户')[0] }}
          </el-avatar>
          <span v-if="chatStore.isConnected" class="online-indicator"></span>
        </div>
        <div class="contact-info" @click="showUserProfileDialog = true" style="cursor: pointer;">
          <h1 class="contact-name">{{ authStore.user?.nickname || authStore.user?.username || '未知用户' }}</h1>
          <p class="contact-status">
            <span v-if="chatStore.isConnected" style="color: #67c23a;">● 已连接</span>
            <span v-else-if="chatStore.isReconnecting" style="color: #e6a23c;">● 重连中...</span>
            <span v-else style="color: #f56c6c;">● 未连接</span>
          </p>
        </div>
      </div>
      <div class="header-right">
        <!-- <el-button circle class="header-btn">
          <el-icon><Search /></el-icon>
        </el-button>
        <el-button circle class="header-btn">
          <el-icon><Phone /></el-icon>
        </el-button>
        <el-button circle class="header-btn">
          <el-icon><VideoPlay /></el-icon>
        </el-button> -->
        <el-dropdown @command="handleCommand">
          <el-button circle class="header-btn">
            <el-icon><MoreFilled /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="profile">个人信息</el-dropdown-item>
              <el-dropdown-item command="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </header>

    <div class="main-content">
      <!-- 侧边联系人列表 -->
      <aside class="sidebar">
        <div v-if="activeView === 'contacts'" class="sidebar-header">
          <div class="sidebar-title">
            <h2>通讯录</h2>
            <el-button 
              circle 
              type="primary" 
              size="small" 
              @click="showAddFriendDialog = true"
            >
              <el-icon><Plus /></el-icon>
            </el-button>
          </div>
          <div class="search-container">
            <el-input
              v-model="contactSearchKeyword"
              placeholder="搜索联系人..."
              prefix-icon="Search"
              clearable
              class="search-input"
              @input="handleSearchInput"
            >
              <template #suffix v-if="contactSearchKeyword">
                <span class="search-count">{{ searchResultCount }}</span>
              </template>
            </el-input>
            
            <!-- 快速搜索按钮 -->
            <div v-if="!contactSearchKeyword && friends.length > 0" class="quick-search">
              <div class="quick-search-title">快速查找:</div>
              <div class="alphabet-nav">
                <button 
                  v-for="letter in availableLetters" 
                  :key="letter"
                  class="alphabet-btn"
                  @click="jumpToLetter(letter)"
                >
                  {{ letter }}
                </button>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 会话列表视图 -->
        <div v-show="activeView === 'chats'" class="conversations-container">
          <div class="conversation-section-header">
            <p>会话列表</p>
          </div>
          
          <!-- 会话列表 -->
          <div class="conversations-list">
            <div
              v-for="conv in filteredConversations"
              :key="getConversationId(conv)"
              :class="['conversation-item', { active: getConversationId(currentConversation) === getConversationId(conv) }]"
              @click="selectConversation(conv)"
            >
              <div class="conversation-avatar">
                <el-avatar :size="40" :src="getConversationAvatar(conv)">
                  {{ getConversationName(conv)[0] }}
                </el-avatar>
                <span class="online-indicator"></span>
              </div>
              <div class="conversation-info">
                <h3 class="conversation-name">{{ getConversationName(conv) }}</h3>
                <p class="last-message">{{ getLastMessage(conv) }}</p>
              </div>
              <div class="conversation-meta">
                <span class="time">{{ formatTime(conv.updated_at) }}</span>
                <div v-if="getUnreadCount(getConversationId(conv))" class="unread-badge">
                  {{ getUnreadCount(getConversationId(conv)) }}
                </div>
              </div>
            </div>
            
            <el-empty v-if="filteredConversations.length === 0" description="暂无会话" />
          </div>
        </div>
        
        <!-- 通讯录视图 -->
        <div v-show="activeView === 'contacts'" class="contacts-container" >
          <div class="contacts-section-header" style="display: none;">
            <div class="section-title" >
              <span class="title-text">我的好友</span>
              <span class="friend-count">{{ friends.length }}</span>
            </div>
            <el-button size="small" @click="showGroupManageDialog = true" title="分组管理">
              <el-icon><Setting /></el-icon>
            </el-button>
          </div>
          
          <!-- 按分组显示好友列表 -->
          <div class="contacts-list">
            <!-- 搜索结果为空时的提示 -->
            <div v-if="contactSearchKeyword && !hasSearchResults" class="search-empty">
              <el-empty description="没有找到符合条件的好友">
                <template #image>
                  <el-icon size="60" color="#c0c4cc"><Search /></el-icon>
                </template>
                <p style="color: #909399; margin-top: 10px;">
                  尝试搜索好友的昵称、备注或用户名
                </p>
              </el-empty>
            </div>
            
            <!-- 分组显示 -->
            <template v-for="group in friendGroups" :key="group">
              <div v-if="getFriendsInGroup(group).length > 0" class="friend-group">
                <div class="group-header" @click="toggleGroupExpand(group)">
                  <el-icon class="group-icon" :class="{ expanded: expandedGroups[group] }">
                    <ArrowRight />
                  </el-icon>
                  <span class="group-name">{{ group }} ({{ getFriendsInGroup(group).length }})</span>
                </div>
                
                <div v-show="expandedGroups[group]" class="group-friends">
                  <div
                    v-for="friend in getFriendsInGroup(group)"
                    :key="friend.friend_id"
                    class="contact-item"
                    @click="startChatWithFriend(friend)"
                  >
                    <div class="contact-avatar">
                      <el-avatar :size="40" :src="friend.avatar_url">
                        {{ friend.nickname?.[0] || friend.username?.[0] }}
                      </el-avatar>
                      <div class="online-indicator" v-if="friend.online_status"></div>
                    </div>
                    <div class="contact-info">
                      <h3 class="contact-name" v-html="highlightSearchText(friend.nickname || friend.username || `好友 ${friend.friend_id}`)"></h3>
                      <p class="contact-remark" v-if="friend.remark" v-html="highlightSearchText(friend.remark)"></p>
                      <p class="contact-status" v-if="friend.last_seen">
                        {{ formatLastSeen(friend.last_seen) }}
                      </p>
                    </div>
                    <div class="contact-actions" @click.stop>
                      <el-button circle size="small" @click.stop="openEditRemarkDialog(friend)" title="编辑备注">
                        <el-icon><Edit /></el-icon>
                      </el-button>
                      <el-dropdown @command="(command) => handleFriendAction(command, friend)" trigger="click" @click.stop>
                        <el-button circle size="small" title="更多操作" @click.stop>
                          <el-icon><MoreFilled /></el-icon>
                        </el-button>
                        <template #dropdown>
                          <el-dropdown-menu @click.stop>
                            <el-dropdown-item command="viewProfile">查看资料</el-dropdown-item>
                            <el-dropdown-item command="changeGroup">更改分组</el-dropdown-item>
                            <el-dropdown-item command="deleteFriend" divided>删除好友</el-dropdown-item>
                          </el-dropdown-menu>
                        </template>
                      </el-dropdown>
                    </div>
                  </div>
                </div>
              </div>
            </template>
            
            <el-empty v-if="friends.length === 0" description="暂无好友，点击下方+添加" />
          </div>
          

          
          <!-- 好友请求区域 -->
          <div class="contacts-section-header" v-if="pendingRequests.length > 0">
            <p>好友请求 <el-badge :value="pendingRequests.length" /></p>
          </div>
          
          <div class="contacts-list" v-if="pendingRequests.length > 0">
            <div
              v-for="request in pendingRequests"
              :key="request.id"
              class="contact-request-item"
            >
              <div class="contact-avatar">
                <el-avatar :size="40" :src="getRequestUserAvatar(request)">
                  {{ getRequestUserName(request)?.[0] }}
                </el-avatar>
              </div>
              <div class="contact-info">
                <h3 class="contact-name">{{ getRequestUserName(request) }}</h3>
                <p class="contact-message">{{ request.message }}</p>
                <p class="request-time">{{ formatTime(request.created_at) }}</p>
              </div>
              <div class="request-actions">
                <el-button 
                  size="small" 
                  type="success" 
                  @click="acceptRequest(request)"
                  :loading="acceptRequestLoading"
                >
                  接受
                </el-button>
                <el-button 
                  size="small" 
                  type="danger" 
                  @click="rejectRequest(request)"
                  :loading="rejectRequestLoading"
                >
                  拒绝
                </el-button>
              </div>
            </div>
          </div>
          
          <!-- 已发送的好友请求区域 -->
          <div class="contacts-section-header" v-if="sentRequests.length > 0">
            <p>已发送请求 <el-badge :value="sentRequests.length" /></p>
          </div>
          

          
          <div class="contacts-list" v-if="sentRequests.length > 0">
            <div
              v-for="request in sentRequests"
              :key="'sent-' + request.id"
              class="contact-request-item sent-request"
            >
              <div class="contact-avatar">
                <el-avatar :size="40" :src="getRequestUserAvatar(request)">
                  {{ getRequestUserName(request)?.[0] }}
                </el-avatar>
              </div>
              <div class="contact-info">
                <h3 class="contact-name">{{ getRequestUserName(request) }}</h3>
                <p class="contact-message">{{ request.message }}</p>
                <p class="request-time">{{ formatTime(request.created_at) }}</p>
              </div>
              <div class="request-actions">
                <el-tag type="warning" size="small">等待验证</el-tag>
                <el-button 
                  size="small" 
                  type="danger" 
                  link
                  @click="cancelRequest(request)"
                  title="取消请求"
                >
                  取消
                </el-button>
              </div>
            </div>
          </div>
        </div>

        <div class="sidebar-footer">
          <div class="nav-buttons">
            <button class="nav-btn" :class="{ active: activeView === 'chats' }" @click="activeView = 'chats'">
              <el-icon><ChatDotRound /></el-icon>
              <span>聊天</span>
            </button>
            <button class="nav-btn" :class="{ active: activeView === 'contacts' }" @click="switchToContacts">
              <el-icon><User /></el-icon>
              <span>通讯录</span>
            </button>
          </div>
        </div>
      </aside>

      <!-- 聊天区域 -->
      <main class="chat-main">
        <!-- 聊天消息区域 -->
        <div 
          ref="messagesContainer"
          class="messages-container"
          v-if="currentConversation"
        >
          <!-- 日期分隔线 -->
          <div class="date-divider">
            <span class="date-label">今天</span>
          </div>

          <!-- 消息列表 -->
          <div v-for="message in currentMessages" :key="message.id" class="message-wrapper">
            <!-- 对方消息 -->
            <div v-if="!isMyMessage(message)" class="message-item other-message">
              <div class="message-avatar">
                <el-avatar :size="32" :src="getSenderAvatar(message)">
                  {{ getSenderName(message)[0] }}
                </el-avatar>
              </div>
              <div class="message-content">
                <div class="message-header">
                  <span class="sender-name">{{ getSenderName(message) }}</span>
                  <span class="message-time">{{ formatMessageTime(message.created_at) }}</span>
                </div>
                <div class="message-bubble other-bubble" :class="{ 'emoji-only-message': isEmojiOnlyMessage(message.content) }">
                  <!-- 文本消息 -->
                  <div v-if="message.type === 'text'" v-html="formatMessageContent(message.content)"></div>
                  <!-- 图片消息 -->
                  <img 
                    v-else-if="message.type === 'image'" 
                    :src="message.content" 
                    class="message-image"
                    @click="previewImage(message.content)"
                  />
                  <!-- 其他类型消息 -->
                  <p v-else class="message-placeholder">[{{ getMessageTypeText(message.type) }}]</p>
                </div>
              </div>
            </div>

            <!-- 自己的消息（右对齐，头像在右侧） -->
            <div v-else class="message-item my-message">
              <!-- 内容在左侧 -->
              <div class="my-message-content">
                <div class="message-header">
                  <span class="message-time">{{ formatMessageTime(message.created_at) }}</span>
                </div>
                <div class="message-bubble my-bubble" :class="{ 'emoji-only-message': isEmojiOnlyMessage(message.content) }">
                  <!-- 文本消息 -->
                  <div v-if="message.type === 'text'" v-html="formatMessageContent(message.content)"></div>
                  <!-- 图片消息 -->
                  <img 
                    v-else-if="message.type === 'image'" 
                    :src="message.content" 
                    class="message-image"
                    @click="previewImage(message.content)"
                  />
                  <!-- 其他类型消息 -->
                  <p v-else class="message-placeholder">[{{ getMessageTypeText(message.type) }}]</p>
                </div>
                <div class="message-status">
                  <div class="status-indicators">
                    <el-icon v-if="message.status === 'sending'" class="status-icon sending">
                      <Loading />
                    </el-icon>
                    <el-icon v-else-if="message.status === 'sent'" class="status-icon sent">
                      <Check />
                    </el-icon>
                    <el-icon v-else-if="message.status === 'delivered'" class="status-icon delivered">
                      <CircleCheck />
                    </el-icon>
                    <el-icon v-else-if="message.status === 'read'" class="status-icon read">
                      <Select />
                    </el-icon>
                    <el-icon v-else-if="message.status === 'failed'" class="status-icon failed" @click="resendMessage(message)">
                      <CloseBold />
                    </el-icon>
                  </div>
                </div>
              </div>
              <!-- 头像在右侧 -->
              <div class="message-avatar">
                <el-avatar :size="32" :src="getMyAvatar()">
                  {{ getMyNickname()[0] }}
                </el-avatar>
              </div>
            </div>
          </div>
        </div>

        <!-- 空状态 -->
        <div v-if="!currentConversation" class="empty-state">
          <div class="empty-content">
            <el-icon class="empty-icon"><ChatDotRound /></el-icon>
            <p class="empty-text">选择一个会话开始聊天</p>
            <p class="empty-hint">通过通讯录选择好友开始聊天</p>
          </div>
        </div>

        <!-- 输入区域 -->
        <div v-if="currentConversation" class="input-area">
          <div class="input-toolbar">
            <div class="toolbar-left">
              <!-- 表情按钮 -->
              <el-popover 
                v-model:visible="showEmojiPicker" 
                placement="top-start" 
                width="320"
                trigger="click"
                :teleported="false"
                popper-class="emoji-popover"
              >
                <template #reference>
                  <el-button circle class="toolbar-btn emoji-btn" :class="{ active: showEmojiPicker }">
                    😊
                  </el-button>
                </template>
                <div class="emoji-picker">
                  <div class="emoji-categories">
                    <el-tabs v-model="activeEmojiCategory" type="card" size="small">
                      <el-tab-pane v-for="category in emojiCategories" :key="category.name" :label="category.icon" :name="category.name">
                        <div class="emoji-grid">
                          <button 
                            v-for="emoji in category.emojis" 
                            :key="emoji" 
                            class="emoji-item"
                            @click="insertEmoji(emoji)"
                            :title="getEmojiName(emoji)"
                          >
                            {{ emoji }}
                          </button>
                        </div>
                      </el-tab-pane>
                    </el-tabs>
                  </div>
                </div>
              </el-popover>
              <!-- <el-button circle class="toolbar-btn">
                <el-icon><Bell /></el-icon>
              </el-button> -->
              <input 
                type="file" 
                ref="fileInput" 
                @change="handleFileUpload" 
                accept="image/*,video/*" 
                style="display: none;"
              />
              <el-button circle class="toolbar-btn" @click="$refs.fileInput?.click()">
                <el-icon><Paperclip /></el-icon>
              </el-button>
              <el-button circle class="toolbar-btn" @click="$refs.fileInput?.click()">
                <el-icon><Picture /></el-icon>
              </el-button>
            </div>
            <div class="toolbar-right">
              <!-- <el-button circle class="toolbar-btn">
                <el-icon><Microphone /></el-icon>
              </el-button> -->
              <el-button circle class="toolbar-btn">
                <el-icon><Plus /></el-icon>
              </el-button>
            </div>
          </div>
          
          <div class="input-container">
            <div class="input-wrapper">
              <el-input
                v-model="messageInput"
                type="textarea"
                :autosize="{ minRows: 1, maxRows: 4 }"
                placeholder="输入消息..."
                class="message-textarea"
                @keydown="handleKeyDown"
              />
            </div>
            <el-button 
              type="primary" 
              circle 
              size="large"
              class="send-button"
              @click="sendMessage"
              :disabled="!messageInput.trim()"
            >
              <el-icon><Promotion /></el-icon>
            </el-button>
          </div>
        </div>
      </main>
    </div>

    <!-- 创建会话对话框 -->
    <el-dialog v-model="showCreateDialog" title="创建会话" width="500px">
      <el-form :model="createForm" label-width="80px">
        <el-form-item label="会话类型">
          <el-radio-group v-model="createForm.type">
            <el-radio label="single">私聊</el-radio>
            <el-radio label="group">群聊</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="createForm.type === 'group'" label="群名称">
          <el-input v-model="createForm.title" placeholder="请输入群名称" />
        </el-form-item>
        <el-form-item label="参与者">
          <el-select
            v-model="createForm.participant_ids"
            multiple
            filterable
            remote
            placeholder="搜索用户"
            :remote-method="searchUsers"
            :loading="userSearchLoading"
            style="width: 100%"
          >
            <el-option
              v-for="user in searchResults"
              :key="user.id"
              :label="user.nickname"
              :value="user.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="createConversation">创建</el-button>
      </template>
    </el-dialog>
    
    <!-- 添加好友对话框 -->
    <el-dialog v-model="showAddFriendDialog" title="添加好友" width="500px">
      <div class="add-friend-search">
        <el-input
          v-model="userSearchText"
          placeholder="输入用户名或邮箱搜索用户"
          clearable
        >
          <template #append>
            <el-button @click="searchForUsers" :loading="userSearchLoading">
              <el-icon><Search /></el-icon>
              搜索
            </el-button>
          </template>
        </el-input>
      </div>
      
      <div class="search-results-list" v-if="userSearchResults.length > 0">
        <div 
          v-for="user in userSearchResults" 
          :key="user.id"
          class="user-item"
        >
          <el-avatar :src="user.avatar_url" :size="40">
            {{ user.nickname?.[0] }}
          </el-avatar>
          <div class="user-info">
            <div class="user-name">{{ user.nickname || user.user_id }}</div>
            <div class="user-id">ID: {{ user.user_id }}</div>
          </div>
          <div class="user-actions">
            <el-button 
              size="small" 
              type="primary" 
              @click="prepareAddFriend(user)"
              :disabled="isAlreadyFriend(user.id) || user.id === authStore.user?.id"
            >
              {{ getAddButtonText(user) }}
            </el-button>
          </div>
        </div>
        
        <el-empty v-if="userSearchResults.length === 0 && userSearchText" description="未找到用户" />
      </div>
      
      <template #footer>
        <el-button @click="showAddFriendDialog = false">关闭</el-button>
      </template>
    </el-dialog>
    
    <!-- 发送好友请求对话框 -->
    <el-dialog v-model="showSendRequestDialog" title="发送好友请求" width="400px">
      <el-form :model="addFriendForm" label-width="80px">
        <el-form-item label="对方">
          <div style="display: flex; align-items: center; gap: 10px;">
            <el-avatar :src="selectedUser?.avatar_url" :size="32">
              {{ selectedUser?.nickname?.[0] }}
            </el-avatar>
            <span>{{ selectedUser?.nickname || selectedUser?.user_id }}</span>
          </div>
        </el-form-item>
        <el-form-item label="验证消息">
          <el-input
            v-model="addFriendForm.message"
            type="textarea"
            :rows="3"
            placeholder="请输入验证消息"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showSendRequestDialog = false">取消</el-button>
        <el-button type="primary" @click="sendFriendRequest" :loading="addFriendLoading">
          发送请求
        </el-button>
      </template>
    </el-dialog>
    
    <!-- 编辑好友备注对话框 -->
    <el-dialog v-model="showEditRemarkDialog" title="修改备注" width="400px">
      <el-form :model="remarkForm" label-width="80px">
        <el-form-item label="好友">
          <div style="display: flex; align-items: center; gap: 10px;">
            <el-avatar :size="32">
              {{ selectedFriend?.nickname?.[0] || selectedFriend?.username?.[0] }}
            </el-avatar>
            <span>{{ selectedFriend?.nickname || selectedFriend?.username || `用户${selectedFriend?.friend_id}` }}</span>
          </div>
        </el-form-item>
        <el-form-item label="备注">
          <el-input
            v-model="remarkForm.remark"
            placeholder="请输入好友备注"
            maxlength="50"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditRemarkDialog = false">取消</el-button>
        <el-button type="primary" @click="updateFriendRemark" :loading="updateRemarkLoading">
          保存
        </el-button>
      </template>
    </el-dialog>

    <!-- 好友详情弹窗 -->
    <el-dialog v-model="showFriendDetailDialog" title="好友资料" width="400px">
      <div v-if="selectedFriend" class="friend-detail">
        <div class="friend-avatar-section">
          <el-avatar :size="80" :src="selectedFriend.avatar_url">
            {{ selectedFriend.nickname?.[0] || selectedFriend.username?.[0] }}
          </el-avatar>
        </div>
        <div class="friend-info-section">
          <el-descriptions :column="1" border>
            <el-descriptions-item label="昵称">
              {{ selectedFriend.nickname || '未设置' }}
            </el-descriptions-item>
            <el-descriptions-item label="用户名">
              {{ selectedFriend.username }}
            </el-descriptions-item>
            <el-descriptions-item label="备注">
              {{ selectedFriend.remark || '无备注' }}
            </el-descriptions-item>
            <el-descriptions-item label="好友关系">
              {{ formatTime(selectedFriend.created_at) }} 成为好友
            </el-descriptions-item>
          </el-descriptions>
        </div>
      </div>
      <template #footer>
        <el-button @click="showFriendDetailDialog = false">关闭</el-button>
        <el-button type="primary" @click="startChatWithFriend(selectedFriend)">
          发送消息
        </el-button>
      </template>
    </el-dialog>

    <!-- 删除好友确认弹窗 -->
    <el-dialog v-model="showDeleteFriendDialog" title="删除好友" width="400px">
      <div v-if="selectedFriend" class="delete-friend-content">
        <el-alert
          title="确认删除好友"
          type="warning"
          :description="`你确定要删除好友 ${selectedFriend.nickname || selectedFriend.username} 吗？删除后将无法继续聊天，且聊天记录会被清空。`"
          show-icon
          :closable="false"
        />
      </div>
      <template #footer>
        <el-button @click="showDeleteFriendDialog = false">取消</el-button>
        <el-button type="danger" @click="deleteFriend" :loading="deleteFriendLoading">
          确认删除
        </el-button>
      </template>
    </el-dialog>

    <!-- 分组管理弹窗 -->
    <el-dialog v-model="showGroupManageDialog" title="分组管理" width="500px">
      <div class="group-manage-content">
        <div class="current-groups">
          <h4>当前分组</h4>
          <div class="group-list">
            <div v-for="(group, index) in friendGroups" :key="group" class="group-item">
              <span class="group-name">{{ group }}</span>
              <span class="group-count">({{ getFriendsInGroup(group).length }}人)</span>
              <el-button v-if="group !== '好友'" size="small" type="danger" @click="deleteGroup(index)">
                删除
              </el-button>
            </div>
          </div>
        </div>
        
        <el-divider />
        
        <div class="add-group">
          <h4>添加新分组</h4>
          <el-input
            v-model="newGroupName"
            placeholder="输入分组名称"
            maxlength="20"
            show-word-limit
            @keyup.enter="addNewGroup"
          >
            <template #append>
              <el-button @click="addNewGroup" :disabled="!newGroupName.trim()">
                添加
              </el-button>
            </template>
          </el-input>
        </div>
      </div>
      <template #footer>
        <el-button @click="showGroupManageDialog = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 更改好友分组弹窗 -->
    <el-dialog v-model="showChangeGroupDialog" title="更改分组" width="400px">
      <div v-if="selectedFriend" class="change-group-content">
        <div class="friend-info">
          <el-avatar :size="40" :src="selectedFriend.avatar_url">
            {{ selectedFriend.nickname?.[0] || selectedFriend.username?.[0] }}
          </el-avatar>
          <span class="friend-name">{{ selectedFriend.nickname || selectedFriend.username }}</span>
        </div>
        
        <el-form :model="changeGroupForm" label-width="80px">
          <el-form-item label="选择分组">
            <el-select v-model="changeGroupForm.group" placeholder="请选择分组" style="width: 100%">
              <el-option
                v-for="group in friendGroups"
                :key="group"
                :label="group"
                :value="group"
              />
            </el-select>
          </el-form-item>
        </el-form>
      </div>
      <template #footer>
        <el-button @click="showChangeGroupDialog = false">取消</el-button>
        <el-button type="primary" @click="updateFriendGroup" :loading="changeGroupLoading">
          确认
        </el-button>
      </template>
    </el-dialog>

    <!-- 个人信息编辑弹窗 -->
    <el-dialog v-model="showUserProfileDialog" title="个人信息" width="500px">
      <div class="user-profile-content">
        <div class="profile-avatar-section">
          <div class="avatar-upload">
            <el-avatar :size="80" :src="userProfileForm.avatar_url || authStore.user?.avatar_url">
              {{ (userProfileForm.nickname || userProfileForm.username || '用户')[0] }}
            </el-avatar>
            <div class="upload-overlay" @click="selectAvatar">
              <el-icon><Camera /></el-icon>
              <span>更换头像</span>
            </div>
            <input 
              type="file" 
              ref="avatarInput" 
              accept="image/*" 
              style="display: none;" 
              @change="handleAvatarUpload"
            />
          </div>
        </div>
        
        <el-form :model="userProfileForm" :rules="profileRules" ref="profileFormRef" label-width="100px">
          <el-form-item label="用户名" prop="username">
            <el-input v-model="userProfileForm.username" disabled>
              <template #suffix>
                <el-tooltip content="用户名不可修改" placement="top">
                  <el-icon><InfoFilled /></el-icon>
                </el-tooltip>
              </template>
            </el-input>
          </el-form-item>
          
          
          <el-form-item label="邮箱" prop="email">
            <el-input 
              v-model="userProfileForm.email" 
              placeholder="请输入邮箱"
              type="email"
            />
          </el-form-item>
          
          <el-form-item label="手机号" prop="phone">
            <el-input 
              v-model="userProfileForm.phone" 
              placeholder="请输入手机号"
              maxlength="11"
            />
          </el-form-item>
          
          <el-form-item label="个性签名" prop="bio">
            <el-input 
              v-model="userProfileForm.bio" 
              type="textarea"
              :rows="3"
              placeholder="请输入个性签名"
              maxlength="100"
              show-word-limit
            />
          </el-form-item>
        </el-form>
      </div>
      
      <template #footer>
        <el-button @click="cancelProfileEdit">取消</el-button>
        <el-button type="primary" @click="saveProfile" :loading="updateProfileLoading">
          保存
        </el-button>
      </template>
    </el-dialog>

    <!-- 网络连接状态提示 -->
    <el-notification
      v-if="showConnectionNotification"
      :title="connectionNotification.title"
      :message="connectionNotification.message"
      :type="connectionNotification.type"
      :duration="connectionNotification.duration"
      position="top-right"
      :show-close="connectionNotification.showClose"
      @close="hideConnectionNotification"
    />

    <!-- 重连失败确认对话框 -->
    <el-dialog v-model="showReconnectDialog" title="连接断开" width="400px" :close-on-click-modal="false">
      <div class="reconnect-dialog-content">
        <el-alert
          title="网络连接已断开"
          type="warning"
          :description="reconnectDialogMessage"
          show-icon
          :closable="false"
        />
        
        <div class="reconnect-actions" v-if="!chatStore.isReconnecting">
          <p style="margin: 16px 0; color: #666;">
            自动重连已停止，您可以选择：
          </p>
          <div style="display: flex; gap: 12px; align-items: center;">
            <el-button type="primary" @click="handleManualReconnect" :loading="manualReconnectLoading">
              重新连接
            </el-button>
            <el-button @click="handleOfflineMode">
              离线模式
            </el-button>
          </div>
        </div>
        
        <div class="reconnect-progress" v-else>
          <p style="margin: 16px 0; color: #666;">
            正在尝试重新连接... ({{ chatStore.reconnectAttempts }}/{{ chatStore.maxReconnectAttempts }})
          </p>
          <el-progress 
            :percentage="(chatStore.reconnectAttempts / chatStore.maxReconnectAttempts) * 100"
            :show-text="false"
            :stroke-width="6"
          />
        </div>
      </div>
      
      <template #footer v-if="!chatStore.isReconnecting">
        <el-button @click="hideReconnectDialog">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
// 获取消息发送者头像
const getSenderAvatar = (message) => {
  // 优先使用API返回的sender信息
  if (message.sender && message.sender.avatar) {
    return message.sender.avatar
  }
  // 回退到原有逻辑
  if (message.sender_id === authStore.user?.id) {
    return getMyAvatar()
  }
  return 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'
}
import { ref, reactive, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  ArrowLeft, ArrowRight, Plus, Search, Phone, VideoPlay, MoreFilled, ChatDotRound, 
  User, Bell, Paperclip, Picture, Microphone, 
  Promotion, Check, Loading, CircleCheck, Select, CloseBold,
  Avatar, Edit, Setting, Camera, InfoFilled
} from '@element-plus/icons-vue'
import { useAuthStore } from '../stores/auth'
import { useChatStore } from '../stores/chat'
import { userApi, friendApi, conversationApi, uploadApi } from '../api/chat'

const router = useRouter()
const authStore = useAuthStore()
const chatStore = useChatStore()

const messageInput = ref('')
const messagesContainer = ref()
const messageListRef = ref()
const fileInput = ref()
const showCreateDialog = ref(false)
const userSearchLoading = ref(false)
const searchResults = ref([])
const userSearchResults = ref([])
const userSearchText = ref('')
const showSendRequestDialog = ref(false)
const selectedUser = ref(null)

const conversations = computed(() => chatStore.conversations)
const currentConversation = computed(() => chatStore.currentConversation)
const currentMessages = computed(() => {
  if (!currentConversation.value) {
    return []
  }
  
  // 尝试获取ID，兼容大小写
  const conversationId = getConversationId(currentConversation.value)
  if (!conversationId) {
    return []
  }
  
  const messages = chatStore.getMessages(conversationId)
  return messages
})

const createForm = reactive({
  type: 'single',
  title: '',
  participant_ids: []
})

// 初始化
onMounted(async () => {
  // 检查登录状态，如果未登录则跳转
  if (!authStore.isLoggedIn || !authStore.token) {
    console.log('用户未登录，跳转到登录页面')
    router.push('/login')
    return
  }

  // 连接 WebSocket
  chatStore.connectWebSocket(authStore.token)
  
  // 加载会话列表
  await loadConversations()
  
  // 如果当前路由有查询参数指示显示通讯录，则切换到通讯录视图
  if (router.currentRoute.value.query.view === 'contacts') {
    await switchToContacts()
  }
  
  // 添加好友请求相关的事件监听器
  window.addEventListener('friendRequestReceived', handleFriendRequestReceived)
  window.addEventListener('friendRequestResult', handleFriendRequestResult)
  
  // 添加WebSocket连接状态事件监听器
  window.addEventListener('websocketConnected', handleWebSocketConnected)
  window.addEventListener('websocketReconnecting', handleWebSocketReconnecting)
  window.addEventListener('websocketReconnectFailed', handleWebSocketReconnectFailed)
  
  // 添加token过期事件监听器
  window.addEventListener('tokenExpired', handleTokenExpired)
})

onUnmounted(() => {
  chatStore.disconnectWebSocket()
  // 移除事件监听器
  window.removeEventListener('friendRequestReceived', handleFriendRequestReceived)
  window.removeEventListener('friendRequestResult', handleFriendRequestResult)
  window.removeEventListener('websocketConnected', handleWebSocketConnected)
  window.removeEventListener('websocketReconnecting', handleWebSocketReconnecting)
  window.removeEventListener('websocketReconnectFailed', handleWebSocketReconnectFailed)
  window.removeEventListener('tokenExpired', handleTokenExpired)
})

// 监听当前会话变化，加载消息
watch(currentConversation, async (newConv, oldConv) => {
  // 兼容大小写ID字段
  const conversationId = newConv && getConversationId(newConv)
  if (newConv && conversationId) {
    await loadMessages(conversationId)
    scrollToBottom()
  }
})

// 监听会话列表变化，处理新会话通知
watch(conversations, (newConversations, oldConversations) => {
  // 检查是否有新增的会话
  if (oldConversations && newConversations.length > oldConversations.length) {
    // 有新会话添加，检查是否有未选中的新会话
    const newConversation = newConversations.find(conv => 
      !oldConversations.some(oldConv => getConversationId(oldConv) === getConversationId(conv))
    )
    
    // 如果当前没有选中会话，自动选择新会话
    if (newConversation && !currentConversation.value) {
      chatStore.setCurrentConversation(newConversation)
    }
  }
}, { deep: true })

// 加载会话列表
const loadConversations = async () => {
  try {
    const response = await conversationApi.getList()
    
    // 处理不同的响应格式
    let conversations = []
    if (response.data && response.data.conversations) {
      conversations = response.data.conversations
    } else if (response.conversations) {
      conversations = response.conversations
    } else if (Array.isArray(response)) {
      conversations = response
    }
    
    chatStore.setConversations(conversations)
  } catch (error) {
    console.error('加载会话列表失败:', error)
    ElMessage.error('加载会话列表失败')
  }
}

// 加载消息
const loadMessages = async (conversationId) => {
  if (!conversationId) {
    return
  }
  
  try {
    const response = await conversationApi.getMessages(conversationId)
    
    // 检查响应状态
    if (response.code !== 0) {
      return
    }
    
    // 处理不同的响应格式
    let messages = []
    if (response.data && response.data.messages) {
      messages = response.data.messages || []
      
      if (messages === null) {
        messages = []
      }
    } else if (response.messages) {
      messages = response.messages
    } else if (Array.isArray(response)) {
      messages = response
    } else if (response.code === 0 && response.data) {
      // 专门处理后端返回的格式 {code: 0, data: {messages: [...]}}
      messages = response.data.messages || []
    }
    
    // 按时间排序，最早的在前面，最新的在后面
    messages.sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime())
    
    // 使用chatStore的方法来设置消息，确保响应式更新
    chatStore.setMessages(conversationId, messages)
    
    // 验证消息是否正确设置
    const storedMessages = chatStore.getMessages(conversationId)
  } catch (error) {
    console.error('加载消息失败:', error)
    ElMessage.error('加载消息失败')
  }
}

// 获取会话ID的辅助函数，兼容大小写
const getConversationId = (conv) => {
  return conv && (conv.id || conv.ID)
}

// 选择会话
const selectConversation = async (conv) => {
  const convId = getConversationId(conv)
  
  chatStore.setCurrentConversation(conv)
  // 移除重复的 loadMessages 调用，因为 watch 会自动处理
}

// 发送消息
const sendMessage = async () => {
  if (!messageInput.value.trim() || !currentConversation.value) return

  // 检查连接状态
  if (!chatStore.isConnected && !chatStore.isReconnecting) {
    ElMessage.warning('网络连接已断开，请等待重连或手动重连后再发送消息')
    return
  }

  const messageContent = messageInput.value.trim()
  messageInput.value = '' // 立即清空输入框

  // 解析消息中的 @mentions
  const mentions = parseMentions(messageContent)

  // 生成客户端消息ID
  const clientMsgId = generateClientMsgId()

  try {
    // 先尝试通过 WebSocket 发送
    if (chatStore.isConnected) {
      const message = {
        type: 'message_send',
        client_id: getDeviceId(),
        client_msg_id: clientMsgId,
        ts: Date.now(),
        version: '1.0',
        payload: {
          conversation_id: currentConversation.value.id,
          type: 'text',
          content: messageContent,
          attachments: [],
          mentions: mentions,
          metadata: {
            edited: false,
            priority: 'normal'
          }
        }
      }
      
      // 立即添加到本地消息列表（乐观更新）
      const localMessage = {
        id: clientMsgId,
        conversation_id: currentConversation.value.id,
        sender_id: authStore.user?.id,
        type: 'text',
        content: messageContent,
        created_at: new Date().toISOString(),
        status: 'sending'
      }
      chatStore.addMessage(localMessage)
      
      // 发送消息
      chatStore.sendMessage(message)
      
      // 设置超时处理，如果5秒内没有收到ACK，标记为失败
      setTimeout(() => {
        const messages = chatStore.getMessages(currentConversation.value.id)
        const msg = messages.find(m => m.id === clientMsgId)
        if (msg && msg.status === 'sending') {
          chatStore.updateMessageStatus(clientMsgId, 'failed')
        }
      }, 5000)
      
    } else {
      // WebSocket 未连接但在重连中，提示用户等待
      if (chatStore.isReconnecting) {
        ElMessage.info('正在重连中，请稍后再试...')
        messageInput.value = messageContent // 恢复输入内容
        return
      }
      
      // WebSocket 未连接，使用 REST API fallback
      const restData = {
        type: 'text',
        content: messageContent
      }
      
      const response = await conversationApi.sendMessage(currentConversation.value.id, restData)
      
      if (response.message || response.data?.message) {
        const newMessage = response.message || response.data.message
        chatStore.addMessage(newMessage)
        ElMessage.success('消息发送成功')
      }
    }
  } catch (error) {
    console.error('发送消息失败:', error)
    ElMessage.error('发送消息失败，请重试')
    // 发送失败，恢复输入框内容
    messageInput.value = messageContent
    // 如果是WebSocket发送失败，更新消息状态为失败
    if (chatStore.isConnected) {
      chatStore.updateMessageStatus(clientMsgId, 'failed')
    }
  }
}

// 重发消息
const resendMessage = async (failedMessage) => {
  if (!currentConversation.value || !failedMessage) return

  // 更新消息状态为发送中
  chatStore.updateMessageStatus(failedMessage.id, 'sending')

  // 解析消息中的 @mentions
  const mentions = parseMentions(failedMessage.content)

  try {
    // 先尝试通过 WebSocket 发送
    if (chatStore.isConnected) {
      const message = {
        type: 'message_send',
        client_id: getDeviceId(),
        client_msg_id: failedMessage.id, // 使用原来的ID
        ts: Date.now(),
        version: '1.0',
        payload: {
          conversation_id: currentConversation.value.id,
          type: failedMessage.type,
          content: failedMessage.content,
          attachments: [],
          mentions: mentions,
          metadata: {
            edited: false,
            priority: 'normal'
          }
        }
      }
      
      chatStore.sendMessage(message)
      
      // 设置超时处理，如果5秒内没有收到ACK，标记为失败
      setTimeout(() => {
        const messages = chatStore.getMessages(currentConversation.value.id)
        const msg = messages.find(m => m.id === failedMessage.id)
        if (msg && msg.status === 'sending') {
          chatStore.updateMessageStatus(failedMessage.id, 'failed')
        }
      }, 5000)
      
    } else {
      // WebSocket 未连接，使用 REST API fallback
      const restData = {
        type: failedMessage.type,
        content: failedMessage.content
      }
      
      const response = await conversationApi.sendMessage(currentConversation.value.id, restData)
      
      if (response.message || response.data?.message) {
        // 更新为成功状态
        chatStore.updateMessageStatus(failedMessage.id, 'sent')
        ElMessage.success('消息重发成功')
      }
    }
  } catch (error) {
    console.error('重发消息失败:', error)
    ElMessage.error('重发消息失败，请重试')
    // 重发失败，保持失败状态
    chatStore.updateMessageStatus(failedMessage.id, 'failed')
  }
}

// 生成客户端消息ID
const generateClientMsgId = () => {
  // 生成类似 "c123e4567-e89b-12d3-a456-426614174000" 格式的ID
  const timestamp = Date.now().toString(16) // 转为16进制
  const random = Math.random().toString(16).substr(2, 8)
  const random2 = Math.random().toString(16).substr(2, 4)
  const random3 = Math.random().toString(16).substr(2, 4)
  const random4 = Math.random().toString(16).substr(2, 12)
  
  return `c${timestamp}-${random}-${random2}-${random3}-${random4}`
}

// 解析消息中的 @mentions
const parseMentions = (content) => {
  const mentions = []
  // 简单的 @mention 解析，实际应用中可能需要更复杂的逻辑
  // 匹配 @用户名 或 @用户ID 格式
  const mentionRegex = /@(\w+)/g
  let match
  
  while ((match = mentionRegex.exec(content)) !== null) {
    mentions.push({
      user_id: match[1], // 这里假设用户名就是用户ID，实际应用中需要转换
      offset: match.index,
      length: match[0].length
    })
  }
  
  return mentions
}

// 生成或获取设备ID
const getDeviceId = () => {
  let deviceId = localStorage.getItem('device_id')
  if (!deviceId) {
    deviceId = 'web-' + Math.random().toString(36).substr(2, 12)
    localStorage.setItem('device_id', deviceId)
  }
  return deviceId
}

// 文件选择
const handleFileUpload = async (event) => {
  const files = Array.from(event.target.files)
  if (!files.length || !currentConversation.value) return

  for (const file of files) {
    try {
      ElMessage.info(`正在上传 ${file.name}...`)
      
      // 生成客户端消息ID
      const clientMsgId = generateClientMsgId()
      
      // 使用新的上传并发送消息接口
      const response = await uploadApi.uploadAndSend(
        file, 
        currentConversation.value.id, 
        clientMsgId
      )
      
      if (response.code === 0) {
        ElMessage.success(`${file.name} 上传并发送成功`)
        
        // 立即在本地显示消息（乐观更新）
        const localMessage = {
          id: response.data.message_id || clientMsgId,
          conversation_id: currentConversation.value.id,
          sender_id: authStore.user?.id,
          type: response.data.type, // 'image' 或 'video'
          content: response.data.url, // 文件URL
          created_at: new Date().toISOString(),
          status: 'sent'
        }
        chatStore.addMessage(localMessage)
      }
    } catch (error) {
      console.error('文件上传失败:', error)
      ElMessage.error(`${file.name} 上传失败`)
    }
  }
  
  // 清空文件输入
  event.target.value = ''
}

// 按键处理
const handleKeyDown = (event) => {
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    sendMessage()
  }
}

// 搜索用户
const searchUsers = async (query) => {
  if (!query || query.trim().length === 0) {
    searchResults.value = []
    return
  }
  
  userSearchLoading.value = true
  try {
    const response = await userApi.searchUsers(query.trim())
    searchResults.value = response.data?.users || response.users || []
  } catch (error) {
    console.error('搜索用户错误:', error)
    ElMessage.error('搜索用户失败')
    searchResults.value = []
  } finally {
    userSearchLoading.value = false
  }
}

// 创建会话
const createConversation = async () => {
  if (!createForm.participant_ids.length) {
    ElMessage.warning('请选择参与者')
    return
  }

  try {
    // 如果是单聊，先检查是否已存在会话
    if (createForm.type === 'single' && createForm.participant_ids.length === 1) {
      const targetUserId = createForm.participant_ids[0]
      
      const checkResponse = await conversationApi.checkExisting(targetUserId)
      
      if (checkResponse.data?.exists) {
        // 会话已存在，直接打开该会话
        const existingConversation = checkResponse.data.conversation
        const existingConvId = getConversationId(existingConversation)
        
        // 重新加载会话列表
        await loadConversations()
        
        // 在会话列表中找到对应的会话（因为列表可能包含更多信息）
        const conversationInList = conversations.value.find(conv => getConversationId(conv) === existingConvId)
        if (conversationInList) {
          chatStore.setCurrentConversation(conversationInList)
          // 移除手动调用 loadMessages，因为 watch 会自动处理
        } else {
          // 如果在列表中没找到，使用从API返回的会话
          chatStore.setCurrentConversation(existingConversation)
          // 移除手动调用 loadMessages，因为 watch 会自动处理
        }
        
        // 关闭对话框并重置表单
        showCreateDialog.value = false
        Object.assign(createForm, {
          type: 'single',
          title: '',
          participant_ids: []
        })
        searchResults.value = []
        
        ElMessage.success('已打开现有会话')
        return
      }
    }

    // 会话不存在，创建新会话
    // 将 participant_ids 转换为数字数组，因为后端期望 uint64 类型
    const requestData = {
      ...createForm,
      participant_ids: createForm.participant_ids.map(id => Number(id))
    }
    
    const response = await conversationApi.create(requestData)
    
    if (response.conversation || response.data?.conversation) {
      // 获取创建的会话信息
      const newConversation = response.conversation || response.data.conversation
      
      // 重新加载会话列表
      await loadConversations()
      
      // 自动选择新创建的会话
      chatStore.setCurrentConversation(newConversation)
      
      // 移除手动调用 loadMessages，因为 watch 会自动处理
      
      // 关闭对话框并重置表单
      showCreateDialog.value = false
      Object.assign(createForm, {
        type: 'single',
        title: '',
        participant_ids: []
      })
      searchResults.value = []
      
      ElMessage.success('会话创建成功')
    }
  } catch (error) {
    ElMessage.error('创建会话失败')
  }
}

// 下拉菜单处理
const handleCommand = (command) => {
  switch (command) {
    case 'friends':
      router.push('/friends')
      break
    case 'profile':
      openUserProfileDialog()
      break
    case 'logout':
      handleLogout()
      break
  }
}

const goBack = () => {
  // 在移动端返回上一页，在桌面端可以隐藏侧边栏
  if (window.innerWidth <= 1024) {
    router.go(-1)
  }
}

const handleLogout = async () => {
  try {
    await ElMessageBox.confirm('确定要退出登录吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    chatStore.disconnectWebSocket()
    authStore.logout()
    router.push('/login')
  } catch {
    // 用户取消
  }
}

// 工具函数
const getConversationName = (conv) => {
  if (conv.title && conv.title.trim()) {
    return conv.title
  }
  
  // 如果没有标题，根据类型生成默认名称
  if (conv.type === 'single') {
    return `私聊 #${getConversationId(conv)}`
  } else if (conv.type === 'group') {
    return `群聊 #${getConversationId(conv)}`
  }
  
  return `会话 #${getConversationId(conv)}`
}

const getConversationAvatar = (conv) => {
  // 如果是群聊，返回群头像，否则返回对方头像
  return conv.avatar || 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'
}

const getLastMessage = (conv) => {
  const messages = chatStore.getMessages(getConversationId(conv))
  if (!messages || messages.length === 0) {
    return '暂无消息'
  }
  
  // 获取最新的一条消息（按时间排序，最后一条是最新的）
  const lastMessage = messages[messages.length - 1]
  
  // 根据消息类型格式化显示
  switch (lastMessage.type) {
    case 'image':
      return '[图片]'
    case 'video':
      return '[视频]'
    case 'file':
      return '[文件]'
    case 'audio':
      return '[语音]'
    case 'text':
    default:
      // 文本消息，如果超过20个字符就截断并显示省略号
      const content = lastMessage.content || ''
      if (content.length > 20) {
        return content.substring(0, 20) + '...'
      }
      return content
  }
}

const getUnreadCount = (convId) => {
  const conv = conversations.value.find(c => getConversationId(c) === convId)
  return conv?.unread_count || 0
}

const isMyMessage = (message) => {
  // 优先使用API返回的is_my_message字段，这样可以正确标识当前登录用户的消息
  if (message.hasOwnProperty('is_my_message')) {
    const result = message.is_my_message
    return result
  }
  
  // 回退到比较sender_id（当API没有返回is_my_message时）
  const isMe = message.sender_id === authStore.user?.id
  return isMe
}

const getSenderName = (message) => {
  // 优先使用API返回的sender信息
  if (message.sender && message.sender.nickname) {
    return message.sender.nickname
  }
  // 回退到原有逻辑
  if (message.sender_id === authStore.user?.id) {
    return authStore.user.nickname || '我'
  }
  return `用户${message.sender_id}`
}


// 获取自己的头像（优先缓存）
const getMyAvatar = () => {
  if (authStore.user && authStore.user.avatar_url) {
    return authStore.user.avatar_url
  }
  // 默认头像
  return 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'
}

// 获取自己的昵称（优先缓存）
const getMyNickname = () => {
  if (authStore.user && authStore.user.nickname) {
    return authStore.user.nickname
  }
  return '我'
}

const getMessageTypeText = (type) => {
  const typeMap = {
    text: '文本',
    image: '图片',
    file: '文件',
    video: '视频',
    audio: '语音'
  }
  return typeMap[type] || '未知消息'
}

const previewImage = (src) => {
  // TODO: 实现图片预览
  window.open(src, '_blank')
}

const formatTime = (time) => {
  if (!time) return ''
  const date = new Date(time)
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  
  // 今天
  if (diff < 24 * 60 * 60 * 1000) {
    return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }
  // 昨天
  else if (diff < 48 * 60 * 60 * 1000) {
    return '昨天'
  }
  // 本周
  else if (diff < 7 * 24 * 60 * 60 * 1000) {
    const days = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
    return days[date.getDay()]
  }
  // 更早
  else {
    return date.toLocaleDateString('zh-CN')
  }
}

const formatMessageTime = (time) => {
  if (!time) return ''
  return new Date(time).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

const scrollToBottom = () => {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

// 监听消息变化，自动滚动到底部
watch(currentMessages, () => {
  scrollToBottom()
}, { deep: true })

// 侧边栏视图控制
const activeView = ref('chats') // 'chats' 或 'contacts'
const chatSearchKeyword = ref('')
const contactSearchKeyword = ref('')

// 通讯录相关数据
const friends = ref([])
const friendRequests = ref([])
const friendGroups = ref(['好友', '同事', '朋友', '家人'])
const expandedGroups = ref({
  '好友': true,
  '同事': true,
  '朋友': true,
  '家人': true
})
const showAddFriendDialog = ref(false)
const showEditRemarkDialog = ref(false)
const showFriendDetailDialog = ref(false)
const showDeleteFriendDialog = ref(false)
const showGroupManageDialog = ref(false)
const showChangeGroupDialog = ref(false)
const selectedFriend = ref(null)
const addFriendLoading = ref(false)
const deleteFriendLoading = ref(false)
const acceptRequestLoading = ref(false)
const rejectRequestLoading = ref(false)
const changeGroupLoading = ref(false)
const newGroupName = ref('')
const changeGroupForm = reactive({
  group: ''
})
const updateRemarkLoading = ref(false)
const remarkForm = reactive({
  remark: ''
})

// 网络连接状态相关
const showConnectionNotification = ref(false)
const connectionNotification = reactive({
  title: '',
  message: '',
  type: 'info',
  duration: 3000,
  showClose: true
})
const showReconnectDialog = ref(false)
const reconnectDialogMessage = ref('')
const manualReconnectLoading = ref(false)

const addFriendForm = reactive({
  message: '我是你的朋友',
  toUserId: null,
})

// 个人信息编辑相关
const showUserProfileDialog = ref(false)
const updateProfileLoading = ref(false)
const avatarInput = ref()
const profileFormRef = ref()
const userProfileForm = reactive({
  username: '',
  nickname: '',
  email: '',
  phone: '',
  bio: '',
  avatar_url: ''
})

// 表情选择器相关
const showEmojiPicker = ref(false)
const activeEmojiCategory = ref('smileys')
const emojiCategories = ref([
  {
    name: 'smileys',
    icon: '😀',
    emojis: [
      '😀', '😃', '😄', '😁', '😆', '😅', '🤣', '😂', '🙂', '🙃',
      '😉', '😊', '😇', '🥰', '😍', '🤩', '😘', '😗', '😚', '😙',
      '😋', '😛', '😜', '🤪', '😝', '🤑', '🤗', '🤭', '🤫', '🤔',
      '🤐', '🤨', '😐', '😑', '😶', '😏', '😒', '🙄', '😬', '🤥',
      '😔', '😪', '🤤', '😴', '😷', '🤒', '🤕', '🤢', '🤮', '🤧',
      '🥵', '🥶', '🥴', '😵', '🤯', '🤠', '🥳', '😎', '🤓', '🧐'
    ]
  },
  {
    name: 'gestures',
    icon: '👍',
    emojis: [
      '👋', '🤚', '🖐', '✋', '🖖', '👌', '🤏', '✌', '🤞', '🤟',
      '🤘', '🤙', '👈', '👉', '👆', '🖕', '👇', '☝', '👍', '👎',
      '👊', '✊', '🤛', '🤜', '👏', '🙌', '👐', '🤲', '🤝', '🙏',
      '✍', '💅', '🤳', '💪', '🦾', '🦿', '🦵', '🦶', '👂', '🦻'
    ]
  },
  {
    name: 'hearts',
    icon: '❤️',
    emojis: [
      '❤️', '🧡', '💛', '💚', '💙', '💜', '🖤', '🤍', '🤎', '💔',
      '❣️', '💕', '💞', '💓', '💗', '💖', '💘', '💝', '💟', '♥️',
      '💋', '💯', '💢', '💥', '💫', '💦', '💨', '🕳', '💣', '💬',
      '👁‍🗨', '🗨', '🗯', '💭', '💤', '💮', '🏆', '🥇', '🥈', '🥉'
    ]
  },
  {
    name: 'animals',
    icon: '🐶',
    emojis: [
      '🐶', '🐱', '🐭', '🐹', '🐰', '🦊', '🐻', '🐼', '🐨', '🐯',
      '🦁', '🐮', '🐷', '🐽', '🐸', '🐵', '🙈', '🙉', '🙊', '🐒',
      '🐔', '🐧', '🐦', '🐤', '🐣', '🐥', '🦆', '🦅', '🦉', '🦇',
      '🐺', '🐗', '🐴', '🦄', '🐝', '🐛', '🦋', '🐌', '🐞', '🐜'
    ]
  },
  {
    name: 'food',
    icon: '🍎',
    emojis: [
      '🍎', '🍐', '🍊', '🍋', '🍌', '🍉', '🍇', '🍓', '🍈', '🍒',
      '🍑', '🥭', '🍍', '🥥', '🥝', '🍅', '🍆', '🥑', '🥦', '🥬',
      '🥒', '🌶', '🌽', '🥕', '🧄', '🧅', '🥔', '🍠', '🥐', '🍞',
      '🥖', '🥨', '🧀', '🥚', '🍳', '🧈', '🥞', '🧇', '🥓', '🥩'
    ]
  },
  {
    name: 'activities',
    icon: '⚽',
    emojis: [
      '⚽', '🏀', '🏈', '⚾', '🥎', '🎾', '🏐', '🏉', '🥏', '🎱',
      '🪀', '🏓', '🏸', '🏒', '🏑', '🥍', '🏏', '🥅', '⛳', '🪁',
      '🏹', '🎣', '🤿', '🥊', '🥋', '🎽', '🛹', '🛷', '⛸', '🥌',
      '🎿', '⛷', '🏂', '🪂', '🏋️‍♀️', '🏋️‍♂️', '🤸‍♀️', '🤸‍♂️', '⛹️‍♀️', '⛹️‍♂️'
    ]
  }
])

// 表情名称映射（用于tooltip）
const emojiNames = ref({
  '😀': '开心',
  '😃': '高兴',
  '😄': '大笑',
  '😁': '露齿笑',
  '😆': '眯眼笑',
  '😅': '苦笑',
  '🤣': '笑哭',
  '😂': '喜极而泣',
  '🙂': '微笑',
  '🙃': '倒脸',
  '😉': '眨眼',
  '😊': '开心',
  '😇': '天使',
  '🥰': '爱心眼',
  '😍': '花痴',
  '🤩': '星星眼',
  '😘': '飞吻',
  '😗': '亲亲',
  '😚': '闭眼亲',
  '😙': '亲脸',
  '😋': '美味',
  '😛': '吐舌',
  '😜': '调皮',
  '🤪': '疯狂',
  '😝': '闭眼吐舌',
  '🤑': '财迷',
  '🤗': '拥抱',
  '🤭': '捂嘴笑',
  '🤫': '嘘',
  '🤔': '思考',
  '👍': '赞',
  '👎': '踩',
  '👌': 'OK',
  '✌️': '胜利',
  '🤞': '祈祷',
  '👋': '挥手',
  '👏': '鼓掌',
  '🙏': '合十',
  '❤️': '红心',
  '💛': '黄心',
  '💚': '绿心',
  '💙': '蓝心',
  '💜': '紫心',
  '🖤': '黑心',
  '🤍': '白心',
  '💔': '心碎',
  '💯': '一百分'
})

// 表单验证规则
const profileRules = {
  nickname: [
    { max: 20, message: '昵称长度不能超过20个字符', trigger: 'blur' }
  ],
  email: [
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号格式', trigger: 'blur' }
  ],
  bio: [
    { max: 100, message: '个性签名长度不能超过100个字符', trigger: 'blur' }
  ]
}

// 计算属性
const filteredConversations = computed(() => {
  if (!chatSearchKeyword.value) return conversations.value
  return conversations.value.filter(conv => 
    getConversationName(conv).toLowerCase().includes(chatSearchKeyword.value.toLowerCase())
  )
})

const filteredContacts = computed(() => {
  if (!contactSearchKeyword.value) return friends.value
  return friends.value.filter(friend => 
    (friend.nickname || '').toLowerCase().includes(contactSearchKeyword.value.toLowerCase()) ||
    (friend.remark || '').toLowerCase().includes(contactSearchKeyword.value.toLowerCase()) ||
    (friend.username || '').toLowerCase().includes(contactSearchKeyword.value.toLowerCase())
  )
})

// 检查是否有搜索结果
const hasSearchResults = computed(() => {
  if (!contactSearchKeyword.value) return true
  return friendGroups.value.some(group => getFriendsInGroup(group).length > 0)
})

// 搜索结果数量统计
const searchResultCount = computed(() => {
  if (!contactSearchKeyword.value) return ''
  const total = friendGroups.value.reduce((count, group) => {
    return count + getFriendsInGroup(group).length
  }, 0)
  return total > 0 ? `${total}个结果` : '无结果'
})

// 获取可用的首字母列表
const availableLetters = computed(() => {
  const letters = new Set()
  friends.value.forEach(friend => {
    const name = friend.nickname || friend.username || ''
    if (name) {
      const firstChar = name[0].toUpperCase()
      // 只显示有好友的字母
      if (/[A-Z]/.test(firstChar)) {
        letters.add(firstChar)
      } else if (/[\u4e00-\u9fa5]/.test(firstChar)) {
        // 中文字符显示为 #
        letters.add('#')
      }
    }
  })
  
  // 排序：字母在前，# 在后
  const sortedLetters = Array.from(letters).sort((a, b) => {
    if (a === '#') return 1
    if (b === '#') return -1
    return a.localeCompare(b)
  })
  
  return sortedLetters
})

const pendingRequests = computed(() => 
  friendRequests.value.filter(req => 
    req.status === 'pending' && (req.to_user_id === authStore.user?.id || req.to_user?.id === authStore.user?.id)
  )
)

const sentRequests = computed(() => 
  friendRequests.value.filter(req => 
    req.status === 'pending' && (req.from_user_id === authStore.user?.id || req.from_user?.id === authStore.user?.id)
  )
)

// 导航方法
const switchToContacts = async () => {
  activeView.value = 'contacts'
  // 加载好友数据
  await loadFriends()
  await loadFriendRequests()
}

const goToProfile = () => {
  // TODO: 实现个人资料页面
  ElMessage.info('个人资料功能即将上线')
}

// 通讯录相关方法
const loadFriends = async () => {
  try {
    const response = await friendApi.getFriends()
    friends.value = response.friends || response.data?.friends || []
  } catch (error) {
    console.error('加载好友列表失败:', error)
    ElMessage.error('加载好友列表失败')
  }
}

// 搜索用户
const searchForUsers = async () => {
  if (!userSearchText.value.trim()) {
    userSearchResults.value = []
    return
  }
  
  userSearchLoading.value = true
  try {
    const response = await userApi.searchUsers(userSearchText.value)
    userSearchResults.value = response.data?.users || []
  } catch (error) {
    ElMessage.error('搜索用户失败')
  } finally {
    userSearchLoading.value = false
  }
}

// 判断是否已经是好友
const isAlreadyFriend = (userId) => {
  return friends.value.some(friend => friend.user_id === userId || friend.friend_id === userId)
}

// 获取添加按钮文本
const getAddButtonText = (user) => {
  if (user.id === authStore.user?.id) {
    return '这是你自己'
  }
  if (isAlreadyFriend(user.id)) {
    return '已是好友'
  }
  return '添加好友'
}

// 准备添加好友
const prepareAddFriend = (user) => {
  selectedUser.value = user
  addFriendForm.message = `我是${authStore.user?.nickname || '你的朋友'}`
  addFriendForm.toUserId = user.id  // 使用数字类型的ID
  showSendRequestDialog.value = true
  showAddFriendDialog.value = false
}

// 发送好友请求
const sendFriendRequest = async () => {
  if (!selectedUser.value) return
  
  addFriendLoading.value = true
  try {
    const requestData = {
      to_user_id: addFriendForm.toUserId, // 直接使用，已经是数字类型
      message: addFriendForm.message
    }
    
    await friendApi.sendRequest(requestData)
    
    ElMessage.success('好友请求发送成功')
    showSendRequestDialog.value = false
    await loadFriendRequests()
  } catch (error) {
    console.error('发送好友请求失败:', error)
    ElMessage.error(error.response?.data?.message || '发送好友请求失败')
  } finally {
    addFriendLoading.value = false
  }
}

const loadFriendRequests = async () => {
  try {
    const response = await friendApi.getRequests()
    friendRequests.value = response.requests || response.data?.requests || []
  } catch (error) {
    console.error('加载好友请求失败:', error)
    ElMessage.error('加载好友请求失败')
  }
}

// 接受好友请求
const acceptRequest = async (request) => {
  acceptRequestLoading.value = true
  try {
    await friendApi.acceptRequest(request.id)
    ElMessage.success('已接受好友请求')
    await loadFriends()
    await loadFriendRequests()
  } catch (error) {
    console.error('接受好友请求失败:', error)
    ElMessage.error('接受好友请求失败')
  } finally {
    acceptRequestLoading.value = false
  }
}

// 拒绝好友请求
const rejectRequest = async (request) => {
  rejectRequestLoading.value = true
  try {
    await friendApi.rejectRequest(request.id)
    ElMessage.success('已拒绝好友请求')
    await loadFriendRequests()
  } catch (error) {
    console.error('拒绝好友请求失败:', error)
    ElMessage.error('拒绝好友请求失败')
  } finally {
    rejectRequestLoading.value = false
  }
}

// 取消已发送的好友请求
const cancelRequest = async (request) => {
  try {
    await ElMessageBox.confirm('确定要取消这个好友请求吗？', '确认取消', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await friendApi.rejectRequest(request.id) // 使用相同的API取消请求
    ElMessage.success('已取消好友请求')
    await loadFriendRequests()
  } catch (error) {
    if (error === 'cancel') return // 用户取消操作
    console.error('取消好友请求失败:', error)
    ElMessage.error('取消好友请求失败')
  }
}

// 显示编辑备注对话框
const openEditRemarkDialog = (friend) => {
  selectedFriend.value = friend
  remarkForm.remark = friend.remark || ''
  showEditRemarkDialog.value = true
}

// 更新好友备注
const updateFriendRemark = async () => {
  if (!selectedFriend.value) return
  
  updateRemarkLoading.value = true
  try {
    await friendApi.updateFriend(selectedFriend.value.friend_id, {
      remark: remarkForm.remark
    })
    
    ElMessage.success('备注修改成功')
    showEditRemarkDialog.value = false
    
    // 更新本地数据
    const index = friends.value.findIndex(f => f.friend_id === selectedFriend.value.friend_id)
    if (index !== -1) {
      friends.value[index].remark = remarkForm.remark
    }
  } catch (error) {
    ElMessage.error('修改备注失败')
  } finally {
    updateRemarkLoading.value = false
  }
}

// 开始与好友聊天
const startChatWithFriend = async (friend) => {
  try {
    // 首先检查是否已存在与该好友的会话
    const checkResponse = await conversationApi.checkExisting(friend.friend_id)
    
    if (checkResponse.data?.exists) {
      // 会话已存在，直接打开该会话
      const existingConversation = checkResponse.data.conversation
      const existingConvId = getConversationId(existingConversation)
      
      // 重新加载会话列表
      await loadConversations()
      
      // 在会话列表中找到对应的会话（因为列表可能包含更多信息）
      const conversationInList = conversations.value.find(conv => getConversationId(conv) === existingConvId)
      if (conversationInList) {
        chatStore.setCurrentConversation(conversationInList)
      } else {
        // 如果在列表中没找到，使用从API返回的会话
        chatStore.setCurrentConversation(existingConversation)
      }
      
      activeView.value = 'chats'
      ElMessage.success('已打开现有会话')
      return
    }

    // 会话不存在，创建新会话
    const response = await conversationApi.create({
      type: 'single',
      participant_ids: [parseInt(friend.friend_id)]
    })
    
    if (response && (response.conversation || response.data?.conversation)) {
      const newConversation = response.conversation || response.data?.conversation
      
      // 重新加载会话列表
      await loadConversations()
      
      // 自动选择新创建的会话
      chatStore.setCurrentConversation(newConversation)
      activeView.value = 'chats'
      ElMessage.success('会话创建成功')
    }
  } catch (error) {
    console.error('创建或打开会话失败:', error)
    ElMessage.error('创建会话失败')
  }
}

// 处理好友操作
const handleFriendAction = (command, friend) => {
  selectedFriend.value = friend
  
  switch (command) {
    case 'viewProfile':
      showFriendDetailDialog.value = true
      break
    case 'changeGroup':
      changeGroupForm.group = friend.group || '好友'
      showChangeGroupDialog.value = true
      break
    case 'deleteFriend':
      showDeleteFriendDialog.value = true
      break
  }
}

// 分组相关方法
const getFriendsInGroup = (groupName) => {
  // 首先根据分组筛选，然后应用搜索过滤
  const groupFriends = friends.value.filter(friend => (friend.group || '好友') === groupName)
  
  // 如果没有搜索关键词，直接返回分组好友
  if (!contactSearchKeyword.value) {
    return groupFriends
  }
  
  // 应用搜索过滤
  return groupFriends.filter(friend => 
    (friend.nickname || '').toLowerCase().includes(contactSearchKeyword.value.toLowerCase()) ||
    (friend.remark || '').toLowerCase().includes(contactSearchKeyword.value.toLowerCase()) ||
    (friend.username || '').toLowerCase().includes(contactSearchKeyword.value.toLowerCase())
  )
}

const toggleGroupExpand = (groupName) => {
  expandedGroups.value[groupName] = !expandedGroups.value[groupName]
}

const addNewGroup = () => {
  if (!newGroupName.value.trim()) return
  
  if (friendGroups.value.includes(newGroupName.value.trim())) {
    ElMessage.warning('分组已存在')
    return
  }
  
  friendGroups.value.push(newGroupName.value.trim())
  expandedGroups.value[newGroupName.value.trim()] = true
  newGroupName.value = ''
  ElMessage.success('分组添加成功')
}

const deleteGroup = (index) => {
  const groupName = friendGroups.value[index]
  const friendsInGroup = getFriendsInGroup(groupName)
  
  if (friendsInGroup.length > 0) {
    ElMessage.warning(`该分组下有 ${friendsInGroup.length} 个好友，无法删除`)
    return
  }
  
  friendGroups.value.splice(index, 1)
  delete expandedGroups.value[groupName]
  ElMessage.success('分组删除成功')
}

const updateFriendGroup = async () => {
  if (!selectedFriend.value) return
  
  changeGroupLoading.value = true
  try {
    // 更新本地数据
    const index = friends.value.findIndex(f => f.friend_id === selectedFriend.value.friend_id)
    if (index !== -1) {
      friends.value[index].group = changeGroupForm.group
    }
    
    ElMessage.success('分组修改成功')
    showChangeGroupDialog.value = false
  } catch (error) {
    ElMessage.error('修改分组失败')
  } finally {
    changeGroupLoading.value = false
  }
}

// 格式化最后上线时间
const formatLastSeen = (lastSeen) => {
  if (!lastSeen) return ''
  const now = new Date()
  const time = new Date(lastSeen)
  const diff = now - time
  
  if (diff < 60000) return '刚刚在线'
  if (diff < 3600000) return `${Math.floor(diff / 60000)}分钟前在线`
  if (diff < 86400000) return `${Math.floor(diff / 3600000)}小时前在线`
  return `${Math.floor(diff / 86400000)}天前在线`
}

// 删除好友
const deleteFriend = async () => {
  if (!selectedFriend.value) return
  
  deleteFriendLoading.value = true
  try {
    await friendApi.deleteFriendApi(selectedFriend.value.friend_id)
    ElMessage.success('好友删除成功')
    showDeleteFriendDialog.value = false
    
    // 更新本地好友列表
    await loadFriends()
  } catch (error) {
    console.error('删除好友失败:', error)
    ElMessage.error('删除好友失败')
  } finally {
    deleteFriendLoading.value = false
  }
}

// 工具函数
const getRequestUserName = (request) => {
  // 检查是否是发给当前用户的请求（收到的）
  if ((request.to_user_id === authStore.user?.id) || (request.to_user?.id === authStore.user?.id)) {
    return request.from_user?.username || `用户${request.from_user?.id || request.from_user_id}`
  } 
  // 否则是发出的请求
  else {
    return request.to_user?.username || `用户${request.to_user?.id || request.to_user_id}`
  }
}

const getRequestUserAvatar = (request) => {
  // 检查是否是发给当前用户的请求（收到的）
  if ((request.to_user_id === authStore.user?.id) || (request.to_user?.id === authStore.user?.id)) {
    return request.from_user?.avatar_url
  } 
  // 否则是发出的请求
  else {
    return request.to_user?.avatar_url
  }
}

// 处理好友请求WebSocket通知
const handleFriendRequestReceived = (event) => {
  const payload = event.detail
  console.log('收到好友请求WebSocket通知:', payload)
  
  // 根据请求类型处理
  switch (payload.request_type) {
    case 'new':
      // 收到新的好友请求
      ElMessage.info(`收到来自 ${payload.from_user.username} 的好友请求`)
      // 自动刷新好友请求列表
      if (activeView.value === 'contacts') {
        loadFriendRequests()
      }
      break
    case 'accept':
      // 好友请求被接受
      ElMessage.success(`${payload.to_user.username} 接受了你的好友请求`)
      // 刷新好友列表和请求列表
      if (activeView.value === 'contacts') {
        loadFriends()
        loadFriendRequests()
      }
      break
    case 'reject':
      // 好友请求被拒绝
      ElMessage.warning(`${payload.to_user.username} 拒绝了你的好友请求`)
      // 刷新请求列表
      if (activeView.value === 'contacts') {
        loadFriendRequests()
      }
      break
  }
}

// 处理好友请求结果WebSocket通知
const handleFriendRequestResult = (event) => {
  const payload = event.detail
  console.log('收到好友请求结果WebSocket通知:', payload)
  
  if (payload.result === 'accepted') {
    ElMessage.success(`${payload.user.username} 接受了你的好友请求`)
  } else if (payload.result === 'rejected') {
    ElMessage.warning(`${payload.user.username} 拒绝了你的好友请求`)
  }
  
  // 刷新好友列表和请求列表
  if (activeView.value === 'contacts') {
    loadFriends()
    loadFriendRequests()
  }
}

// 搜索文本高亮功能
const highlightSearchText = (text) => {
  if (!contactSearchKeyword.value || !text) {
    return text
  }
  
  const keyword = contactSearchKeyword.value.toLowerCase()
  const regex = new RegExp(`(${keyword})`, 'gi')
  
  return text.replace(regex, '<span style="background-color: #fef2f2; color: #dc2626; font-weight: bold;">$1</span>')
}

// 搜索输入处理（防抖）
const searchInputTimeout = ref(null)
const handleSearchInput = (value) => {
  // 清除之前的定时器
  if (searchInputTimeout.value) {
    clearTimeout(searchInputTimeout.value)
  }
  
  // 设置新的定时器，300ms 后执行搜索
  searchInputTimeout.value = setTimeout(() => {
    // 这里可以添加搜索性能优化逻辑
    console.log('搜索关键词:', value)
  }, 300)
}

// 跳转到指定字母的好友
const jumpToLetter = (letter) => {
  // 临时设置搜索关键词来定位到指定字母开头的好友
  const targetFriends = friends.value.filter(friend => {
    const name = friend.nickname || friend.username || ''
    if (!name) return false
    
    const firstChar = name[0].toUpperCase()
    if (letter === '#') {
      // 中文或其他字符
      return !/[A-Z]/.test(firstChar)
    } else {
      return firstChar === letter
    }
  })
  
  if (targetFriends.length > 0) {
    // 展开包含目标好友的分组
    friendGroups.value.forEach(group => {
      const groupFriends = friends.value.filter(friend => (friend.group || '好友') === group)
      const hasTargetFriend = groupFriends.some(friend => targetFriends.includes(friend))
      if (hasTargetFriend) {
        expandedGroups.value[group] = true
      }
    })
    
    // 短暂高亮显示
    contactSearchKeyword.value = letter === '#' ? '' : letter
    setTimeout(() => {
      if (contactSearchKeyword.value === letter || (letter === '#' && contactSearchKeyword.value === '')) {
        contactSearchKeyword.value = ''
      }
    }, 1500)
  }
}

// 清空搜索
const clearSearch = () => {
  contactSearchKeyword.value = ''
}

// 当搜索关键词改变时，自动展开所有有结果的分组
watch(contactSearchKeyword, (newKeyword) => {
  if (newKeyword) {
    // 展开所有有搜索结果的分组
    friendGroups.value.forEach(group => {
      if (getFriendsInGroup(group).length > 0) {
        expandedGroups.value[group] = true
      }
    })
  }
})

// 个人信息相关方法
const openUserProfileDialog = async () => {
  try {
    // 获取最新的用户信息
    const response = await userApi.getProfile()
    const userInfo = response.data || response
    
    // 填充表单数据
    Object.assign(userProfileForm, {
      username: userInfo.username || authStore.user?.username || '',
      nickname: userInfo.nickname || authStore.user?.nickname || '',
      email: userInfo.email || authStore.user?.email || '',
      phone: userInfo.phone || authStore.user?.phone || '',
      bio: userInfo.bio || authStore.user?.bio || '',
      avatar_url: userInfo.avatar_url || authStore.user?.avatar_url || authStore.user?.avatar || ''
    })
    
    showUserProfileDialog.value = true
  } catch (error) {
    console.error('获取用户信息失败:', error)
    // 如果API调用失败，使用本地缓存的用户信息
    Object.assign(userProfileForm, {
      username: authStore.user?.username || '',
      nickname: authStore.user?.nickname || '',
      email: authStore.user?.email || '',
      phone: authStore.user?.phone || '',
      bio: authStore.user?.bio || '',
      avatar_url: authStore.user?.avatar_url || authStore.user?.avatar || ''
    })
    
    ElMessage.warning('无法获取最新用户信息，显示缓存数据')
    showUserProfileDialog.value = true
  }
}

const selectAvatar = () => {
  avatarInput.value?.click()
}

const handleAvatarUpload = async (event) => {
  const file = event.target.files[0]
  if (!file) return
  
  // 检查文件类型
  if (!file.type.startsWith('image/')) {
    ElMessage.error('请选择图片文件')
    return
  }
  
  // 检查文件大小 (5MB)
  if (file.size > 5 * 1024 * 1024) {
    ElMessage.error('图片大小不能超过5MB')
    return
  }
  
  try {
    ElMessage.info('正在上传头像...')
    
    // 上传头像
    const response = await uploadApi.upload(file)
    
    if (response.code === 0 && response.data?.url) {
      userProfileForm.avatar_url = response.data.url
      
      // 立即更新本地用户状态（临时解决方案）
      const updatedUser = { 
        ...authStore.user, 
        avatar_url: response.data.url,
        avatar: response.data.url  // 兼容不同的字段名
      }
      authStore.setUser(updatedUser)
      
      ElMessage.success('头像上传成功')
    } else {
      throw new Error(response.message || '上传失败')
    }
  } catch (error) {
    console.error('头像上传失败:', error)
    ElMessage.error(error.response?.data?.message || error.message || '头像上传失败，请重试')
  }
  
  // 清空文件输入
  event.target.value = ''
}

const saveProfile = async () => {
  // 表单验证
  if (!profileFormRef.value) return
  
  try {
    const valid = await profileFormRef.value.validate()
    if (!valid) return
  } catch (error) {
    return
  }
  
  updateProfileLoading.value = true
  
  try {
    // 准备更新数据，只发送有变化的字段
    const updateData = {}
    
    // 昵称不允许修改，移除昵称更新逻辑
    // if (userProfileForm.nickname !== authStore.user?.nickname) {
    //   updateData.nickname = userProfileForm.nickname
    // }
    if (userProfileForm.email !== authStore.user?.email) {
      updateData.email = userProfileForm.email
    }
    if (userProfileForm.phone !== authStore.user?.phone) {
      updateData.phone = userProfileForm.phone
    }
    if (userProfileForm.bio !== authStore.user?.bio) {
      updateData.bio = userProfileForm.bio
    }
    if (userProfileForm.avatar_url !== authStore.user?.avatar_url) {
      updateData.avatar_url = userProfileForm.avatar_url
    }
    
    // 如果没有任何变化，直接关闭对话框
    if (Object.keys(updateData).length === 0) {
      ElMessage.info('没有需要保存的更改')
      showUserProfileDialog.value = false
      return
    }
    
    // 调用更新API
    const response = await userApi.updateProfile(updateData)
    
    if (response.code === 0 || response.success) {
      // 更新本地用户信息
      const updatedUser = { ...authStore.user, ...updateData }
      authStore.setUser(updatedUser)
      
      ElMessage.success('个人信息更新成功')
      showUserProfileDialog.value = false
    } else {
      throw new Error(response.message || '更新失败')
    }
  } catch (error) {
    console.error('保存个人信息失败:', error)
    ElMessage.error(error.response?.data?.message || error.message || '保存失败，请重试')
  } finally {
    updateProfileLoading.value = false
  }
}

const cancelProfileEdit = () => {
  showUserProfileDialog.value = false
  
  // 重置表单数据
  Object.assign(userProfileForm, {
    username: '',
    nickname: '',
    email: '',
    phone: '',
    bio: '',
    avatar_url: ''
  })
  
  // 清除表单验证状态
  if (profileFormRef.value) {
    profileFormRef.value.clearValidate()
  }
}

// WebSocket连接状态处理函数
const handleWebSocketConnected = () => {
  console.log('WebSocket 重连成功')
  showConnectionNotification.value = true
  Object.assign(connectionNotification, {
    title: '连接恢复',
    message: '网络连接已恢复，可以正常聊天了',
    type: 'success',
    duration: 3000,
    showClose: true
  })
  
  // 隐藏重连对话框
  showReconnectDialog.value = false
  manualReconnectLoading.value = false
  
  // 3秒后自动隐藏通知
  setTimeout(() => {
    showConnectionNotification.value = false
  }, 3000)
}

const handleWebSocketReconnecting = (event) => {
  const { attempt, maxAttempts, delay } = event.detail
  console.log(`WebSocket 重连中... (${attempt}/${maxAttempts})`)
  
  // 如果是第一次重连，显示通知
  if (attempt === 1) {
    showConnectionNotification.value = true
    Object.assign(connectionNotification, {
      title: '连接断开',
      message: '正在尝试重新连接...',
      type: 'warning',
      duration: 0, // 不自动消失
      showClose: false
    })
  }
  
  // 更新重连对话框消息
  reconnectDialogMessage.value = `自动重连已尝试 ${attempt} 次，还有 ${maxAttempts - attempt} 次机会。下次重连将在 ${Math.ceil(delay / 1000)} 秒后进行。`
}

const handleWebSocketReconnectFailed = () => {
  console.log('WebSocket 重连失败')
  
  // 隐藏重连中的通知
  showConnectionNotification.value = false
  
  // 显示重连失败对话框
  showReconnectDialog.value = true
  reconnectDialogMessage.value = `自动重连已达到最大尝试次数 (${chatStore.maxReconnectAttempts} 次)，请检查网络连接后手动重连。`
}

const handleManualReconnect = async () => {
  manualReconnectLoading.value = true
  
  try {
    const success = chatStore.manualReconnect()
    if (success) {
      // 显示重连尝试通知
      showConnectionNotification.value = true
      Object.assign(connectionNotification, {
        title: '重新连接',
        message: '正在尝试重新连接...',
        type: 'info',
        duration: 0,
        showClose: false
      })
    } else {
      ElMessage.error('无法重连，请刷新页面重新登录')
      manualReconnectLoading.value = false
    }
  } catch (error) {
    console.error('手动重连失败:', error)
    ElMessage.error('重连失败，请检查网络连接')
    manualReconnectLoading.value = false
  }
}

const handleOfflineMode = () => {
  showReconnectDialog.value = false
  ElMessage.info('已切换到离线模式，部分功能可能不可用')
}

const hideConnectionNotification = () => {
  showConnectionNotification.value = false
}

const hideReconnectDialog = () => {
  showReconnectDialog.value = false
}

// 处理token过期事件
const handleTokenExpired = (event) => {
  console.log('检测到token过期事件:', event.detail)
  
  // 关闭所有对话框
  showCreateDialog.value = false
  showAddFriendDialog.value = false
  showSendRequestDialog.value = false
  showEditRemarkDialog.value = false
  showFriendDetailDialog.value = false
  showDeleteFriendDialog.value = false
  showGroupManageDialog.value = false
  showChangeGroupDialog.value = false
  showUserProfileDialog.value = false
  showReconnectDialog.value = false
  
  // 关闭表情选择器
  showEmojiPicker.value = false
  
  // 执行chat store的token过期处理（断开WebSocket连接）
  chatStore.handleTokenExpired()
  
  // 执行auth store的token过期处理（清除本地存储）
  authStore.handleTokenExpired()
  
  // 显示提示消息
  ElMessage.error('登录已过期，请重新登录')
  
  // 跳转到登录页面
  setTimeout(() => {
    router.push('/login')
  }, 1000)
}

// 表情相关方法
const insertEmoji = (emoji) => {
  // 在光标位置插入表情
  const textarea = document.querySelector('.message-textarea .el-textarea__inner')
  if (textarea) {
    const start = textarea.selectionStart
    const end = textarea.selectionEnd
    const text = messageInput.value
    messageInput.value = text.slice(0, start) + emoji + text.slice(end)
    
    // 恢复光标位置
    nextTick(() => {
      textarea.selectionStart = textarea.selectionEnd = start + emoji.length
      textarea.focus()
    })
  } else {
    // 如果没有找到textarea，直接追加到末尾
    messageInput.value += emoji
  }
  
  // 关闭表情选择器
  showEmojiPicker.value = false
}

const getEmojiName = (emoji) => {
  return emojiNames.value[emoji] || emoji
}

// 格式化消息内容，将表情符号转换为稍大的显示
const formatMessageContent = (content) => {
  if (!content) return ''
  
  // 将纯表情消息（只包含表情符号的消息）放大显示
  if (isEmojiOnlyMessage(content)) {
    return `<span class="large-emoji">${content}</span>`
  }
  
  // 混合内容：将表情符号用span包装以便单独样式化
  // 使用更兼容的表情检测正则
  return content.replace(/([\u{1F600}-\u{1F64F}]|[\u{1F300}-\u{1F5FF}]|[\u{1F680}-\u{1F6FF}]|[\u{1F1E0}-\u{1F1FF}]|[\u{2600}-\u{26FF}]|[\u{2700}-\u{27BF}])/gu, '<span class="inline-emoji">$1</span>')
}

// 判断是否为纯表情消息
const isEmojiOnlyMessage = (content) => {
  if (!content) return false
  // 更简单的表情检测，包含空格
  const emojiRegex = /^([\u{1F600}-\u{1F64F}]|[\u{1F300}-\u{1F5FF}]|[\u{1F680}-\u{1F6FF}]|[\u{1F1E0}-\u{1F1FF}]|[\u{2600}-\u{26FF}]|[\u{2700}-\u{27BF}]|\s)+$/u
  return emojiRegex.test(content.trim()) && content.trim().length <= 20 // 限制长度，避免过长的纯表情
}
</script>

<style scoped>
/* 重置全局样式对聊天页面的影响 */
.chat-container {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  width: 100vw;
  min-width: 1100px;
  height: 100vh;
  display: flex;
  flex-direction: column;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
  background-color: #f5f5f5;
  overflow: hidden;
  margin: 0;
  padding: 0;
  box-sizing: border-box;
  z-index: 1000;
}

/* 顶部导航栏 */
.chat-header {
  height: 56px;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 16px;
  z-index: 10;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.back-btn {
  display: none;
}

@media (max-width: 1024px) {
  .back-btn {
    display: inline-flex;
  }
}

.avatar-container {
  position: relative;
}

.online-indicator {
  position: absolute;
  bottom: 0;
  right: 0;
  width: 12px;
  height: 12px;
  background: #67c23a;
  border: 2px solid #fff;
  border-radius: 50%;
}

.contact-info {
  display: flex;
  flex-direction: column;
}

@media (max-width: 768px) {
  .contact-info {
    display: none;
  }
}

.contact-name {
  font-size: 18px;
  font-weight: 600;
  margin: 0;
  color: #303133;
}

.contact-status {
  font-size: 12px;
  color: #909399;
  margin: 0;
}

.header-btn {
  color: #606266;
  transition: all 0.3s;
}

.header-btn:hover {
  background: #f5f7fa;
  color: #409eff;
}

/* 主要内容区域 */
.main-content {
  flex: 1;
  width: 100%;
  min-width: 900px;
  display: flex;
  overflow: hidden;
  position: relative;
}

/* 侧边栏 */
.sidebar {
  width: 22%;
  min-width: 220px;
  background: rgba(255, 255, 255, 0.98);
  backdrop-filter: blur(20px);
  border-right: 1px solid rgba(228, 231, 237, 0.6);
  display: flex;
  flex-direction: column;
  box-shadow: 2px 0 20px rgba(0, 0, 0, 0.05);
}

@media (max-width: 1024px) {
  .sidebar {
    display: none;
  }
}

.sidebar-header {
  padding: 16px;
  border-bottom: 1px solid #e4e7ed;
}

.sidebar-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.sidebar-title h2 {
  font-size: 18px;
  font-weight: 600;
  margin: 0;
  color: #303133;
}

.search-container {
  position: relative;
}

.search-input {
  border-radius: 20px;
}

.search-input :deep(.el-input__wrapper) {
  border-radius: 20px;
  background: #f5f7fa;
}

.conversations-container,
.contacts-container {
  flex: 1;
  overflow-y: auto;
}

.conversation-section-header,
.contacts-section-header {
  padding: 12px 16px;
  background: linear-gradient(90deg, #f0f9ff 0%, #e6f7ff 100%);
  border-bottom: 1px solid #e1f5fe;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.conversation-section-header p {
  font-size: 12px;
  font-weight: 500;
  color: #1890ff;
  margin: 0;
  padding: 4px 12px;
}

.contacts-section-header .section-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.contacts-section-header .title-text {
  font-size: 14px;
  font-weight: 600;
  color: #1890ff;
  margin: 0;
}

.contacts-section-header .friend-count {
  background: #1890ff;
  color: #fff;
  font-size: 12px;
  font-weight: 500;
  padding: 2px 8px;
  border-radius: 12px;
  min-width: 20px;
  text-align: center;
  box-shadow: 0 2px 4px rgba(24, 144, 255, 0.2);
}

.conversations-list,
.contacts-list {
  padding: 0;
}

.conversation-item,
.contact-item,
.contact-request-item {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  border-left: 4px solid transparent;
  position: relative;
  overflow: hidden;
}

.conversation-item::before,
.contact-item::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(90deg, transparent, rgba(103, 194, 58, 0.05), transparent);
  transform: translateX(-100%);
  transition: transform 0.3s ease;
}

.conversation-item:hover::before,
.contact-item:hover::before {
  transform: translateX(100%);
}

.conversation-item:hover,
.contact-item:hover {
  background: rgba(245, 247, 250, 0.8);
  transform: translateX(4px);
}

.conversation-item.active {
  background: linear-gradient(90deg, rgba(103, 194, 58, 0.1), rgba(103, 194, 58, 0.05));
  border-left-color: #67c23a;
  box-shadow: 0 2px 12px rgba(103, 194, 58, 0.15);
}

.conversation-avatar,
.contact-avatar {
  position: relative;
  margin-right: 12px;
}

.conversation-info,
.contact-info {
  flex: 1;
  min-width: 0;
  text-align: left;
}

.conversation-name,
.contact-name {
  font-size: 14px;
  font-weight: 500;
  margin: 0 0 4px 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: #303133;
  text-align: left;
}

.last-message,
.contact-remark,
.contact-message {
  font-size: 12px;
  color: #909399;
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: left;
}

.conversation-meta {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.time {
  font-size: 12px;
  color: #c0c4cc;
}

.unread-badge {
  background: #67c23a;
  color: #fff;
  font-size: 12px;
  min-width: 20px;
  height: 20px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 6px;
}

.sidebar-footer {
  border-top: 1px solid #e4e7ed;
  padding: 12px 16px;
}

.nav-buttons {
  display: flex;
  gap: 16px;
}

.nav-btn {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  background: none;
  border: none;
  color: #909399;
  cursor: pointer;
  transition: all 0.3s;
  padding: 8px;
  border-radius: 8px;
}

.nav-btn:hover,
.nav-btn.active {
  color: #67c23a;
  background: #f0f9ff;
}

.nav-btn span {
  font-size: 12px;
}

/* 聊天主区域 */
.chat-main {
  flex: 1 1 78%;
  min-width: 480px;
  max-width: 100%;
  display: flex;
  flex-direction: column;
  /* 选择以下背景之一，取消注释即可使用 */
  
  /* 方案1：微信风格的浅灰色背景 */
  /* background: #f7f7f7; */
  
  /* 方案2：QQ风格的蓝色渐变背景 */
  /* background: linear-gradient(135deg, #74b9ff 0%, #0984e3 100%); */
  
  /* 方案3：钉钉风格的白色背景 */
  background: #ffffff;
  
  /* 方案4：温暖的橙色渐变背景 */
  /* background: linear-gradient(135deg, #fdcb6e 0%, #e17055 100%); */
  
  /* 方案5：清新的绿色渐变背景 */
  /* background: linear-gradient(135deg, #00b894 0%, #00cec9 100%); */
  
  /* 方案6：原有的紫色渐变背景 */
  /* background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); */
  
  /* 方案7：深色模式背景 */
  /* background: linear-gradient(135deg, #2d3436 0%, #636e72 100%); */
  
  position: relative;
  overflow: hidden;
}

.chat-main::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-image: 
    radial-gradient(circle at 25% 25%, rgba(255, 255, 255, 0.1) 2px, transparent 2px),
    radial-gradient(circle at 75% 75%, rgba(255, 255, 255, 0.1) 1px, transparent 1px);
  background-size: 50px 50px, 25px 25px;
  opacity: 0.6;
  pointer-events: none;
}

.chat-main::after {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.02);
  backdrop-filter: blur(1px);
  pointer-events: none;
}

/* 消息容器 */
.messages-container {
  flex: 1;
  min-width: 320px;
  max-width: 100%;
  overflow-y: auto;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  position: relative;
  z-index: 1;
}

.messages-container::-webkit-scrollbar {
  width: 6px;
}

.messages-container::-webkit-scrollbar-track {
  background: transparent;
}

.messages-container::-webkit-scrollbar-thumb {
  background: rgba(0, 0, 0, 0.2);
  border-radius: 3px;
}

.date-divider {
  display: flex;
  justify-content: center;
  margin: 16px 0;
}

.date-label {
  background: rgba(0, 0, 0, 0.5);
  color: #fff;
  font-size: 12px;
  padding: 4px 12px;
  border-radius: 12px;
}

.message-wrapper {
  animation: messageSlideIn 0.4s cubic-bezier(0.25, 0.46, 0.45, 0.94);
}

@keyframes messageSlideIn {
  0% {
    opacity: 0;
    transform: translateY(20px) scale(0.95);
  }
  60% {
    opacity: 0.8;
    transform: translateY(-2px) scale(1.02);
  }
  100% {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

.message-item {
  display: flex;
  gap: 12px;
  max-width: 95%;
  margin-bottom: 16px;
  align-items: flex-start;
}

.other-message {
  align-self: flex-start;
  flex-direction: row; /* 头像-内容 */
}

.my-message {
  align-self: flex-end;
  flex-direction: row; /* 内容-头像，在HTML中直接按顺序排列 */
}

.message-avatar {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  margin-top: 4px;
}

.message-content {
  flex: 1;
  min-width: 0;
  /* max-width: 400px; */
  display: flex;
  flex-direction: column;
}

/* 专门为自己的消息内容设置样式 */
.my-message-content {
  flex: 1;
  min-width: 0;
  /* max-width: 400px; */
  display: flex;
  flex-direction: column;
  align-items: flex-end; /* 右对齐 */
}

/* 他人消息内容左对齐 */
.other-message .message-content {
  align-items: flex-start;
}

.message-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
  font-size: 12px;
}

/* 他人消息头部：名字在前，时间在后 */
.other-message .message-header {
  justify-content: flex-start;
}

/* 自己消息头部：只显示时间，右对齐 */
.my-message-content .message-header {
  justify-content: flex-end;
}

/* 隐藏自己消息的发送者名字 */
.my-message .sender-name {
  display: flex;
  flex-direction: row-reverse;
  align-items: flex-end;
  margin-bottom: 16px;
  justify-content: flex-end;
  padding-right: 10px;
  font-size: 12px;
  font-weight: 500;
  color: #909399;
}

.message-time {
  font-size: 12px;
  color: #c0c4cc;
}

.message-bubble {
  display: inline-block;
  padding: 12px 16px;
  border-radius: 18px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  word-wrap: break-word;
  max-width: 100%;
  min-width: 60px;
  position: relative;
  backdrop-filter: blur(10px);
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.message-bubble:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.12);
}

.other-bubble {
  background: rgba(255, 255, 255, 0.95);
  border: 1px solid rgba(0, 0, 0, 0.05);
}

/* 给他人消息添加左侧小尾巴 */
.other-bubble::before {
  content: '';
  position: absolute;
  left: -8px;
  bottom: 8px;
  width: 0;
  height: 0;
  border-left: 8px solid transparent;
  border-right: 8px solid rgba(255, 255, 255, 0.95);
  border-bottom: 8px solid transparent;
}

.my-bubble {
  background: linear-gradient(135deg, #95ec69 0%, #7dd95c 100%);
  color: #000;
  box-shadow: 0 2px 12px rgba(149, 236, 105, 0.3);
}

/* 给自己消息添加右侧小尾巴 */
.my-bubble::after {
  content: '';
  position: absolute;
  right: -8px;
  bottom: 8px;
  width: 0;
  height: 0;
  border-left: 8px solid #7dd95c;
  border-right: 8px solid transparent;
  border-bottom: 8px solid transparent;
}

.my-bubble:hover {
  box-shadow: 0 4px 20px rgba(149, 236, 105, 0.4);
}

.message-bubble p {
  margin: 0;
  line-height: 1.4;
}

.message-image {
  max-width: 200px;
  border-radius: 8px;
  cursor: pointer;
  transition: opacity 0.3s;
}

.message-image:hover {
  opacity: 0.8;
}

.message-placeholder {
  color: #909399;
  font-style: italic;
  margin: 0;
}

.message-status {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
  margin-top: 4px;
  font-size: 12px;
}

/* 只有自己的消息才显示状态指示器 */
.other-message .message-status {
  display: none;
}

/* 确保自己消息的状态指示器也右对齐 */
.my-message-content .message-status {
  justify-content: flex-end;
}

.status-indicators {
  display: flex;
  align-items: center;
}

.status-icon {
  font-size: 14px;
  transition: all 0.3s ease;
}

.status-icon.sending {
  color: #909399;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.status-icon.sent {
  color: #67c23a;
}

.status-icon.delivered {
  color: #409eff;
}

.status-icon.read {
  color: #e6a23c;
}

.status-icon.failed {
  color: #f56c6c;
  cursor: pointer;
}

/* 空状态 */
.empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  z-index: 1;
}

.empty-content {
  text-align: center;
}

.empty-icon {
  font-size: 64px;
  color: #c0c4cc;
  margin-bottom: 16px;
}

.empty-text {
  color: #909399;
  margin-bottom: 16px;
  font-size: 16px;
}

.empty-hint {
  color: #c0c4cc;
  margin-bottom: 0;
  font-size: 14px;
}

/* 输入区域 */
.input-area {
  background: #fff;
  border-top: 1px solid #e4e7ed;
  padding: 12px 16px;
  position: relative;
  z-index: 1;
}

.input-toolbar {
  display: flex;
  justify-content: space-between;
  margin-bottom: 12px;
}

.toolbar-left,
.toolbar-right {
  display: flex;
  gap: 8px;
}

.toolbar-btn {
  color: #909399;
  transition: all 0.3s;
}

.toolbar-btn:hover {
  color: #67c23a;
  background: #f0f9ff;
}

.input-container {
  display: flex;
  align-items: flex-end;
  gap: 12px;
}

.input-wrapper {
  flex: 1;
}

.message-textarea :deep(.el-textarea__inner) {
  border-radius: 20px;
  background: #f5f7fa;
  border: 1px solid #e4e7ed;
  transition: all 0.3s;
  resize: none;
  padding: 8px 16px;
}

.message-textarea :deep(.el-textarea__inner):focus {
  border-color: #67c23a;
  box-shadow: 0 0 0 2px rgba(103, 194, 58, 0.2);
}

.send-button {
  background: #67c23a !important;
  border-color: #67c23a !important;
  box-shadow: 0 4px 12px rgba(103, 194, 58, 0.3);
  transition: all 0.3s;
}

.send-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 16px rgba(103, 194, 58, 0.4);
}

.send-button:active {
  transform: translateY(0);
}

.send-button:disabled {
  background: #c0c4cc !important;
  border-color: #c0c4cc !important;
  box-shadow: none;
  transform: none;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .messages-container {
    padding: 16px 12px;
  }
  
  .message-item {
    max-width: 90%;
    gap: 8px;
    margin-bottom: 12px;
  }
  
  .message-bubble {
    max-width: 280px;
    padding: 10px 14px;
  }
  
  .message-avatar {
    transform: scale(0.9);
  }
  
  .input-area {
    padding: 12px;
  }
  
  .toolbar-left,
  .toolbar-right {
    gap: 4px;
  }
}

/* Element Plus 组件样式覆盖 */
:deep(.el-button.is-circle) {
  width: 36px;
  height: 36px;
}

:deep(.el-avatar) {
  border: 2px solid #e4e7ed;
}

:deep(.el-dropdown-menu) {
  border-radius: 8px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

/* 滚动条样式 */
.conversations-container::-webkit-scrollbar,
.contacts-container::-webkit-scrollbar {
  width: 6px;
}

.conversations-container::-webkit-scrollbar-track,
.contacts-container::-webkit-scrollbar-track {
  background: transparent;
}

.conversations-container::-webkit-scrollbar-thumb,
.contacts-container::-webkit-scrollbar-thumb {
  background: rgba(0, 0, 0, 0.1);
  border-radius: 3px;
}

.conversations-container::-webkit-scrollbar-thumb:hover,
.contacts-container::-webkit-scrollbar-thumb:hover {
  background: rgba(0, 0, 0, 0.2);
}

/* 通讯录特有样式 */
.contact-actions,
.request-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.add-friend-search {
  margin-bottom: 20px;
}

.search-results-list {
  max-height: 400px;
  overflow-y: auto;
}

.user-item {
  display: flex;
  align-items: center;
  padding: 12px;
  border-bottom: 1px solid #f0f2f5;
}

/* 搜索功能样式 */
.search-container {
  position: relative;
}

.search-input {
  margin-bottom: 16px;
}

.search-count {
  font-size: 12px;
  color: #909399;
  margin-right: 8px;
  white-space: nowrap;
}

.search-empty {
  padding: 40px 20px;
  text-align: center;
}

/* 快速搜索样式 */
.quick-search {
  margin-bottom: 16px;
}

.quick-search-title {
  font-size: 12px;
  color: #909399;
  margin-bottom: 8px;
}

.alphabet-nav {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.alphabet-btn {
  width: 24px;
  height: 24px;
  border: 1px solid #dcdfe6;
  background: #fff;
  color: #606266;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s ease;
  display: flex;
  align-items: center;
  justify-content: center;
}

.alphabet-btn:hover {
  border-color: #409eff;
  color: #409eff;
  background: #ecf5ff;
}

.alphabet-btn:active {
  transform: scale(0.95);
}

/* 搜索高亮样式 */
.contact-name span[style*="background-color"],
.contact-remark span[style*="background-color"] {
  border-radius: 2px;
  padding: 1px 2px;
}

/* 搜索状态下的分组样式 */
.friend-group.search-mode .group-header {
  background: #f8f9fa;
  border-left: 3px solid #409eff;
}

/* 好友详情弹窗样式 */
.friend-detail {
  text-align: center;
}

.friend-avatar-section {
  margin-bottom: 20px;
}

.friend-info-section {
  text-align: left;
}

.delete-friend-content {
  margin: 20px 0;
}

/* 分组管理样式 */
.group-manage-content {
  max-height: 400px;
  overflow-y: auto;
}

.group-list {
  margin-bottom: 20px;
}

.group-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  margin-bottom: 8px;
  background: #fafafa;
}

.group-name {
  font-weight: 500;
}

.group-count {
  color: #909399;
  margin-left: 8px;
}

/* 更改分组弹窗样式 */
.change-group-content .friend-info {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 20px;
  padding: 12px;
  background: #f8f9fa;
  border-radius: 8px;
}

.friend-name {
  font-weight: 500;
}

.user-info {
  flex: 1;
  margin-left: 12px;
  text-align: left;
}

.user-name {
  font-weight: 500;
  margin: 0;
  text-align: left;
}

.user-id {
  font-size: 12px;
  color: #909399;
  margin: 4px 0 0 0;
  text-align: left;
}

/* 分组相关样式 */
.friend-group {
  margin-bottom: 8px;
}

.group-header {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  background: #f5f7fa;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.group-header:hover {
  background: #ebeef5;
}

.group-icon {
  margin-right: 8px;
  transition: transform 0.2s;
}

.group-icon.expanded {
  transform: rotate(90deg);
}

.group-name {
  font-size: 14px;
  font-weight: 500;
  color: #606266;
}

.group-friends {
  border-left: 2px solid #e4e7ed;
  margin-left: 12px;
}

.contact-item .online-indicator {
  position: absolute;
  bottom: 2px;
  right: 2px;
  width: 10px;
  height: 10px;
  background: #67c23a;
  border: 2px solid #fff;
  border-radius: 50%;
}

.contact-status {
  font-size: 12px;
  color: #909399;
  margin: 0;
}

/* 分组管理弹窗样式 */
.group-manage-content {
  padding: 16px 0;
}

.group-list {
  margin-top: 12px;
}

.group-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  margin-bottom: 8px;
}

.group-count {
  color: #909399;
  font-size: 12px;
}

.add-group h4 {
  margin-bottom: 12px;
}

/* 更改分组弹窗样式 */
.change-group-content {
  padding: 16px 0;
}

.friend-info {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
  padding: 12px;
  background: #f8f9fa;
  border-radius: 8px;
}

.friend-name {
  font-weight: 500;
}

/* 好友详情弹窗样式 */
.friend-detail {
  text-align: center;
}

.friend-avatar-section {
  margin-bottom: 20px;
}

.friend-info-section {
  text-align: left;
}

/* 删除好友弹窗样式 */
.delete-friend-content {
  padding: 16px 0;
}

/* 好友请求样式 */
.contact-request-item {
  display: flex;
  align-items: center;
  padding: 12px;
  border-bottom: 1px solid #f0f2f5;
  background: #fefefe;
  transition: background-color 0.2s;
}

.contact-request-item:hover {
  background: #f8f9fa;
}

.request-time {
  font-size: 12px;
  color: #909399;
  margin: 4px 0 0 0;
}

.request-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

.contact-message {
  margin: 4px 0;
  color: #666;
  font-size: 14px;
}

/* 已发送请求样式 */
.sent-request {
  border-left: 3px solid #e6a23c;
  background: #fdf6ec;
}

.sent-request:hover {
  background: #faecd8;
}

.sent-request .request-actions {
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

/* 个人信息编辑对话框样式 */
.user-profile-content {
  padding: 20px 0;
}

.profile-avatar-section {
  display: flex;
  justify-content: center;
  margin-bottom: 30px;
}

.avatar-upload {
  position: relative;
  cursor: pointer;
}

.upload-overlay {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  color: white;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  opacity: 0;
  transition: opacity 0.3s;
  font-size: 12px;
}

.avatar-upload:hover .upload-overlay {
  opacity: 1;
}

.upload-overlay .el-icon {
  font-size: 20px;
  margin-bottom: 4px;
}

/* 个人信息表单样式 */
.user-profile-content .el-form-item {
  margin-bottom: 20px;
}

.user-profile-content .el-input[disabled] {
  background-color: #f5f7fa;
}

.user-profile-content .el-input[disabled] .el-input__wrapper {
  background-color: #f5f7fa;
}

/* 重连对话框样式 */
.reconnect-dialog-content {
  padding: 16px 0;
}

.reconnect-actions {
  margin-top: 20px;
  text-align: center;
}

.reconnect-progress {
  margin-top: 20px;
  text-align: center;
}

.reconnect-progress .el-progress {
  margin-top: 12px;
}

/* 连接状态指示器动画 */
.contact-status span {
  position: relative;
  transition: all 0.3s ease;
}

.contact-status span[style*="color: #e6a23c"] {
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0% {
    opacity: 1;
  }
  50% {
    opacity: 0.6;
  }
  100% {
    opacity: 1;
  }
}

/* 表情选择器样式 */
.emoji-btn {
  font-size: 18px !important;
  color: #f39c12 !important;
  transition: all 0.3s ease;
  border: none !important;
  background: transparent !important;
}

.emoji-btn:hover,
.emoji-btn.active {
  color: #e67e22 !important;
  background: #fef7e6 !important;
  transform: scale(1.1);
}

/* 表情弹出框样式 */
:deep(.emoji-popover) {
  padding: 0 !important;
  border-radius: 12px !important;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.15) !important;
  border: 1px solid #e4e7ed !important;
  overflow: hidden !important;
}

.emoji-picker {
  width: 100%;
  padding: 12px;
  background: white;
  border-radius: 12px;
}

.emoji-categories {
  width: 100%;
}

.emoji-categories :deep(.el-tabs__header) {
  margin: 0 0 12px 0;
  background: #f8f9fa;
  padding: 4px;
  border-radius: 8px;
}

.emoji-categories :deep(.el-tabs__nav) {
  width: 100%;
  display: flex;
  justify-content: space-around;
  border: none !important;
}

.emoji-categories :deep(.el-tabs__item) {
  padding: 8px 12px;
  font-size: 16px;
  border-radius: 6px;
  margin-right: 2px;
  transition: all 0.2s ease;
  border: none !important;
  background: transparent !important;
}

.emoji-categories :deep(.el-tabs__item:hover) {
  background: #e3f2fd !important;
  transform: scale(1.1);
}

.emoji-categories :deep(.el-tabs__item.is-active) {
  background: #409eff !important;
  color: white !important;
  transform: scale(1.1);
}

.emoji-categories :deep(.el-tabs__active-bar) {
  display: none !important;
}

.emoji-categories :deep(.el-tabs__nav-wrap::after) {
  display: none !important;
}

.emoji-grid {
  display: grid;
  grid-template-columns: repeat(8, 1fr);
  gap: 6px;
  max-height: 240px;
  overflow-y: auto;
  padding: 8px;
  background: #fafbfc;
  border-radius: 8px;
}

.emoji-grid::-webkit-scrollbar {
  width: 6px;
}

.emoji-grid::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.emoji-grid::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.emoji-grid::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}

.emoji-item {
  width: 36px;
  height: 36px;
  border: none;
  background: white;
  cursor: pointer;
  border-radius: 8px;
  font-size: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s ease;
  padding: 0;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.emoji-item:hover {
  background: #e3f2fd;
  transform: scale(1.3);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  z-index: 10;
  position: relative;
}

.emoji-item:active {
  transform: scale(1.2);
}

/* 消息中的表情样式 */
.large-emoji {
  font-size: 48px;
  line-height: 1.2;
  display: block;
  text-align: center;
  padding: 8px;
  filter: drop-shadow(0 2px 4px rgba(0, 0, 0, 0.1));
}

.inline-emoji {
  font-size: 20px;
  line-height: 1;
  vertical-align: middle;
  margin: 0 1px;
  filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.1));
}

/* 纯表情消息的特殊样式 */
.emoji-only-message {
  background: transparent !important;
  box-shadow: none !important;
  border: none !important;
  padding: 4px 8px !important;
  min-width: auto !important;
}

.emoji-only-message::before,
.emoji-only-message::after {
  display: none !important;
}
</style>
