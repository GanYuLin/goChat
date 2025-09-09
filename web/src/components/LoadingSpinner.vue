<template>
  <div class="loading-spinner" :class="{ small: size === 'small', large: size === 'large' }">
    <div class="spinner">
      <div class="dot1"></div>
      <div class="dot2"></div>
      <div class="dot3"></div>
    </div>
    <p v-if="text" class="loading-text">{{ text }}</p>
  </div>
</template>

<script setup>
defineProps({
  size: {
    type: String,
    default: 'normal',
    validator: (value) => ['small', 'normal', 'large'].includes(value)
  },
  text: {
    type: String,
    default: ''
  }
})
</script>

<style scoped>
.loading-spinner {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.loading-spinner.small {
  padding: 10px;
}

.loading-spinner.large {
  padding: 40px;
}

.spinner {
  display: flex;
  gap: 4px;
}

.spinner div {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #67c23a;
  animation: bounce 1.4s ease-in-out infinite both;
}

.loading-spinner.small .spinner div {
  width: 6px;
  height: 6px;
}

.loading-spinner.large .spinner div {
  width: 12px;
  height: 12px;
}

.dot1 {
  animation-delay: -0.32s;
}

.dot2 {
  animation-delay: -0.16s;
}

.dot3 {
  animation-delay: 0s;
}

@keyframes bounce {
  0%, 80%, 100% {
    transform: scale(0.8);
    opacity: 0.5;
  }
  40% {
    transform: scale(1.2);
    opacity: 1;
  }
}

.loading-text {
  margin-top: 12px;
  font-size: 14px;
  color: #909399;
  text-align: center;
}

.loading-spinner.small .loading-text {
  font-size: 12px;
  margin-top: 8px;
}

.loading-spinner.large .loading-text {
  font-size: 16px;
  margin-top: 16px;
}
</style>
