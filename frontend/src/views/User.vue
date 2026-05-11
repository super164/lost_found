<template>
  <div class="page">
    <el-card>
      <div class="header">
        <div>
          <h3>个人中心</h3>
          <p>账号：{{ user.username }}</p>
        </div>
        <div>
          <el-button type="primary" @click="$router.push('/publish')">发布信息</el-button>
        </div>
      </div>
    </el-card>
    <el-card class="card-gap">
      <div class="toolbar">
        <el-select v-model="filterType" placeholder="筛选类型" class="type-select">
          <el-option label="全部" value="" />
          <el-option label="失物" value="失物" />
          <el-option label="招领" value="招领" />
        </el-select>
      </div>
      <div class="list-grid" style="margin-top:16px">
        <ItemCard v-for="item in myFiltered" :key="item.id" :item="item" @click="toDetail(item.id)">
          <template #actions>
            <el-button size="small" @click.stop="onDelete(item.id)">删除</el-button>
          </template>
        </ItemCard>
      </div>
    </el-card>
  </div>
</template>

<script>
import ItemCard from '../components/ItemCard.vue'
import { api, getUser } from '../api'
export default {
  components: { ItemCard },
  data() {
    return {
      user: getUser(),
      posts: [],
      filterType: ''
    }
  },
  computed: {
    myFiltered() {
      const uid = this.user.username
      const mine = this.posts.filter(p => p.author === uid)
      if (!this.filterType) return mine
      return mine.filter(p => p.type === this.filterType)
    }
  },
  created() {
    this.load()
  },
  methods: {
    load() {
      api('/posts?mine=true')
        .then((res) => {
          this.posts = res
        })
        .catch(() => {
          this.posts = []
        })
    },
    toDetail(id) {
      this.$router.push('/detail/' + id)
    },
    onDelete(id) {
      api('/posts/' + id, { method: 'DELETE' })
        .then(() => {
          this.posts = this.posts.filter(p => p.id !== id)
          this.$message.success('已删除')
        })
        .catch(() => {
          this.$message.error('删除失败')
        })
    }
  }
}
</script>

<style scoped>
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.toolbar {
  display: flex;
  gap: 10px;
  align-items: center;
}
.type-select {
  width: 140px;
}
.card-gap {
  margin-top: 20px;
}
@media (max-width: 768px) {
  .header {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  .toolbar {
    flex-wrap: wrap;
  }
  .type-select {
    width: 100%;
  }
}
</style>
