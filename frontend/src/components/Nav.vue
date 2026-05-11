<template>
  <el-menu mode="horizontal" router class="nav">
    <el-menu-item index="/">首页</el-menu-item>
    <el-menu-item index="/publish">发布信息</el-menu-item>
    <el-menu-item v-if="loggedIn" index="/inbox">消息</el-menu-item>
    <el-menu-item v-if="loggedIn" index="/user">个人中心</el-menu-item>
    <el-menu-item v-if="loggedIn && role === 'admin'" index="/admin">管理员后台</el-menu-item>
    <el-sub-menu v-if="!loggedIn" index="auth">
      <template #title>账户</template>
      <el-menu-item index="/login">登录</el-menu-item>
      <el-menu-item index="/register">注册</el-menu-item>
    </el-sub-menu>
    <el-menu-item v-if="loggedIn" index="/login" @click="logout">退出登录</el-menu-item>
  </el-menu>
</template>

<script>
import { logout } from '../api'
export default {
  data() {
    return {
      loggedIn: localStorage.getItem('loggedIn') === 'true',
      role: (JSON.parse(localStorage.getItem('user') || '{}').role) || ''
    }
  },
  created() {
    this._authListener = () => {
      this.loggedIn = localStorage.getItem('loggedIn') === 'true'
      this.role = (JSON.parse(localStorage.getItem('user') || '{}').role) || ''
    }
    window.addEventListener('auth-changed', this._authListener)
  },
  beforeUnmount() {
    window.removeEventListener('auth-changed', this._authListener)
  },
  methods: {
    logout() {
      logout()
      this.loggedIn = false
      this.role = ''
      this.$router.push('/login')
      this.$message.success('已退出登录')
    }
  }
}
</script>

<style>
.nav {
  position: sticky;
  top: 0;
  z-index: 1000;
  backdrop-filter: saturate(180%) blur(6px);
  background-color: rgba(255,255,255,0.9);
  border-bottom: 1px solid #eee;
  overflow-x: auto;
  -webkit-overflow-scrolling: touch;
}
</style>
