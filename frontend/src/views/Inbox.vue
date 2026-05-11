<template>
  <div class="page">
    <el-card>
      <div class="top">
        <div>
          <div class="title">消息</div>
          <div class="sub">查看你发起或收到的聊天</div>
        </div>
        <div class="btn-bar">
          <el-button @click="load">刷新</el-button>
        </div>
      </div>
    </el-card>

    <el-card class="card-gap">
      <el-table :data="rooms" style="width:100%" @row-click="open">
        <el-table-column prop="peerUsername" label="对方" width="180" />
        <el-table-column prop="postTitle" label="关联信息" min-width="240" />
        <el-table-column prop="lastText" label="最后一条" min-width="260" />
        <el-table-column prop="lastCreatedAt" label="时间" width="200">
          <template #default="{ row }">
            {{ row.lastCreatedAt ? new Date(row.lastCreatedAt).toLocaleString() : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click.stop="open(row)">进入</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div v-if="rooms.length === 0" class="empty">暂无会话</div>
    </el-card>
  </div>
</template>

<script>
import { api } from '../api'
export default {
  data() {
    return {
      rooms: []
    }
  },
  created() {
    this.load()
  },
  methods: {
    load() {
      api('/chats/rooms')
        .then((res) => {
          this.rooms = res || []
        })
        .catch(() => {
          this.rooms = []
        })
    },
    open(row) {
      if (!row || !row.postId || !row.peerId) return
      this.$router.push(`/chat/${row.postId}/${row.peerId}`)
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
.card-gap {
  margin-top: 12px;
}
.empty {
  color: var(--muted);
  text-align: center;
  padding: 18px 0;
}
</style>

