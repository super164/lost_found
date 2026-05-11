<template>
  <div id="app">
    <Nav />
    <router-view />
    <Footer />
  </div>
</template>

<script>
import Nav from './components/Nav.vue'
import Footer from './components/Footer.vue'
import { api, logout, setAuth } from './api'
export default {
  name: 'App',
  components: { Nav, Footer },
  created() {
    this._tick = null
    this.validateAuth()
    this._tick = window.setInterval(() => this.validateAuth(), 10000)
  },
  beforeUnmount() {
    if (this._tick) window.clearInterval(this._tick)
  },
  methods: {
    validateAuth() {
      const token = localStorage.getItem('token') || ''
      const loggedIn = token && localStorage.getItem('loggedIn') === 'true'
      if (!loggedIn) return
      api('/auth/me')
        .then((u) => {
          setAuth(token, u)
        })
        .catch(() => {
          logout()
        })
    }
  }
}
</script>

<style>
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  color: #2c3e50;
}
@media (max-width: 768px) {
  #app {
    font-size: 15px;
  }
}
</style>
