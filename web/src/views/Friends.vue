<template>
  <div class="friends-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>好友管理</span>
          <el-button type="primary" @click="$router.push('/chat')">
            <el-icon><ChatDotRound /></el-icon>
            返回聊天
          </el-button>
        </div>
      </template>

      <el-tabs v-model="activeTab" type="border-card">
        <!-- 好友列表 -->
        <el-tab-pane label="好友列表" name="friends">
          <div class="tab-content">
            <div class="search-bar">
              <el-input
                v-model="friendSearchKeyword"
                placeholder="搜索好友"
                :prefix-icon="Search"
                clearable
              />
            </div>
            
            <div class="friends-list">
              <div 
                v-for="friend in filteredFriends" 
                :key="friend.friend_id"
                class="friend-item"
              >
                <el-avatar :src="friend.avatar" :size="40">
                  {{ friend.nickname?.[0] }}
                </el-avatar>
                <div class="friend-info">
                  <div class="friend-name">{{ friend.nickname || `用户${friend.friend_id}` }}</div>
                  <div class="friend-remark">{{ friend.remark || '点击设置备注' }}</div>
                </div>
                <div class="friend-actions">
                  <el-button size="small" @click="startChat(friend)">
                    <el-icon><ChatDotRound /></el-icon>
                    聊天
                  </el-button>
                  <el-button size="small" type="primary" plain @click="showEditRemark(friend)">
                    <el-icon><Edit /></el-icon>
                    备注
                  </el-button>
                  <el-button size="small" type="danger" @click="deleteFriend(friend)">
                    <el-icon><Delete /></el-icon>
                    删除
                  </el-button>
                </div>
              </div>
              
              <el-empty v-if="!filteredFriends.length" description="暂无好友" />
            </div>
          </div>
        </el-tab-pane>

        <!-- 好友请求 -->
        <el-tab-pane name="requests">
          <template #label>
            好友请求
            <el-badge v-if="pendingRequests.length" :value="pendingRequests.length" class="tab-badge" />
          </template>
          
          <div class="tab-content">
            <div class="requests-list">
              <div 
                v-for="request in friendRequests" 
                :key="request.id"
                class="request-item"
              >
                <el-avatar :size="40">
                  {{ getRequestUserName(request)?.[0] }}
                </el-avatar>
                <div class="request-info">
                  <div class="request-name">{{ getRequestUserName(request) }}</div>
                  <div class="request-message">{{ request.message }}</div>
                  <div class="request-time">{{ formatTime(request.created_at) }}</div>
                </div>
                <div class="request-actions">
                  <template v-if="request.status === 'pending'">
                    <el-button 
                      v-if="request.to_user_id === authStore.user?.id"
                      size="small" 
                      type="success" 
                      @click="acceptRequest(request)"
                    >
                      接受
                    </el-button>
                    <el-button 
                      v-if="request.to_user_id === authStore.user?.id"
                      size="small" 
                      type="danger" 
                      @click="rejectRequest(request)"
                    >
                      拒绝
                    </el-button>
                    <el-tag v-else type="warning">等待回复</el-tag>
                  </template>
                  <el-tag v-else-if="request.status === 'accepted'" type="success">已接受</el-tag>
                  <el-tag v-else-if="request.status === 'rejected'" type="danger">已拒绝</el-tag>
                </div>
              </div>
              
              <el-empty v-if="!friendRequests.length" description="暂无好友请求" />
            </div>
          </div>
        </el-tab-pane>

        <!-- 添加好友 -->
        <el-tab-pane label="添加好友" name="add">
          <div class="tab-content">
            <div class="search-users">
              <el-input
                v-model="userSearchKeyword"
                placeholder="输入用户名或邮箱搜索用户"
                @input="debounceSearchUsers"
                clearable
              >
                <template #append>
                  <el-button @click="searchUsers" :loading="userSearchLoading">
                    <el-icon><Search /></el-icon>
                  </el-button>
                </template>
              </el-input>
            </div>

            <div class="search-results">
              <div 
                v-for="user in userSearchResults" 
                :key="user.user_id"
                class="user-item"
              >
                <el-avatar :src="user.avatar" :size="40">
                  {{ user.nickname?.[0] }}
                </el-avatar>
                <div class="user-info">
                  <div class="user-name">{{ user.nickname }}</div>
                  <div class="user-id">ID: {{ user.user_id }}</div>
                </div>
                <div class="user-actions">
                  <el-button 
                    size="small" 
                    type="primary" 
                    @click="showAddFriendDialog(user)"
                    :disabled="isAlreadyFriend(user.user_id) || user.user_id === authStore.user?.user_id"
                  >
                    {{ getAddButtonText(user) }}
                  </el-button>
                </div>
              </div>
              
              <el-empty v-if="userSearchResults.length === 0 && userSearchKeyword" description="未找到用户" />
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 添加好友对话框 -->
    <el-dialog v-model="showAddDialog" title="发送好友请求" width="400px">
      <el-form :model="addFriendForm" label-width="80px">
        <el-form-item label="对方">
          <div style="display: flex; align-items: center; gap: 10px;">
            <el-avatar :src="selectedUser?.avatar" :size="32">
              {{ selectedUser?.nickname?.[0] }}
            </el-avatar>
            <span>{{ selectedUser?.nickname }}</span>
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
        <el-button @click="showAddDialog = false">取消</el-button>
        <el-button type="primary" @click="sendFriendRequest" :loading="addFriendLoading">
          发送请求
        </el-button>
      </template>
    </el-dialog>
    
    <!-- 编辑好友备注对话框 -->
    <el-dialog v-model="showRemarkDialog" title="修改备注" width="400px">
      <el-form :model="remarkForm" label-width="80px">
        <el-form-item label="好友">
          <div style="display: flex; align-items: center; gap: 10px;">
            <el-avatar :size="32">
              {{ selectedFriend?.nickname?.[0] }}
            </el-avatar>
            <span>{{ selectedFriend?.nickname || `用户${selectedFriend?.friend_id}` }}</span>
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
        <el-button @click="showRemarkDialog = false">取消</el-button>
        <el-button type="primary" @click="updateFriendRemark" :loading="updateRemarkLoading">
          保存
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, ChatDotRound, Delete, Edit } from '@element-plus/icons-vue'
import { useAuthStore } from '../stores/auth'
import { userApi, friendApi, conversationApi } from '../api/chat'

const router = useRouter()
const authStore = useAuthStore()

const activeTab = ref('friends')
const friendSearchKeyword = ref('')
const userSearchKeyword = ref('')
const userSearchLoading = ref(false)
const addFriendLoading = ref(false)
const updateRemarkLoading = ref(false)
const showAddDialog = ref(false)
const showRemarkDialog = ref(false)
const selectedUser = ref(null)
const selectedFriend = ref(null)

const friends = ref([])
const friendRequests = ref([])
const userSearchResults = ref([])

const addFriendForm = reactive({
  message: '我是你的朋友'
})

const remarkForm = reactive({
  remark: ''
})

// 计算属性
const filteredFriends = computed(() => {
  if (!friendSearchKeyword.value) return friends.value
  return friends.value.filter(friend => 
    friend.nickname?.includes(friendSearchKeyword.value) ||
    friend.remark?.includes(friendSearchKeyword.value)
  )
})

const pendingRequests = computed(() => 
  friendRequests.value.filter(req => 
    req.status === 'pending' && req.to_user_id === authStore.user?.id
  )
)

// 初始化
onMounted(() => {
  loadFriends()
  loadFriendRequests()
})

// 加载好友列表
const loadFriends = async () => {
  try {
    const response = await friendApi.getFriends()
    friends.value = response.friends || []
  } catch (error) {
    ElMessage.error('加载好友列表失败')
  }
}

// 加载好友请求
const loadFriendRequests = async () => {
  try {
    const response = await friendApi.getRequests()
    friendRequests.value = response.requests || []
  } catch (error) {
    ElMessage.error('加载好友请求失败')
  }
}

// 搜索用户
const searchUsers = async () => {
  if (!userSearchKeyword.value.trim()) {
    userSearchResults.value = []
    return
  }

  userSearchLoading.value = true
  try {
    const response = await userApi.searchUsers(userSearchKeyword.value)
    userSearchResults.value = response.data?.users || []
  } catch (error) {
    ElMessage.error('搜索用户失败')
  } finally {
    userSearchLoading.value = false
  }
}

// 防抖搜索
let searchTimer = null
const debounceSearchUsers = () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(searchUsers, 500)
}

// 显示添加好友对话框
const showAddFriendDialog = (user) => {
  selectedUser.value = user
  addFriendForm.message = `我是${authStore.user?.nickname || '你的朋友'}`
  showAddDialog.value = true
}

// 发送好友请求
const sendFriendRequest = async () => {
  if (!selectedUser.value) return

  addFriendLoading.value = true
  try {
    await friendApi.sendRequest({
      to_user_id: selectedUser.value.user_id,
      message: addFriendForm.message
    })
    
    ElMessage.success('好友请求发送成功')
    showAddDialog.value = false
    await loadFriendRequests()
  } catch (error) {
    ElMessage.error(error.response?.data?.message || '发送好友请求失败')
  } finally {
    addFriendLoading.value = false
  }
}

// 接受好友请求
const acceptRequest = async (request) => {
  try {
    await friendApi.acceptRequest(request.id)
    ElMessage.success('已接受好友请求')
    await loadFriends()
    await loadFriendRequests()
  } catch (error) {
    ElMessage.error('接受好友请求失败')
  }
}

// 拒绝好友请求
const rejectRequest = async (request) => {
  try {
    await friendApi.rejectRequest(request.id)
    ElMessage.success('已拒绝好友请求')
    await loadFriendRequests()
  } catch (error) {
    ElMessage.error('拒绝好友请求失败')
  }
}

// 删除好友
const deleteFriend = async (friend) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除好友 ${friend.nickname || `用户${friend.friend_id}`} 吗？`,
      '确认删除',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await friendApi.deleteFriend(friend.friend_id)
    ElMessage.success('删除好友成功')
    await loadFriends()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除好友失败')
    }
  }
}

// 开始聊天
const startChat = async (friend) => {
  try {
    // 创建私聊会话
    await conversationApi.create({
      type: 'single',
      participant_ids: [parseInt(friend.user_id || friend.friend_id)]
    })
    
    router.push('/chat')
    ElMessage.success('会话已创建')
  } catch (error) {
    // 可能会话已存在，直接跳转
    router.push('/chat')
  }
}

// 工具函数
const getRequestUserName = (request) => {
  if (request.from_user_id === authStore.user?.id) {
    return request.to_user?.nickname || `用户${request.to_user_id}`
  } else {
    return request.from_user?.nickname || `用户${request.from_user_id}`
  }
}

const isAlreadyFriend = (userId) => {
  return friends.value.some(friend => friend.user_id === userId || friend.friend_id === userId)
}

const getAddButtonText = (user) => {
  if (user.user_id === authStore.user?.user_id) {
    return '这是你自己'
  }
  if (isAlreadyFriend(user.user_id)) {
    return '已是好友'
  }
  return '添加好友'
}

// 显示编辑备注对话框
const showEditRemark = (friend) => {
  selectedFriend.value = friend
  remarkForm.remark = friend.remark || ''
  showRemarkDialog.value = true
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
    showRemarkDialog.value = false
    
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

const formatTime = (time) => {
  return new Date(time).toLocaleString()
}
</script>

<style scoped>
.friends-container {
  max-width: 800px;
  margin: 20px auto;
  padding: 0 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.tab-content {
  padding: 20px 0;
}

.search-bar, .search-users {
  margin-bottom: 20px;
}

.friends-list, .requests-list, .search-results {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.friend-item, .request-item, .user-item {
  display: flex;
  align-items: center;
  padding: 15px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  gap: 15px;
}

.friend-info, .request-info, .user-info {
  flex: 1;
  min-width: 0;
}

.friend-name, .request-name, .user-name {
  font-weight: 500;
  margin-bottom: 4px;
}

.friend-remark, .request-message, .user-id {
  color: #909399;
  font-size: 14px;
  margin-bottom: 4px;
}

.request-time {
  color: #c0c4cc;
  font-size: 12px;
}

.friend-actions, .request-actions, .user-actions {
  display: flex;
  gap: 8px;
}

.tab-badge {
  margin-left: 8px;
}
</style>
