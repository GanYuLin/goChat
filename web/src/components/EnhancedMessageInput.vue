<template>
  <div class="enhanced-message-input">
    <!-- 表情选择器 -->
    <div v-if="showEmojiPicker" class="emoji-picker">
      <div class="emoji-grid">
        <span 
          v-for="emoji in commonEmojis" 
          :key="emoji" 
          class="emoji-item"
          @click="insertEmoji(emoji)"
        >
          {{ emoji }}
        </span>
      </div>
    </div>

    <!-- @用户提示 -->
    <div v-if="showMentionSuggestions" class="mention-suggestions">
      <div 
        v-for="user in mentionUsers" 
        :key="user.id"
        class="mention-item"
        @click="selectMention(user)"
      >
        <el-avatar :size="24" :src="user.avatar">
          {{ user.nickname[0] }}
        </el-avatar>
        <span class="mention-name">{{ user.nickname }}</span>
      </div>
    </div>

    <!-- 输入工具栏 -->
    <div class="input-toolbar">
      <div class="toolbar-left">
        <el-tooltip content="表情" placement="top">
          <el-button 
            circle 
            class="toolbar-btn emoji-btn"
            :class="{ active: showEmojiPicker }"
            @click="toggleEmojiPicker"
          >
            😀
          </el-button>
        </el-tooltip>
        
        <input 
          type="file" 
          ref="fileInput" 
          @change="handleFileUpload" 
          accept="image/*,video/*,.pdf,.doc,.docx" 
          multiple
          style="display: none;"
        />
        
        <el-tooltip content="发送文件" placement="top">
          <el-button circle class="toolbar-btn" @click="$refs.fileInput?.click()">
            <el-icon><Paperclip /></el-icon>
          </el-button>
        </el-tooltip>
        
        <el-tooltip content="发送图片" placement="top">
          <input 
            type="file" 
            ref="imageInput" 
            @change="handleImageUpload" 
            accept="image/*" 
            multiple
            style="display: none;"
          />
          <el-button circle class="toolbar-btn" @click="$refs.imageInput?.click()">
            <el-icon><Picture /></el-icon>
          </el-button>
        </el-tooltip>
      </div>
      
      <div class="toolbar-right">
        <el-tooltip content="语音输入" placement="top">
          <el-button 
            circle 
            class="toolbar-btn voice-btn"
            :class="{ recording: isRecording }"
            @mousedown="startRecording"
            @mouseup="stopRecording"
            @mouseleave="stopRecording"
          >
            <el-icon><Microphone /></el-icon>
          </el-button>
        </el-tooltip>
      </div>
    </div>
    
    <!-- 增强输入框 -->
    <div class="input-container">
      <div class="input-wrapper">
        <el-input
          ref="textInput"
          v-model="inputValue"
          type="textarea"
          :autosize="{ minRows: 1, maxRows: 4 }"
          :placeholder="placeholder"
          class="message-textarea"
          @keydown="handleKeyDown"
          @input="handleInput"
          @focus="handleFocus"
          @blur="handleBlur"
        />
        
        <!-- 字数统计 -->
        <div v-if="showCharCount" class="char-count">
          {{ inputValue.length }} / {{ maxLength }}
        </div>
      </div>
      
      <el-button 
        type="primary" 
        circle 
        size="large"
        class="send-button"
        :class="{ 'has-content': hasContent }"
        @click="handleSend"
        :disabled="!canSend"
      >
        <el-icon><Promotion /></el-icon>
      </el-button>
    </div>

    <!-- 语音录制提示 -->
    <div v-if="isRecording" class="recording-overlay">
      <div class="recording-content">
        <el-icon class="recording-icon"><Microphone /></el-icon>
        <p>正在录音... 松开发送</p>
        <div class="recording-time">{{ recordingTime }}s</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { Paperclip, Picture, Microphone, Promotion } from '@element-plus/icons-vue'

const props = defineProps({
  placeholder: {
    type: String,
    default: '输入消息...'
  },
  maxLength: {
    type: Number,
    default: 1000
  },
  showCharCount: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['send', 'fileUpload', 'voiceRecord', 'mentionUser'])

// 响应式数据
const inputValue = ref('')
const showEmojiPicker = ref(false)
const showMentionSuggestions = ref(false)
const mentionUsers = ref([])
const isRecording = ref(false)
const recordingTime = ref(0)
const textInput = ref()
const fileInput = ref()
const imageInput = ref()

// 常用表情
const commonEmojis = [
  '😀', '😃', '😄', '😁', '😊', '😍', '🤔', '😢',
  '😂', '❤️', '👍', '👎', '👌', '✌️', '🎉', '🔥',
  '💯', '✨', '🌟', '⭐', '💫', '🎊', '🎁', '🎈'
]

// 计算属性
const hasContent = computed(() => inputValue.value.trim().length > 0)
const canSend = computed(() => hasContent.value && inputValue.value.length <= props.maxLength)

// 录音计时器
let recordingTimer = null

// 方法
const toggleEmojiPicker = () => {
  showEmojiPicker.value = !showEmojiPicker.value
  showMentionSuggestions.value = false
}

const insertEmoji = (emoji) => {
  const textarea = textInput.value.textarea
  const start = textarea.selectionStart
  const end = textarea.selectionEnd
  
  inputValue.value = inputValue.value.substring(0, start) + emoji + inputValue.value.substring(end)
  
  nextTick(() => {
    textarea.focus()
    textarea.setSelectionRange(start + emoji.length, start + emoji.length)
  })
}

const handleInput = (value) => {
  // 检测@提及
  const words = value.split(' ')
  const lastWord = words[words.length - 1]
  
  if (lastWord.startsWith('@') && lastWord.length > 1) {
    // 这里应该调用API搜索用户
    showMentionSuggestions.value = true
    // emit('mentionUser', lastWord.substring(1))
  } else {
    showMentionSuggestions.value = false
  }
}

const selectMention = (user) => {
  const words = inputValue.value.split(' ')
  words[words.length - 1] = `@${user.nickname} `
  inputValue.value = words.join(' ')
  
  showMentionSuggestions.value = false
  textInput.value.textarea.focus()
}

const handleKeyDown = (event) => {
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    handleSend()
  }
  
  if (event.key === 'Escape') {
    showEmojiPicker.value = false
    showMentionSuggestions.value = false
  }
}

const handleSend = () => {
  if (canSend.value) {
    emit('send', inputValue.value.trim())
    inputValue.value = ''
    showEmojiPicker.value = false
    showMentionSuggestions.value = false
  }
}

const handleFocus = () => {
  // 输入框获得焦点时的处理
}

const handleBlur = () => {
  // 延迟隐藏，避免点击选择时立即消失
  setTimeout(() => {
    showEmojiPicker.value = false
    showMentionSuggestions.value = false
  }, 200)
}

const handleFileUpload = (event) => {
  const files = Array.from(event.target.files)
  if (files.length > 0) {
    emit('fileUpload', files)
    event.target.value = ''
  }
}

const handleImageUpload = (event) => {
  const files = Array.from(event.target.files).filter(file => file.type.startsWith('image/'))
  if (files.length > 0) {
    emit('fileUpload', files)
    event.target.value = ''
  }
}

const startRecording = () => {
  isRecording.value = true
  recordingTime.value = 0
  
  recordingTimer = setInterval(() => {
    recordingTime.value++
    if (recordingTime.value >= 60) {
      stopRecording() // 自动停止录音
    }
  }, 1000)
  
  // 这里应该启动真实的语音录制
}

const stopRecording = () => {
  if (isRecording.value) {
    isRecording.value = false
    if (recordingTimer) {
      clearInterval(recordingTimer)
      recordingTimer = null
    }
    
    if (recordingTime.value >= 1) {
      // 录音时间足够，发送语音消息
      emit('voiceRecord', recordingTime.value)
    } else {
      ElMessage.warning('录音时间太短')
    }
    
    recordingTime.value = 0
  }
}

// 点击外部关闭弹窗
const closePopups = () => {
  showEmojiPicker.value = false
  showMentionSuggestions.value = false
}

// 暴露方法给父组件
defineExpose({
  focus: () => textInput.value?.focus(),
  clear: () => { inputValue.value = '' },
  closePopups
})
</script>

<style scoped>
.enhanced-message-input {
  position: relative;
}

/* 表情选择器 */
.emoji-picker {
  position: absolute;
  bottom: 100%;
  left: 0;
  right: 0;
  background: rgba(255, 255, 255, 0.98);
  backdrop-filter: blur(20px);
  border: 1px solid #e4e7ed;
  border-radius: 12px;
  padding: 16px;
  margin-bottom: 8px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
  z-index: 1000;
}

.emoji-grid {
  display: grid;
  grid-template-columns: repeat(8, 1fr);
  gap: 8px;
  max-height: 200px;
  overflow-y: auto;
}

.emoji-item {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  border-radius: 6px;
  font-size: 18px;
  transition: all 0.2s;
}

.emoji-item:hover {
  background: #f5f7fa;
  transform: scale(1.2);
}

/* @用户提示 */
.mention-suggestions {
  position: absolute;
  bottom: 100%;
  left: 0;
  right: 0;
  background: rgba(255, 255, 255, 0.98);
  backdrop-filter: blur(20px);
  border: 1px solid #e4e7ed;
  border-radius: 12px;
  margin-bottom: 8px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
  z-index: 1000;
  max-height: 200px;
  overflow-y: auto;
}

.mention-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  cursor: pointer;
  transition: background 0.2s;
}

.mention-item:hover {
  background: #f5f7fa;
}

.mention-name {
  font-size: 14px;
  color: #303133;
}

/* 工具栏 */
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
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  border: 1px solid transparent;
}

.toolbar-btn:hover {
  color: #67c23a;
  background: rgba(103, 194, 58, 0.1);
  border-color: rgba(103, 194, 58, 0.2);
  transform: translateY(-2px);
}

.toolbar-btn.active {
  color: #67c23a;
  background: rgba(103, 194, 58, 0.15);
  border-color: rgba(103, 194, 58, 0.3);
}

.emoji-btn {
  font-size: 16px;
  font-family: "Apple Color Emoji", "Segoe UI Emoji", sans-serif;
}

.voice-btn.recording {
  color: #f56c6c;
  background: rgba(245, 108, 108, 0.1);
  border-color: rgba(245, 108, 108, 0.3);
  animation: pulse 1s infinite;
}

@keyframes pulse {
  0% {
    box-shadow: 0 0 0 0 rgba(245, 108, 108, 0.4);
  }
  70% {
    box-shadow: 0 0 0 10px rgba(245, 108, 108, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(245, 108, 108, 0);
  }
}

/* 输入容器 */
.input-container {
  display: flex;
  align-items: flex-end;
  gap: 12px;
}

.input-wrapper {
  flex: 1;
  position: relative;
}

.char-count {
  position: absolute;
  bottom: 8px;
  right: 12px;
  font-size: 12px;
  color: #c0c4cc;
  background: rgba(255, 255, 255, 0.8);
  padding: 2px 6px;
  border-radius: 4px;
}

.message-textarea :deep(.el-textarea__inner) {
  border-radius: 20px;
  background: rgba(245, 247, 250, 0.8);
  backdrop-filter: blur(10px);
  border: 1px solid rgba(228, 231, 237, 0.6);
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  resize: none;
  padding: 12px 16px;
  font-size: 14px;
  line-height: 1.4;
}

.message-textarea :deep(.el-textarea__inner):focus {
  border-color: #67c23a;
  box-shadow: 0 0 0 3px rgba(103, 194, 58, 0.1);
  background: rgba(255, 255, 255, 0.95);
}

.send-button {
  background: #c0c4cc !important;
  border-color: #c0c4cc !important;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.send-button.has-content {
  background: linear-gradient(135deg, #67c23a, #5cb230) !important;
  border-color: #67c23a !important;
  box-shadow: 0 4px 16px rgba(103, 194, 58, 0.3);
  transform: scale(1.05);
}

.send-button.has-content:hover {
  transform: scale(1.1) translateY(-2px);
  box-shadow: 0 6px 20px rgba(103, 194, 58, 0.4);
}

.send-button:active {
  transform: scale(0.95);
}

/* 录音遮罩 */
.recording-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.7);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 2000;
  backdrop-filter: blur(5px);
}

.recording-content {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  padding: 40px;
  border-radius: 20px;
  text-align: center;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
}

.recording-icon {
  font-size: 48px;
  color: #f56c6c;
  margin-bottom: 16px;
  animation: pulse 1s infinite;
}

.recording-content p {
  font-size: 16px;
  color: #303133;
  margin: 0 0 12px 0;
}

.recording-time {
  font-size: 24px;
  font-weight: bold;
  color: #f56c6c;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .emoji-grid {
    grid-template-columns: repeat(6, 1fr);
  }
  
  .toolbar-left,
  .toolbar-right {
    gap: 4px;
  }
  
  .input-container {
    gap: 8px;
  }
}
</style>
