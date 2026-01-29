<script>
import axios from '../services/axios.js';
import ErrorMsg from '../components/ErrorMsg.vue';
import LoadingSpinner from '../components/LoadingSpinner.vue';
export default {
	data: function() {
		return {
			loading: false,
			errormsg: null,
			conversations: [],
			selectedConversation: null,
			chatMessages: [],
			newMessage: '',
			myUsername: localStorage.getItem('username') || 'Guest',
		}
	},
	async mounted() {
		await this.getConversations();
	},
	methods: {
		async getConversations() {
			this.loading = true;
			try {
				const response = await axios.get('/chats');
				this.conversations = response.data;
			} catch (e) {
				this.errormsg = e.response ? (e.response.data.message || JSON.stringify(e.response.data)) : e.message;
			} finally {
				this.loading = false;
			}
		},
		async selectConversation(conv) {
			this.selectedConversation = conv;
			await this.getConversation(conv.id);
		},
		async getConversation(conversationId) {
			try {
				const response = await axios.get(`/chats/${conversationId}/messages`);
				this.chatMessages = response.data;
			} catch (e) {
				this.errormsg = e.response ? e.response.data.message : e.message;
			}
		},
		async sendMessage() {
			if (!this.newMessage.trim()) return;
			
			try {
				const message = { content: this.newMessage, content_type: 'text' };
				await axios.post(`/chats/${this.selectedConversation.id}/messages`, message);
				this.newMessage = '';
				await this.getConversation(this.selectedConversation.id);

			} catch (e) {
				this.errormsg = e.response ? e.response.data.message : e.message;
			} 
		},
		formatDate(dateStr) {
			if (!dateStr) return '';
			return new Date(dateStr).toLocaleString([], { hour: '2-digit', minute: '2-digit' });

		},
		logout() {
			localStorage.removeItem('authToken');
			localStorage.removeItem('username');
			this.$router.push('/login');
		}
	}
}
</script>
<template>
	<div class="container-fluid vh-100 d-flex flex-column p-0">
		<header class="bg-primary text-white p-3 d-flex justify-content-between align-items-center">
			<h4 class="m-0">WASAText</h4>
			<div class="d-flex align-items-center gap-3">
				<span>Hello, <strong>{{ myUsername }}</strong></span>
				<button @click="logout" class="btn btn-sm btn-light">Logout</button>
			</div>
		</header>

		<div class="flex-grow-1 d-flex overflow-hidden">
			<aside class="col-md-4 col-lg-3 border-end bg-white d-flex flex-column">
				<div class="p-3 border-bottom">
					<h5 class="m-0">Chats</h5>
				</div>
				<div class="overflow-auto flex-grow-1">
					<div v-if="loading" class="text-center p-3">
						<LoadingSpinner />
					</div>
					<div 
						v-else 
						v-for="conv in conversations" 
						:key="conv.id"
						class="p-3 border-bottom list-group-item-action cursor-pointer"
						:class="{ 'bg-light': selectedConversation && selectedConversation.id === conv.id }"
						@click="selectConversation(conv)"
					>
						<div class="d-flex justify-content-between">
							<strong class="text-truncate">{{ conv.name || conv.other_user }}</strong>
							<small class="text-muted">{{ formatDate(conv.last_message_timestamp) }}</small>
						</div>
						<div class="text-truncate text-muted small">
							{{ conv.last_message_preview || 'No messages yet' }}
						</div>
					</div>
				</div>
			</aside>

			<main class="col-md-8 col-lg-9 d-flex flex-column bg-light">
				<div v-if="!selectedConversation" class="d-flex flex-grow-1 justify-content-center align-items-center text-muted">
					<p>Select a conversation to start chatting</p>
				</div>

				<div v-else class="d-flex flex-column h-100">
					<div class="p-3 bg-white border-bottom shadow-sm">
						<strong>{{ selectedConversation.name || selectedConversation.other_user }}</strong>
					</div>

					<div class="flex-grow-1 overflow-auto p-3 d-flex flex-column gap-2">
						<div 
							v-for="msg in chatMessages" 
							:key="msg.id" 
							class="d-flex flex-column"
							:class="msg.sender_name === myUsername ? 'align-items-end' : 'align-items-start'"
						>
							<div 
								class="p-2 rounded"
								:class="msg.sender_name === myUsername ? 'bg-primary text-white' : 'bg-white border'"
								style="max-width: 75%;"
							>
								<div>{{ msg.text }}</div>
							</div>
							<small class="text-muted" style="font-size: 0.75rem;">
								{{ formatDate(msg.timestamp) }}
							</small>
						</div>
					</div>

					<div class="p-3 bg-white border-top">
						<form @submit.prevent="sendMessage" class="d-flex gap-2">
							<input 
								v-model="newMessage" 
								type="text" 
								class="form-control" 
								placeholder="Type a message..."
							>
							<button type="submit" class="btn btn-primary">Send</button>
						</form>
					</div>
				</div>
			</main>
		</div>
	</div>
</template>

<style scoped>
.cursor-pointer {
	cursor: pointer;
}
.cursor-pointer:hover {
	background-color: #f8f9fa;
}
</style>