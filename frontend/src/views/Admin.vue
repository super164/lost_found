<template>
  <div style="max-width:1100px;margin:20px auto">
    <el-card>
      <div style="display:flex;align-items:center;justify-content:space-between">
        <div>
          <h3>管理员后台</h3>
          <p style="margin:0;color:#666">支持管理普通用户账号与失物招领信息</p>
        </div>
        <div>
          <el-button @click="reload">刷新</el-button>
        </div>
      </div>
    </el-card>

    <el-card style="margin-top:16px">
      <el-tabs v-model="tab">
        <el-tab-pane label="用户管理" name="users">
          <div style="display:flex;gap:10px;align-items:center;margin-bottom:12px">
            <el-input v-model="newUser.username" placeholder="账号" style="width:180px" />
            <el-input v-model="newUser.password" placeholder="密码" style="width:180px" />
            <el-input v-model="newUser.sid" placeholder="学号/工号" style="width:180px" />
            <el-select v-model="newUser.role" placeholder="角色" style="width:140px">
              <el-option label="普通用户" value="user" />
              <el-option label="管理员" value="admin" />
            </el-select>
            <el-button type="primary" @click="createUser">创建</el-button>
          </div>
          <el-table :data="users" style="width:100%">
            <el-table-column prop="id" label="ID" width="80" />
            <el-table-column prop="username" label="账号" width="160" />
            <el-table-column prop="sid" label="学号/工号" width="160" />
            <el-table-column prop="role" label="角色" width="120" />
            <el-table-column label="状态" width="120">
              <template #default="{ row }">
                <el-tag v-if="row.disabled" type="danger">禁用</el-tag>
                <el-tag v-else type="success">正常</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" fixed="right" width="320">
              <template #default="{ row }">
                <el-button size="small" @click="toggleUser(row)">{{ row.disabled ? '启用' : '禁用' }}</el-button>
                <el-button size="small" @click="resetPassword(row)">重置密码</el-button>
                <el-button size="small" type="danger" :disabled="row.username === 'admin'" @click="deleteUser(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="信息管理" name="posts">
          <div style="display:flex;gap:10px;align-items:center;margin-bottom:12px">
            <el-select v-model="postType" placeholder="筛选类型" style="width:140px">
              <el-option label="全部" value="" />
              <el-option label="失物" value="失物" />
              <el-option label="招领" value="招领" />
            </el-select>
            <el-input v-model="postKeyword" placeholder="关键词（标题/描述/作者）" style="width:260px" />
          </div>
          <el-table :data="filteredPosts" style="width:100%">
            <el-table-column prop="id" label="ID" width="90" />
            <el-table-column prop="title" label="标题" min-width="220" />
            <el-table-column prop="type" label="类型" width="120" />
            <el-table-column prop="author" label="发布人" width="140" />
            <el-table-column prop="time" label="时间" width="140" />
            <el-table-column label="操作" fixed="right" width="260">
              <template #default="{ row }">
                <el-button size="small" @click="toDetail(row.id)">查看</el-button>
                <el-button size="small" @click="openEdit(row)">编辑</el-button>
                <el-button size="small" type="danger" @click="deletePost(row.id)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <el-dialog v-model="editVisible" title="编辑信息" width="560px">
      <el-form :model="editForm" label-width="80px">
        <el-form-item label="标题">
          <el-input v-model="editForm.title" />
        </el-form-item>
        <el-form-item label="类型">
          <el-radio v-model="editForm.type" label="失物" />
          <el-radio v-model="editForm.type" label="招领" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input type="textarea" v-model="editForm.desc" />
        </el-form-item>
        <el-form-item label="联系方式">
          <el-input v-model="editForm.contact" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editVisible = false">取消</el-button>
        <el-button type="primary" @click="saveEdit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { api } from '../api'
export default {
  data() {
    return {
      tab: 'users',
      users: [],
      posts: [],
      newUser: { username: '', password: '', sid: '', role: 'user' },
      postType: '',
      postKeyword: '',
      editVisible: false,
      editForm: { id: null, title: '', type: '', desc: '', contact: '' }
    }
  },
  computed: {
    filteredPosts() {
      let arr = this.posts
      if (this.postType) arr = arr.filter(p => p.type === this.postType)
      if (this.postKeyword) {
        const k = this.postKeyword.trim()
        arr = arr.filter(p => (p.title + p.desc + (p.author || '')).includes(k))
      }
      return arr
    }
  },
  created() {
    this.reload()
  },
  methods: {
    reload() {
      Promise.all([api('/admin/users'), api('/admin/posts')])
        .then(([users, posts]) => {
          this.users = users
          this.posts = posts
        })
        .catch(() => {
          this.users = []
          this.posts = []
        })
    },
    createUser() {
      const username = this.newUser.username.trim()
      const password = this.newUser.password.trim()
      const sid = this.newUser.sid.trim()
      if (!username || !password || !sid) return this.$message.error('请填写账号、密码、学号/工号')
      api('/admin/users', { method: 'POST', body: JSON.stringify({ username, password, sid, role: this.newUser.role }) })
        .then(() => {
          this.newUser = { username: '', password: '', sid: '', role: 'user' }
          this.$message.success('创建成功')
          this.reload()
        })
        .catch((e) => {
          if (e && e.message === 'username_exists') this.$message.error('账号已存在')
          else this.$message.error('创建失败')
        })
    },
    toggleUser(row) {
      if (row.username === 'admin') return
      api('/admin/users/' + row.id, { method: 'PATCH', body: JSON.stringify({ disabled: !row.disabled }) })
        .then(() => {
          this.$message.success('已更新')
          this.reload()
        })
        .catch(() => {
          this.$message.error('更新失败')
        })
    },
    resetPassword(row) {
      api('/admin/users/' + row.id, { method: 'PATCH', body: JSON.stringify({ resetPassword: true }) })
        .then(() => {
          this.$message.success('已重置为 123456')
        })
        .catch(() => {
          this.$message.error('重置失败')
        })
    },
    deleteUser(row) {
      api('/admin/users/' + row.id, { method: 'DELETE' })
        .then(() => {
          this.$message.success('已删除')
          this.reload()
        })
        .catch(() => {
          this.$message.error('删除失败')
        })
    },
    toDetail(id) {
      this.$router.push('/detail/' + id)
    },
    deletePost(id) {
      api('/posts/' + id, { method: 'DELETE' })
        .then(() => {
          this.posts = this.posts.filter(p => p.id !== id)
          this.$message.success('已删除')
        })
        .catch(() => {
          this.$message.error('删除失败')
        })
    },
    openEdit(row) {
      this.editForm = { id: row.id, title: row.title, type: row.type, desc: row.desc, contact: row.contact || '' }
      this.editVisible = true
    },
    saveEdit() {
      const title = (this.editForm.title || '').trim()
      const type = (this.editForm.type || '').trim()
      const desc = (this.editForm.desc || '').trim()
      if (!title || !type || !desc) return this.$message.error('标题/类型/描述不能为空')
      api('/posts/' + this.editForm.id, { method: 'PUT', body: JSON.stringify({ title, type, desc, contact: this.editForm.contact }) })
        .then(() => {
          this.editVisible = false
          this.$message.success('已保存')
          this.reload()
        })
        .catch(() => {
          this.$message.error('保存失败')
        })
    }
  }
}
</script>
