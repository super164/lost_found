<template>
  <div class="auth-wrap">
    <el-card>
      <h2 class="title">注册</h2>
      <el-form :model="form" :rules="rules" ref="formRef" label-width="90px">
        <el-form-item label="账号" prop="username">
          <el-input v-model="form.username" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input type="password" v-model="form.password" />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirm">
          <el-input type="password" v-model="form.confirm" />
        </el-form-item>
        <el-form-item label="学号/工号" prop="sid">
          <el-input v-model="form.sid" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="onSubmit">注册</el-button>
          <el-button type="text" @click="$router.push('/login')">去登录</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script>
import { api } from '../api'
export default {
  data() {
    return {
      form: { username: '', password: '', confirm: '', sid: '' },
      rules: {
        username: [{ required: true, message: '请输入账号' }],
        password: [{ required: true, message: '请输入密码' }],
        confirm: [
          { required: true, message: '请确认密码' },
          {
            validator: (rule, value, callback) => {
              if (value !== this.form.password) {
                callback(new Error('两次输入不一致'))
              } else {
                callback()
              }
            }
          }
        ],
        sid: [{ required: true, message: '请输入学号/工号' }]
      }
    }
  },
  methods: {
    onSubmit() {
      this.$refs.formRef.validate((valid) => {
        if (!valid) return
        api('/auth/register', { method: 'POST', body: JSON.stringify({ username: this.form.username, password: this.form.password, sid: this.form.sid }) })
          .then(() => {
            this.$message.success('注册成功，请登录')
            this.$router.replace('/login')
          })
          .catch((e) => {
            if (e && e.message === 'username_exists') this.$message.error('账号已存在')
            else this.$message.error('注册失败')
          })
      })
    }
  }
}
</script>

<style scoped>
.auth-wrap {
  max-width: 480px;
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
