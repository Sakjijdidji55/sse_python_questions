<template>
  <div class="min-h-screen bg-gray-50">
    <!-- 导航栏 -->
    <AppHeader />
    
    <!-- 主内容区域 -->
    <main class="transition-all duration-300">
      <router-view v-slot="{ Component }">
        <Transition name="page" mode="out-in">
          <component :is="Component" />
        </Transition>
      </router-view>
    </main>
    
    <!-- 页脚 -->
    <AppFooter />
    
    <!-- 返回顶部按钮 -->
    <BackToTop />
    
    <!-- 全局Toast组件 -->
    <ToastContainer />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useGlobalStore } from '@/stores/global'
import AppHeader from './AppHeader.vue'
import AppFooter from './AppFooter.vue'
import BackToTop from '@/components/Common/BackToTop.vue'
import ToastContainer from '@/components/Common/ToastContainer.vue'

const globalStore = useGlobalStore()

onMounted(() => {
  // 初始化全局状态
  globalStore.initialize()
})
</script>

<style scoped>
/* 页面过渡动画 */
.page-enter-active,
.page-leave-active {
  transition: opacity 0.3s ease-out, transform 0.3s ease-out;
}

.page-enter-from {
  opacity: 0;
  transform: translateY(10px);
}

.page-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>