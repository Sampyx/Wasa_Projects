<script>
import axios from '../services/axios.js';
import LoadingSpinner from '../components/LoadingSpinner.vue';
import ProfileView from './ProfileView.vue';
export default {
	data: function() {
		return {
			loading: false,
			errormsg: null,
			conversations: [],
			selectedConversation: null,
			chatMessages: [],
			newMessage: '',			
			imageData: null,
			imageName: '',
			sending: false,			
			myUsername: localStorage.getItem('username') ,
			userdId: localStorage.getItem('authToken')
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
			await this.getConversation(conv.Chat_Id);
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
			if (!this.newMessage.trim() && !this.imageData) return;
			if (!this.selectedConversation) return;
			this.sending = true;
			try {
				let message;
				if (this.imageData) {
					message = { content: this.imageData, content_type: 'image' };
				} else {
					message = { content: this.newMessage, content_type: 'text' };
				}
				await axios.post(`/chats/${this.selectedConversation.Chat_Id}/messages`, message);
				this.newMessage = '';
				this.imageData = null;
				this.imageName = '';
				await this.getConversation(this.selectedConversation.Chat_Id);
			} catch (e) {
				this.errormsg = e.response ? (e.response.data.message || JSON.stringify(e.response.data)) : e.message;
			} finally {
				this.sending = false;
			}
		},
		onImageSelected(e) {
			const file = e.target.files && e.target.files[0];
			if (!file) return;
			this.imageName = file.name;
			const reader = new FileReader();
			reader.onload = (ev) => { this.imageData = ev.target.result; };
			reader.readAsDataURL(file);
		},
		removeImage() {
			this.imageData = null;
			this.imageName = '';
		},
		formatDate(dateStr) {
			if (!dateStr) return '';
			return new Date(dateStr).toLocaleString([], { hour: '2-digit', minute: '2-digit' });

		},
		logout() {
			localStorage.removeItem('authToken');
			localStorage.removeItem('username');
			this.$router.push('/login');
		},
		ProfileView() {
			this.$router.push('/profile');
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
				<button @click="ProfileView" class="btn btn-sm btn-light">Profile</button>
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
						:key="conv.Chat_Id"
						class="p-3 border-bottom list-group-item-action cursor-pointer"
						:class="{ 'bg-light': selectedConversation && selectedConversation.Chat_Id === conv.Chat_Id }"
						@click="selectConversation(conv)"
					>
					<div class="d-flex align-items-center justify-content-between">
						<div class="d-flex align-items-center flex-grow-1">
							<div class="me-3">
								<img v-if="conv.Photo_url" :src="conv.Photo_url" class="rounded-circle conv-avatar" :alt="conv.Chat_Name" />
								<div v-else class="conv-avatar conv-avatar-placeholder">{{conv.Chat_Name}}</div>
							</div>
							<div v-if='conv.Chat_Type === "group"' class="flex-grow-1">
								<div strong class="text-truncate d-block">{{ conv.Chat_Name }}</div strong>  
								<div v-if= "conv.ContentType === 'text'" class="text-truncate text-muted small">{{conv.Sender}}:{{conv.LastMessage }}</div>
								<div v-else-if="conv.ContentType === 'image'" class="text-truncate text-muted small">{{conv.Sender}}: 📷 Image</div>
								<div v-else class="text-truncate text-muted small">	No messages yet</div>
							</div>
							<div v-else class="flex-grow-1">
								<strong class="text-truncate d-block">{{ conv.Chat_Name }}</strong>
								<div v-if= "conv.ContentType === 'text'" class="text-truncate text-muted small">{{ conv.LastMessage }}</div>
								<div v-else-if="conv.ContentType === 'image'" class="text-truncate text-muted small">📷 Image</div>
								<div v-else class="text-truncate text-muted small">	No messages yet</div>
							</div>
						</div>
						<small class="text-muted ms-2">{{ formatDate(conv.LastSentAt) }}</small>
						</div>
					</div>
					<div v-if="!loading && (!conversations || conversations.length === 0)" class="text-center p-3 text-muted">
						No conversations yet
						<div v-if="errormsg" class="text-danger small mt-2">{{ errormsg }}</div>
					</div>
				</div>
			</aside>

			<main class="col-md-8 col-lg-9 d-flex flex-column bg-light">
				<div v-if="!selectedConversation" class="d-flex flex-grow-1 justify-content-center align-items-center text-muted">
					<p>Select a conversation to start chatting</p>
				</div>

				<div v-else class="d-flex flex-column h-100">
					<div class="p-3 bg-white border-bottom shadow-sm">
						<strong>{{ selectedConversation.Chat_Name}}</strong>
					</div>

					<div class="flex-grow-1 overflow-auto p-3 d-flex flex-column gap-2">
						<div 
							v-for="msg in chatMessages" 
							:key="msg.Message_Id" 
							class="d-flex flex-column" 
							:class="msg.Sender === myUsername || msg.Sender === userdId ? 'align-items-end' : 'align-items-start'"
						>
							<div 
								class="p-2 rounded"
								:class="msg.Sender === myUsername || msg.Sender === userId ? 'bg-primary text-white' : 'bg-white border'"
								style="max-width: 75%;"
							>
								<div v-if="msg.Content_Type === 'text'">{{ msg.Content }}</div>
								<div v-else-if="msg.Content_Type === 'image'">
									<img :src="msg.Content" class="message-image rounded" :alt="'Image from ' + msg.Sender" />	</div>
							</div>
							<small class="text-muted" style="font-size: 0.75rem;">
								{{ formatDate(msg.Sent_At) }}
							</small>
						</div>
					</div>

					<div class="p-3 bg-white border-top">
					<form @submit.prevent="sendMessage" class="d-flex gap-2 align-items-center">
						<input 
							v-model="newMessage" 
							type="text" 
							class="form-control" 
							placeholder="Type a message..."
							:disabled="sending"
						>
						<input type="file" accept="image/*" @change="onImageSelected" class="form-control form-control-file ms-2" style="max-width:140px;">
						<button type="button" v-if="imageData" class="btn btn-outline-secondary ms-2" @click="removeImage">Remove Image</button>
						<button type="submit" class="btn btn-primary ms-2" :disabled="sending || (!newMessage.trim() && !imageData)">
							{{ sending ? 'Sending...' : 'Send' }}
						</button>
					</form>
					<div v-if="imageData" class="mt-2">
						<img :src="imageData" class="message-image rounded" :alt="imageName">
					</div>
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
.conv-avatar {
	width: 44px;
	height: 44px;
	object-fit: cover;
	border-radius: 50%;
}
.conv-avatar-placeholder {
	width: 44px;
	height: 44px;
	border-radius: 50%;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	background: #6c757d;
	color: #fff;
	font-weight: 600;
}
</style>