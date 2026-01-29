<template>
  <div class="container py-4">
    <h1>Profile</h1>
    <p class="lead">Username: {{ username }}</p>
    <button class="btn btn-outline-danger" @click="logout">Logout</button>
  </div>
</template>

<script>
export default {
  data() {
    return {
      username: localStorage.getItem('username') || ''
    }
  },
  methods: {
    logout() {
      localStorage.removeItem('authToken')
      localStorage.removeItem('username')
      this.$router.push('/login')
    }
  }
}
</script>

<style scoped>
</style>
