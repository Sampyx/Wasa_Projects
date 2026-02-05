<script>
import axios from '../services/axios.js';

export default {
    data() {
        return {
            username: '',
            photoURL: '',
            showPhotoInput: false,
            errormsg: null,
            loading: false,
        }
    },
    methods: {
        async login() {
            this.loading = true;
            this.errormsg = null;
            try {
                const response = await axios.post('/login', {
                    username: this.username,
                    photo_url: this.photoURL || null,
                });
                sessionStorage.setItem('authToken', response.data.token)
                sessionStorage.setItem('username', this.username);
                sessionStorage.setItem('photoURL', this.photoURL || '');
                this.$router.push('/home');
            } catch (e) {
                console.error('Login failed', e)
                if (e.response) {
                    const data = e.response.data
                    if (typeof data === 'string') {
                        try {
                            const parsed = JSON.parse(data)
                            this.errormsg = parsed.error || parsed.message || data
                        } catch (parseErr) {
                            this.errormsg = data
                        }
                    } else if (typeof data === 'object' && data !== null) {
                        this.errormsg = data.error || data.message || JSON.stringify(data)
                    } else {
                        this.errormsg = e.response.statusText || 'Login failed'
                    }
                } else {
                    this.errormsg = e.message || 'Network error'
                }
            } finally {
                this.loading = false;
            }
        },
        togglePhotoInput() {
            this.showPhotoInput = !this.showPhotoInput;
            if (this.showPhotoInput) {
                this.$nextTick(() => {
                    if (this.$refs.photoInput) this.$refs.photoInput.focus();
                });
            } else {
                this.photoURL = '';
            }
        }
    }
} 
</script>

<template>
  <div class="d-flex justify-content-center align-items-center vh-100 bg-light">
    <div class="card p-4 shadow-sm" style="max-width: 400px; width: 100%;">
      <h1 class="text-center mb-2">WASAText </h1>
      <p class="text-muted text-center mb-3">Please log in to continue.</p>
      <div v-if="errormsg" class="alert alert-danger">{{ errormsg }}</div>
			
      <form @submit.prevent="login">
        <div class="mb-3">
          <label for="username" class="form-label">Username</label>
          <input 
            id="username" 
            v-model="username" 
            type="text" 
            class="form-control" 
            placeholder="Enter your username" 
            required
          >
        </div>
        <div v-if="showPhotoInput" class="mb-3">
          <label for="photoURL" class="form-label">Photo URL</label>
          <input 
            id="photoURL" 
            ref="photoInput" 
            v-model="photoURL"
            type="text" 
            class="form-control" 
            placeholder="Enter your photo URL (optional)" 
          >
        </div>
        <div class="mb-2">
          <button type="button" class="btn btn-link p-0" @click="togglePhotoInput">
            {{ showPhotoInput ? 'Log in' : 'Sign up' }}
          </button>
        </div>
        <button type="submit" class="btn btn-primary w-100" :disabled="loading">
          {{ loading ? 'Logging in...' : 'Login' }}
        </button>
      </form>
    </div>
  </div>
</template>

<style scoped>
</style>