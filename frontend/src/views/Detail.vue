<template>
  <el-card class="detail-card">
    <h2>{{ info.title }}</h2>
    <p>类型：{{ info.type }}</p>
    <p>描述：{{ info.desc }}</p>
    <p>发布时间：{{ info.time }}</p>
    <p v-if="info.contact">联系方式：{{ info.contact }}</p>
    <div class="btn-bar" style="margin-top:10px">
      <el-button type="success" v-if="info.authorId && info.authorId !== meId" @click="toChat">聊天</el-button>
      <el-button type="primary" v-if="info.contact" @click="call">联系TA</el-button>
      <el-button @click="copy">复制信息</el-button>
    </div>
    <el-button @click="$router.back()">返回</el-button>
  </el-card>
</template>

<script>
import { api, getUser } from '../api'
export default {
  data() {
    return {
      info: {},
      meId: null
    }
  },
  created() {
    this.meId = (getUser().id) || null
    const id = Number(this.$route.params.id)
    api('/posts/' + id)
      .then((res) => {
        this.info = res
      })
      .catch(() => {
        this.$message.error('信息不存在')
        this.$router.replace('/')
      })
  },
  methods: {
    toChat() {
      this.$router.push(`/chat/${this.info.id}/${this.info.authorId}`)
    },
    call() {
      const tel = this.info.contact || ''
      if (tel) {
        window.location.href = 'tel:' + tel
      }
    },
    copy() {
      const text = `${this.info.title} ${this.info.type} ${this.info.desc} ${this.info.time} ${this.info.contact || ''}`
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(text).then(() => {
          this.$message.success('已复制')
        })
      }
    }
  }
}
</script>

<style scoped>
.detail-card {
  margin: 20px;
}
@media (max-width: 768px) {
  .detail-card {
    margin: 12px;
  }
}
</style>
