<template>
  <div class="page">
    <div class="toolbar">
      <Search v-model="keywords" placeholder="搜索物品关键词" @search="onSearch" />
      <el-select v-model="filterType" placeholder="筛选类型" class="type-select">
        <el-option label="全部" value="" />
        <el-option label="失物" value="失物" />
        <el-option label="招领" value="招领" />
      </el-select>
    </div>
    <div class="list-grid">
      <ItemCard v-for="item in filtered" :key="item.id" :item="item" @click="toDetail(item.id)" />
    </div>
  </div>
</template>

<script>
import Search from '../components/Search.vue'
import ItemCard from '../components/ItemCard.vue'
import { api } from '../api'
export default {
  components: { Search, ItemCard },
  data() {
    return {
      keywords: '',
      filterType: '',
      posts: []
    }
  },
  computed: {
    filtered() {
      let arr = this.posts
      if (this.filterType) arr = arr.filter(i => i.type === this.filterType)
      if (this.keywords) {
        const k = this.keywords.trim()
        arr = arr.filter(i => (i.title + i.desc).includes(k))
      }
      return arr
    }
  },
  created() {
    this.load()
  },
  methods: {
    load() {
      api('/posts')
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
    onSearch() {}
  }
}
</script>

<style scoped>
.toolbar {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 12px;
}
.type-select {
  width: 140px;
}
@media (max-width: 768px) {
  .toolbar {
    flex-wrap: wrap;
  }
  .type-select {
    width: 100%;
  }
}
</style>
