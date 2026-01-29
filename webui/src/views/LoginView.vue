<script>
import axios from '../services/axios.js';

export default {
    data() {
        return {
            username: '',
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
                });
                localStorage.setItem('authToken', response.data.token)
                localStorage.setItem('username', this.username)
                this.$router.push('/home');
            } catch (e) {
                this.errormsg = e.response ? e.response.data.message : e.message
            } finally {
                this.loading = false;
            }
        }
    }
}
</script>

<template>
	<div class="d-flex justify-content-center align-items-center vh-100 bg-light">
		<div class="card p-4 shadow-sm" style="max-width: 400px; width: 100%;">
			<h2 class="text-center mb-2">WASAText Login</h2>
			<p class="text-muted text-center mb-3">Please sign in to continue.</p>
			<div v-if="errormsg" class="alert alert-danger">{{ errormsg }}</div>
			
			<form @submit.prevent="login">
				<div class="mb-3">
					<label for="username" class="form-label">Username</label>
					<input 
						type="text" 
						id="username" 
						class="form-control" 
						v-model="username" 
						placeholder="Enter your username" 
						required
					>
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