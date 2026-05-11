<template>
  <div class="page">
    <el-card>
      <div class="top">
        <div>
          <div class="title">与 {{ peer }} 的对话</div>
          <div class="sub">关联信息：{{ post.title }}</div>
        </div>
        <div class="btn-bar">
          <el-button @click="$router.back()">返回</el-button>
        </div>
      </div>
    </el-card>

    <el-card class="chat-card">
      <div class="messages" ref="listRef">
        <div v-if="messages.length === 0" class="empty">暂无消息，发一句试试</div>
        <div v-for="m in messages" :key="m.id" class="row" :class="{ me: m.from === me }">
          <div class="bubble">
            <div class="text">{{ m.text }}</div>
            <div class="time">{{ m.time }}</div>
          </div>
        </div>
      </div>
      <div class="composer">
        <el-input
          v-model="draft"
          type="textarea"
          :rows="2"
          placeholder="输入消息，Enter 发送，Shift+Enter 换行"
          @keydown.enter.exact.prevent="send"
          @keydown.enter.shift.exact.stop
        />
        <el-button type="primary" @click="send">发送</el-button>
      </div>
    </el-card>
  </div>
</template>

<script>
import { api, getUser } from '../api'
export default {
  data() {
    return {
      post: { id: null, title: '', author: '', authorId: null },
      me: null,
      peer: '',
      peerId: null,
      messages: [],
      draft: '',
      poller: null
    }
  },
  created() {
    const postId = Number(this.$route.params.postId)
    const peerId = Number(this.$route.params.peerId)
    const user = getUser()
    this.me = user.id || null
    if (!this.me) {
      this.$router.replace('/login')
      return
    }
    if (!postId || !peerId) {
      this.$router.replace('/')
      return
    }
    if (peerId === this.me) {
      this.$message.warning('不能与自己聊天')
      this.$router.back()
      return
    }
    this.peerId = peerId
    api('/posts/' + postId)
      .then((p) => {
        this.post = p
        return api('/users/' + peerId)
      })
      .then((u2) => {
        this.peer = u2.username
        this.loadMessages()
        this.poller = window.setInterval(() => this.loadMessages(), 3000)
      })
      .catch(() => {
        this.$message.error('信息不存在')
        this.$router.replace('/')
      })
  },
  beforeUnmount() {
    if (this.poller) window.clearInterval(this.poller)
  },
  mounted() {
    this.scrollToBottom()
  },
  methods: {
    loadMessages() {
      if (!this.post.id || !this.peerId) return
      api(`/chats/messages?post_id=${this.post.id}&peer_id=${this.peerId}`)
        .then((res) => {
          this.messages = (res.messages || []).map(m => ({
            id: m.id,
            from: m.fromUserId,
            text: m.text,
            time: new Date(m.createdAt).toLocaleString()
          }))
          this.$nextTick(() => this.scrollToBottom())
        })
        .catch(() => {})
    },
    send() {
      const text = (this.draft || '').trim()
      if (!text) return
      if (this.peerId === this.me) return
      api('/chats/messages', { method: 'POST', body: JSON.stringify({ postId: this.post.id, peerId: this.peerId, text }) })
        .then((m) => {
          this.messages = [...this.messages, { id: m.id, from: m.fromUserId, text: m.text, time: new Date(m.createdAt).toLocaleString() }]
          this.draft = ''
          this.$nextTick(() => this.scrollToBottom())
        })
        .catch(() => {
          this.$message.error('发送失败')
        })
    },
    scrollToBottom() {
      const el = this.$refs.listRef
      if (el && el.scrollHeight != null) el.scrollTop = el.scrollHeight
    }
  }
}
</script>

<style scoped>
.top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.title {
  font-size: 18px;
  font-weight: 600;
}
.sub {
  color: var(--muted);
  margin-top: 4px;
}
.chat-card {
  margin-top: 12px;
}
.messages {
  height: 420px;
  overflow: auto;
  padding: 8px;
  background: #fff;
  border-radius: var(--radius);
}
.empty {
  color: var(--muted);
  text-align: center;
  padding: 40px 0;
}
.row {
  display: flex;
  margin: 10px 0;
}
.row.me {
  justify-content: flex-end;
}
.bubble {
  max-width: 76%;
  padding: 10px 12px;
  border-radius: 12px;
  background: #f2f6fc;
  box-shadow: 0 1px 2px rgba(0,0,0,0.04);
}
.row.me .bubble {
  background: rgba(64,158,255,0.12);
}
.text {
  white-space: pre-wrap;
  word-break: break-word;
}
.time {
  margin-top: 6px;
  font-size: 12px;
  color: var(--muted);
  text-align: right;
}
.composer {
  margin-top: 12px;
  display: flex;
  gap: 10px;
  align-items: flex-end;
}
.composer :deep(.el-textarea__inner) {
  resize: none;
}
@media (max-width: 768px) {
  .messages {
    height: 60vh;
  }
  .composer {
    flex-direction: column;
    align-items: stretch;
  }
  .composer .el-button {
    width: 100%;
  }
}
</style>
