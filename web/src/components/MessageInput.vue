<template>
  <div class="message-input">
    <!-- 工具栏 -->
    <div class="toolbar">
      <el-button size="small" @click="$refs.fileInput.click()">
        <el-icon><Paperclip /></el-icon>
        文件
      </el-button>
      <el-button size="small" @click="$refs.imageInput.click()">
        <el-icon><Picture /></el-icon>
        图片
      </el-button>
      <input 
        ref="fileInput" 
        type="file" 
        style="display: none" 
        @change="handleFileSelect"
        multiple
      />
      <input 
        ref="imageInput" 
        type="file" 
        accept="image/*" 
        style="display: none" 
        @change="handleImageSelect"
        multiple
      />
    </div>

    <!-- 输入框 -->
    <div class="input-wrapper">
      <el-input
        v-model="modelValue"
        type="textarea"
        :rows="3"
        placeholder="输入消息... (Ctrl+Enter 发送)"
        @keydown="handleKeydown"
        @input="$emit('update:modelValue', $event)"
      />
      <el-button 
        type="primary" 
        @click="$emit('send')" 
        :disabled="!modelValue.trim()"
        class="send-btn"
      >
        发送
      </el-button>
    </div>

    <!-- 文件预览 -->
    <div v-if="uploadingFiles.length" class="uploading-files">
      <div v-for="file in uploadingFiles" :key="file.id" class="file-item">
        <div class="file-info">
          <el-icon><Document /></el-icon>
          <span>{{ file.name }}</span>
        </div>
        <el-progress :percentage="file.progress" />
        <el-button size="small" @click="removeFile(file.id)">
          <el-icon><Close /></el-icon>
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, defineProps, defineEmits } from 'vue'
import { ElMessage } from 'element-plus'
import { Paperclip, Picture, Document, Close } from '@element-plus/icons-vue'
import { uploadApi } from '../api/chat'

const props = defineProps({
  modelValue: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['update:modelValue', 'send', 'file-uploaded'])

const fileInput = ref()
const imageInput = ref()
const uploadingFiles = ref([])

// 处理键盘事件
const handleKeydown = (event) => {
  if (event.key === 'Enter') {
    if (event.ctrlKey) {
      // Ctrl+Enter 发送
      emit('send')
      event.preventDefault()
    } else {
      // Enter 换行（默认行为）
    }
  }
}

// 处理文件选择
const handleFileSelect = (event) => {
  const files = Array.from(event.target.files)
  uploadFiles(files)
  event.target.value = ''
}

// 处理图片选择
const handleImageSelect = (event) => {
  const files = Array.from(event.target.files)
  uploadFiles(files)
  event.target.value = ''
}

// 上传文件
const uploadFiles = async (files) => {
  for (const file of files) {
    const fileId = Date.now() + Math.random()
    const fileItem = {
      id: fileId,
      name: file.name,
      progress: 0
    }
    
    uploadingFiles.value.push(fileItem)
    
    try {
      const response = await uploadApi.upload(file, (progressEvent) => {
        const progress = Math.round((progressEvent.loaded * 100) / progressEvent.total)
        fileItem.progress = progress
      })
      
      if (response.code === 0) {
        emit('file-uploaded', response.data)
        ElMessage.success(`${file.name} 上传成功`)
      }
    } catch (error) {
      ElMessage.error(`${file.name} 上传失败`)
    } finally {
      removeFile(fileId)
    }
  }
}

// 移除文件
const removeFile = (fileId) => {
  const index = uploadingFiles.value.findIndex(f => f.id === fileId)
  if (index > -1) {
    uploadingFiles.value.splice(index, 1)
  }
}
</script>

<style scoped>
.message-input {
  border-top: 1px solid #e4e7ed;
  padding: 15px 20px;
}

.toolbar {
  margin-bottom: 10px;
  display: flex;
  gap: 10px;
}

.input-wrapper {
  display: flex;
  gap: 10px;
  align-items: flex-end;
}

.input-wrapper .el-textarea {
  flex: 1;
}

.send-btn {
  height: auto;
}

.uploading-files {
  margin-top: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.file-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px;
  background: #f5f7fa;
  border-radius: 4px;
}

.file-info {
  display: flex;
  align-items: center;
  gap: 5px;
  flex: 1;
}

.file-info span {
  font-size: 14px;
  color: #606266;
}
</style>
