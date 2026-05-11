<template>
  <div class="auth-wrap">
    <el-card>
      <h2 class="title">登录</h2>
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="账号" prop="username">
          <el-input v-model="form.username" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input type="password" v-model="form.password" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="onSubmit">登录</el-button>
          <el-button type="text" @click="$router.push('/register')">去注册</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script>
import { api, setAuth } from '../api'
export default {
  data() {
    return {
      form: { username: '', password: '' },
      rules: {
        username: [{ required: true, message: '请输入账号' }],
        password: [{ required: true, message: '请输入密码' }]
      }
    }
  },
  created() {
    const reason = this.$route.query.reason || sessionStorage.getItem('logoutReason')
    if (reason) {
      sessionStorage.removeItem('logoutReason')
      if (reason === 'disabled') this.$message.warning('账号已被禁用，已退出登录')
      if (reason === 'deleted') this.$message.warning('账号已被删除，已退出登录')
    }
  },
  methods: {
    onSubmit() {
      this.$refs.formRef.validate((valid) => {
        if (!valid) return
        api('/auth/login', { method: 'POST', body: JSON.stringify(this.form) })
          .then((res) => {
            setAuth(res.token, res.user)
            this.$message.success('登录成功')
            const redirect = this.$route.query.redirect || '/'
            this.$router.replace(redirect)
          })
          .catch(() => {
            this.$message.error('登录失败')
          })
      })
    }
  }
}
</script>

<style scoped>
.auth-wrap {
  max-width: 420px;
  margin: 40px auto;
  padding: 12px;
}
.title {
  text-align: center;
}
@media (max-width: 768px) {
  .auth-wrap {
    max-width: none;
    margin: 12px;
  }
}
</style>
