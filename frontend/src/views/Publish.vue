<template>
  <el-form :model="form" :rules="rules" ref="formRef" label-width="80px" class="form">
    <el-form-item label="标题" prop="title">
      <el-input v-model="form.title"/>
    </el-form-item>
    <el-form-item label="类型" prop="type">
      <el-radio v-model="form.type" label="失物"/>
      <el-radio v-model="form.type" label="招领"/>
    </el-form-item>
    <el-form-item label="描述" prop="desc">
      <el-input type="textarea" v-model="form.desc"/>
    </el-form-item>
    <el-form-item label="联系方式" prop="contact">
      <el-input v-model="form.contact" placeholder="手机号或其他方式"/>
    </el-form-item>
    <el-button type="primary" @click="submit">发布</el-button>
  </el-form>
</template>

<script>
import { api } from '../api'
export default {
  data() {
    return {
      form: { title:'', type:'', desc:'', contact:'' },
      rules: {
        title: [{ required: true, message: '请输入标题' }],
        type: [{ required: true, message: '请选择类型' }],
        desc: [{ required: true, message: '请输入描述' }],
        contact: [
          { required: true, message: '请输入联系方式' },
          {
            validator: (rule, value, callback) => {
              const ok = /^1\d{10}$/.test(value) || value.length >= 5
              if (!ok) callback(new Error('请输入有效联系方式'))
              else callback()
            }
          }
        ]
      }
    }
  },
  methods: {
    submit() {
      this.$refs.formRef.validate((valid) => {
        if (!valid) return
        api('/posts', { method: 'POST', body: JSON.stringify(this.form) })
          .then(() => {
            this.$message.success('发布成功')
            this.$router.push('/')
          })
          .catch(() => {
            this.$message.error('发布失败')
          })
      })
    }
  }
}
</script>

<style scoped>
.form {
  max-width: 560px;
  margin: 20px auto;
  padding: 12px;
}
@media (max-width: 768px) {
  .form {
    max-width: none;
    margin: 12px;
  }
}
</style>
