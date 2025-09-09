<template>
  <div class="message-item-wrapper">
    <div :class="['message-item', { 'own-message': isOwn }]">
      <!-- 头像 -->
      <el-avatar :src="avatar" :size="32" class="message-avatar">
        {{ nickname?.[0] }}
      </el-avatar>

      <!-- 消息内容 -->
      <div class="message-content">
        <!-- 消息头部信息 -->
        <div class="message-header">
          <span class="sender-name">{{ nickname }}</span>
          <span class="message-time">{{ formatTime(message.created_at) }}</span>
        </div>

        <!-- 消息体 -->
        <div class="message-body">
          <!-- 文本消息 -->
          <div v-if="message.type === 'text'" class="message-text">
            {{ message.content }}
          </div>

          <!-- 图片消息 -->
          <div v-else-if="message.type === 'image'" class="message-image">
            <el-image 
              :src="getImageUrl()" 
              :preview-src-list="[getImageUrl()]"
              fit="cover"
              style="max-width: 200px; max-height: 200px;"
            />
          </div>

          <!-- 文件消息 -->
          <div v-else-if="message.type === 'file'" class="message-file">
            <div class="file-info">
              <el-icon><Document /></el-icon>
              <div class="file-details">
                <div class="file-name">{{ message.content }}</div>
                <div class="file-size">{{ getFileSize() }}</div>
              </div>
            </div>
            <el-button size="small" @click="downloadFile">
              <el-icon><Download /></el-icon>
              下载
            </el-button>
          </div>

          <!-- 系统消息 -->
          <div v-else-if="message.type === 'system'" class="message-system">
            {{ message.content }}
          </div>

          <!-- 附件展示 -->
          <div v-if="attachments.length" class="message-attachments">
            <div v-for="attachment in attachments" :key="attachment.id" class="attachment-item">
              <template v-if="attachment.mime?.startsWith('image/')">
                <el-image 
                  :src="attachment.url" 
                  :preview-src-list="[attachment.url]"
                  fit="cover"
                  style="max-width: 150px; max-height: 150px;"
                />
              </template>
              <template v-else>
                <div class="file-attachment">
                  <el-icon><Document /></el-icon>
                  <span>{{ attachment.filename || '附件' }}</span>
                  <el-link :href="attachment.url" target="_blank">下载</el-link>
                </div>
              </template>
            </div>
          </div>

          <!-- @提及信息 -->
          <div v-if="mentions.length" class="message-mentions">
            <el-tag v-for="mention in mentions" :key="mention.user_id" size="small">
              @{{ getUserNickname(mention.user_id) }}
            </el-tag>
          </div>
        </div>

        <!-- 消息状态 -->
        <div v-if="isOwn && showStatus" class="message-status">
          <el-icon v-if="message.status === 'sending'" class="status-sending">
            <Loading />
          </el-icon>
          <el-icon v-else-if="message.status === 'sent'" class="status-sent">
            <Check />
          </el-icon>
          <el-icon v-else-if="message.status === 'delivered'" class="status-delivered">
            <Select />
          </el-icon>
          <el-icon v-else-if="message.status === 'read'" class="status-read">
            <Select />
          </el-icon>
          <el-icon v-else-if="message.status === 'failed'" class="status-failed">
            <Close />
          </el-icon>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { Document, Download, Loading, Check, Select, Close } from '@element-plus/icons-vue'
import { formatMessageTime, getFileSize as utilGetFileSize } from '../utils'

const props = defineProps({
  message: {
    type: Object,
    required: true
  },
  isOwn: {
    type: Boolean,
    default: false
  },
  nickname: {
    type: String,
    default: ''
  },
  avatar: {
    type: String,
    default: ''
  },
  showStatus: {
    type: Boolean,
    default: true
  }
})

// 解析消息扩展数据
const extraData = computed(() => {
  if (!props.message.extra) return {}
  try {
    return JSON.parse(props.message.extra)
  } catch {
    return {}
  }
})

const attachments = computed(() => extraData.value.attachments || [])
const mentions = computed(() => extraData.value.mentions || [])

// 格式化时间
const formatTime = (time) => {
  return formatMessageTime(time)
}

// 获取图片URL
const getImageUrl = () => {
  if (attachments.value.length && attachments.value[0].mime?.startsWith('image/')) {
    return attachments.value[0].url
  }
  return ''
}

// 获取文件大小
const getFileSize = () => {
  if (attachments.value.length) {
    return utilGetFileSize(attachments.value[0].size || 0)
  }
  return ''
}

// 下载文件
const downloadFile = () => {
  if (attachments.value.length) {
    window.open(attachments.value[0].url, '_blank')
  }
}

// 获取用户昵称
const getUserNickname = (userId) => {
  // TODO: 实现用户昵称获取逻辑
  return `用户${userId}`
}
</script>

<style scoped>
.message-item-wrapper {
  margin-bottom: 15px;
}

.message-item {
  display: flex;
  gap: 10px;
  max-width: 80%;
}

.message-item.own-message {
  flex-direction: row-reverse;
  margin-left: auto;
}

.message-avatar {
  flex-shrink: 0;
}

.message-content {
  flex: 1;
  min-width: 0;
}

.message-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 5px;
  font-size: 12px;
}

.message-item.own-message .message-header {
  flex-direction: row-reverse;
}

.sender-name {
  font-weight: 500;
  color: #303133;
}

.message-time {
  color: #c0c4cc;
}

.message-body {
  background: #f0f2f5;
  padding: 8px 12px;
  border-radius: 8px;
  word-wrap: break-word;
  position: relative;
}

.message-item.own-message .message-body {
  background: #409eff;
  color: white;
}

.message-text {
  line-height: 1.4;
  white-space: pre-wrap;
}

.message-image {
  padding: 4px;
}

.message-file {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px;
  background: white;
  border-radius: 6px;
  border: 1px solid #e4e7ed;
}

.message-item.own-message .message-file {
  background: rgba(255, 255, 255, 0.9);
  color: #303133;
}

.file-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}

.file-details {
  flex: 1;
}

.file-name {
  font-weight: 500;
  margin-bottom: 2px;
}

.file-size {
  font-size: 12px;
  color: #909399;
}

.message-system {
  background: #f4f4f5;
  color: #909399;
  text-align: center;
  padding: 6px 12px;
  border-radius: 12px;
  font-size: 12px;
}

.message-attachments {
  margin-top: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.attachment-item {
  display: inline-block;
}

.file-attachment {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  background: rgba(255, 255, 255, 0.8);
  border-radius: 4px;
  font-size: 12px;
}

.message-mentions {
  margin-top: 6px;
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}

.message-status {
  margin-top: 4px;
  text-align: right;
}

.status-sending {
  color: #909399;
  animation: rotate 1s linear infinite;
}

.status-sent {
  color: #67c23a;
}

.status-delivered {
  color: #409eff;
}

.status-read {
  color: #409eff;
}

.status-failed {
  color: #f56c6c;
  cursor: pointer;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
