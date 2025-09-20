<template>
  <header class="sticky top-0 z-50 bg-white shadow-sm border-b border-gray-200">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="flex justify-between items-center h-16">
        <!-- 左侧：Logo和导航 -->
        <div class="flex items-center">
          <!-- Logo -->
          <router-link to="/" class="flex items-center">
            <div class="w-10 h-10 bg-primary-500 text-white rounded-lg flex items-center justify-center mr-3">
              <svg class="w-6 h-6" fill="currentColor" viewBox="0 0 20 20">
                <path d="M10.394 2.08a1 1 0 00-.788 0l-7 3a1 1 0 000 1.84L5.25 8.051a.999.999 0 01.356-.257l4-1.714a1 1 0 11.788 1.84L7.667 9.088l1.94.831a1 1 0 00.787 0l7-3a1 1 0 000-1.84l-7-3zM3.31 9.397L5 10.12v4.102a8.969 8.969 0 00-1.05-.174 1 1 0 01-.89-.89 11.115 11.115 0 01.25-3.762zM9.3 16.573A9.026 9.026 0 007 14.935v-3.957l1.818.78a3 3 0 002.364 0l5.508-2.361a11.026 11.026 0 01.25 3.762 1 1 0 01-.89.89 8.968 8.968 0 00-5.35 2.524 1 1 0 01-1.4 0zM6 18a1 1 0 001-1v-2.065a8.935 8.935 0 00-2-.712V17a1 1 0 001 1z"/>
              </svg>
            </div>
            <h1 class="text-lg font-bold text-gray-900 hidden sm:block">中山大学刷题平台</h1>
          </router-link>
          
          <!-- 主导航 -->
          <nav class="hidden md:flex ml-8 space-x-8">
            <router-link 
              v-for="item in navItems" 
              :key="item.name"
              :to="item.path"
              class="text-gray-600 hover:text-primary-600 px-3 py-2 text-sm font-medium transition-colors duration-200"
              :class="{ 'text-primary-600 border-b-2 border-primary-600': $route.path === item.path }"
            >
              {{ item.name }}
            </router-link>
          </nav>
        </div>
        
        <!-- 右侧：搜索、用户菜单 -->
        <div class="flex items-center space-x-4">
          <!-- 搜索框 -->
          <div class="hidden lg:flex items-center">
            <div class="relative">
              <input
                v-model="searchQuery"
                type="text"
                placeholder="搜索题目..."
                class="w-64 pl-10 pr-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                @keyup.enter="handleSearch"
              >
              <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                <svg class="w-5 h-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"/>
                </svg>
              </div>
            </div>
          </div>
          
          <!-- 主题切换按钮 -->
          <button
            @click="toggleTheme"
            class="p-2 text-gray-400 hover:text-gray-600 transition-colors"
            :title="globalStore.isDark ? '切换到浅色主题' : '切换到深色主题'"
          >
            <svg v-if="globalStore.isDark" class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 2a1 1 0 011 1v1a1 1 0 11-2 0V3a1 1 0 011-1zm4 8a4 4 0 11-8 0 4 4 0 018 0zm-.464 4.95l.707.707a1 1 0 001.414-1.414l-.707-.707a1 1 0 00-1.414 1.414zm2.12-10.607a1 1 0 010 1.414l-.706.707a1 1 0 11-1.414-1.414l.707-.707a1 1 0 011.414 0zM17 11a1 1 0 100-2h-1a1 1 0 100 2h1zm-7 4a1 1 0 011 1v1a1 1 0 11-2 0v-1a1 1 0 011-1zM5.05 6.464A1 1 0 106.465 5.05l-.708-.707a1 1 0 00-1.414 1.414l.707.707zm1.414 8.486l-.707.707a1 1 0 01-1.414-1.414l.707-.707a1 1 0 011.414 1.414zM4 11a1 1 0 100-2H3a1 1 0 000 2h1z" clip-rule="evenodd"/>
            </svg>
            <svg v-else class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
              <path d="M17.293 13.293A8 8 0 016.707 2.707a8.001 8.001 0 1010.586 10.586z"/>
            </svg>
          </button>
          
          <!-- 用户菜单 -->
          <div v-if="authStore.isAuthenticated" class="relative">
            <Menu as="div" class="relative">
              <MenuButton class="flex items-center space-x-2 p-2 rounded-lg hover:bg-gray-100 transition-colors">
                <img 
                  :src="getAvatarUrl(authStore.user?.id || 0, authStore.user?.avatar_url)" 
                  :alt="authStore.user?.username"
                  class="w-8 h-8 rounded-full border-2 border-transparent hover:border-primary-500 transition-colors"
                >
                <ChevronDownIcon class="w-4 h-4 text-gray-500 hidden sm:block" />
              </MenuButton>
              
              <transition
                enter-active-class="transition duration-100 ease-out"
                enter-from-class="transform scale-95 opacity-0"
                enter-to-class="transform scale-100 opacity-100"
                leave-active-class="transition duration-75 ease-in"
                leave-from-class="transform scale-100 opacity-100"
                leave-to-class="transform scale-95 opacity-0"
              >
                <MenuItems class="absolute right-0 z-10 mt-2 w-48 origin-top-right rounded-md bg-white py-1 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                  <MenuItem v-slot="{ active }">
                    <router-link 
                      :to="`/profile/${authStore.user?.id}`"
                      :class="[active ? 'bg-gray-100' : '', 'block px-4 py-2 text-sm text-gray-700']"
                    >
                      个人中心
                    </router-link>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <router-link 
                      :to="`/my_progress/${authStore.user?.id}`"
                      :class="[active ? 'bg-gray-100' : '', 'block px-4 py-2 text-sm text-gray-700']"
                    >
                      学习进度
                    </router-link>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <router-link 
                      :to="`/favorites/${authStore.user?.id}`"
                      :class="[active ? 'bg-gray-100' : '', 'block px-4 py-2 text-sm text-gray-700']"
                    >
                      我的收藏
                    </router-link>
                  </MenuItem>
                  <MenuItem v-if="authStore.isTeacher || authStore.isAdmin" v-slot="{ active }">
                    <router-link 
                      to="/admin/dashboard"
                      :class="[active ? 'bg-gray-100' : '', 'block px-4 py-2 text-sm text-gray-700']"
                    >
                      管理后台
                    </router-link>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button
                      @click="handleLogout"
                      :class="[active ? 'bg-gray-100' : '', 'block w-full text-left px-4 py-2 text-sm text-gray-700']"
                    >
                      退出登录
                    </button>
                  </MenuItem>
                </MenuItems>
              </transition>
            </Menu>
          </div>
          
          <!-- 未登录状态的登录/注册按钮 -->
          <div v-else class="flex items-center space-x-2">
            <router-link 
              to="/login" 
              class="text-gray-600 hover:text-primary-600 px-3 py-2 text-sm font-medium transition-colors"
            >
              登录
            </router-link>
            <router-link 
              to="/register" 
              class="bg-primary-500 text-white hover:bg-primary-600 px-4 py-2 rounded-lg text-sm font-medium transition-colors"
            >
              注册
            </router-link>
          </div>
          
          <!-- 移动端菜单按钮 -->
          <button
            @click="mobileMenuOpen = !mobileMenuOpen"
            class="md:hidden p-2 text-gray-400 hover:text-gray-600"
          >
            <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16"/>
            </svg>
          </button>
        </div>
      </div>
      
      <!-- 移动端导航菜单 -->
      <div v-show="mobileMenuOpen" class="md:hidden border-t border-gray-200 py-4">
        <div class="space-y-2">
          <!-- 移动端搜索 -->
          <div class="px-2 pb-2 border-b border-gray-200">
            <input
              v-model="searchQuery"
              type="text"
              placeholder="搜索题目..."
              class="w-full pl-8 pr-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-transparent"
              @keyup.enter="handleSearch"
            >
          </div>
          
          <!-- 移动端导航项 -->
          <router-link 
            v-for="item in navItems" 
            :key="item.name"
            :to="item.path"
            class="block px-3 py-2 text-base font-medium text-gray-600 hover:text-primary-600 hover:bg-gray-50 rounded-md"
            @click="mobileMenuOpen = false"
          >
            {{ item.name }}
          </router-link>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { ChevronDownIcon } from '@heroicons/vue/20/solid'
import { useAuthStore } from '@/stores/auth'
import { useGlobalStore } from '@/stores/global'
import { getAvatarUrl } from '@/utils'

const router = useRouter()
const authStore = useAuthStore()
const globalStore = useGlobalStore()

const searchQuery = ref('')
const mobileMenuOpen = ref(false)

// 导航项
const navItems = [
  { name: '首页', path: '/' },
  { name: '题库', path: '/questions' },
  { name: '竞赛', path: '/contests' },
  { name: '排行榜', path: '/ranking' },
  { name: '学习资源', path: '/resources' }
]

// 搜索处理
const handleSearch = () => {
  if (searchQuery.value.trim()) {
    router.push({
      name: 'Questions',
      query: { search: searchQuery.value.trim() }
    })
    searchQuery.value = ''
    mobileMenuOpen.value = false
  }
}

// 主题切换
const toggleTheme = () => {
  const newTheme = globalStore.isDark ? 'light' : 'dark'
  globalStore.setTheme(newTheme)
}

// 登出处理
const handleLogout = async () => {
  await authStore.logout()
  globalStore.addToast({
    type: 'success',
    title: '已成功退出登录'
  })
  router.push('/')
}
</script>