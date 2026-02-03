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
			myUsername: localStorage.getItem('username'),
			myUserId: localStorage.getItem('authToken'),
			// search / group UI
			searchQuery: '',
			searching: false,
			searchResults: [],
			showGroupModal: false,
			selectedForGroup: [],
			searchTimer: null,
			searchDebounceMs: 350,
			groupName: '',
			groupPhoto: '',
			groupPhotoFile: null,
			searchError: null,
			groupSearchQuery: '',
			groupSearching: false,
			groupSearchResults: [],
			groupSearchTimer: null,
			createGroupError: null,
			createGroupSuccess: null,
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
		openGroupModal() {
			this.showGroupModal = true;
			this.selectedForGroup = [];
			this.groupName = '';
			this.groupPhoto = '';
			this.groupSearchQuery = '';
			this.groupSearchResults = [];
			this.createGroupError = null;
		},
		closeGroupModal() {
			this.showGroupModal = false;
			if (this.groupSearchTimer) {
				clearTimeout(this.groupSearchTimer);
				this.groupSearchTimer = null;
			}
		},
		async doSearch() {
			if (!this.searchQuery || this.searchQuery.trim().length < 1) return;
			this.searching = true;
			this.searchError = null;
			try {
				const resp = await axios.get(`/search/users?query=${encodeURIComponent(this.searchQuery.trim())}`);
				this.searchResults = resp.data || [];
			} catch (e) {
				console.error('Search users failed', e);
				this.searchError = e.response ? (e.response.data || e.response.statusText) : e.message;
			} finally {
				this.searching = false;
			}
		},
		async doGroupSearch() {
			if (!this.groupSearchQuery || this.groupSearchQuery.trim().length < 1) return;
			this.groupSearching = true;
			try {
				const resp = await axios.get(`/search/users?query=${encodeURIComponent(this.groupSearchQuery.trim())}`);
				this.groupSearchResults = resp.data || [];
			} catch (e) {
				console.error('Group search failed', e);
			} finally {
				this.groupSearching = false;
			}
		},
		scheduleGroupSearch() {
			if (!this.groupSearchQuery || this.groupSearchQuery.trim().length === 0) {
				this.groupSearchResults = [];
				if (this.groupSearchTimer) {
					clearTimeout(this.groupSearchTimer);
					this.groupSearchTimer = null;
				}
			} else {
				if (this.groupSearchTimer) {
					clearTimeout(this.groupSearchTimer);
				}
				this.groupSearchTimer = setTimeout(() => {
					this.doGroupSearch();
					this.groupSearchTimer = null;
				}, this.searchDebounceMs);
			}
		},
		// Debounced auto-search: call this on input
		scheduleSearch() {
			// if cleared, reset results
			if (!this.searchQuery || this.searchQuery.trim().length === 0) {
				this.searchResults = [];
				this.cancelScheduledSearch();
			} else {
				this.cancelScheduledSearch();
				this.searchTimer = setTimeout(() => {
					this.doSearch();
					this.searchTimer = null;
				}, this.searchDebounceMs);
			}
		},
		cancelScheduledSearch() {
			if (this.searchTimer) {
				clearTimeout(this.searchTimer);
				this.searchTimer = null;
			}
		},
		async startPrivateChat(userId) {
			try {
				const resp = await axios.post('/chats', { user_id: userId });
				await this.getConversations();
				const newChat = resp.data;
				this.selectedConversation = newChat;
				this.searchQuery = '';
				this.searchResults = [];
				await this.getConversation(newChat.Chat_Id);
			} catch (e) {
				console.error('Start chat failed', e);
				this.searchError = e.response ? (e.response.data || e.response.statusText) : e.message;
			}
		},
		async createGroup() {
			this.createGroupError = null;
			this.createGroupSuccess = null;
			if (!this.groupName || this.groupName.trim().length < 1) {
				this.createGroupError = 'Group name is required';
				return;
			}
			if (this.selectedForGroup.length < 1) {
				this.createGroupError = 'Select at least one member';
				return;
			}
			try {
				const members = [Number(this.myUserId), ...this.selectedForGroup.map(id => Number(id))];
				const payload = { name: this.groupName.trim(), members: members, group_icon: this.groupPhoto };
				const resp = await axios.post('/groups', payload);
				this.createGroupSuccess = 'Group created';
				this.showGroupModal = false;
				await this.getConversations();
				const groupChat = resp.data;
				this.selectedConversation = groupChat;
				await this.getConversation(groupChat.Chat_Id );
			} catch (e) {
				console.error('Create group failed', e);
				this.createGroupError = e.response ? (e.response.data || e.response.statusText) : e.message;
			}
		},
		onGroupPhotoSelected(e) {
			const file = e.target.files && e.target.files[0];
			if (!file) return;
			this.groupPhotoFile = file.name;
			const reader = new FileReader();
			reader.onload = (ev) => { this.groupPhoto = ev.target.result; };
			reader.readAsDataURL(file);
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
				await this.getConversations();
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
        <button class="btn btn-sm btn-light" @click="logout">Logout</button>
        <button class="btn btn-sm btn-light" @click="ProfileView">Profile</button>
      </div>
    </header>

    <div class="flex-grow-1 d-flex overflow-hidden">
      <aside class="col-md-4 col-lg-3 border-end bg-white d-flex flex-column">
        <div class="p-3 border-bottom">
          <div class="d-flex justify-content-between align-items-center mb-2">
            <h5 class="m-0">Chats</h5>
            <button class="btn btn-sm btn-primary" @click="openGroupModal">New</button>
          </div>
          <div>
            <input v-model="searchQuery" type="search" class="form-control form-control-sm" placeholder="Search users" :disabled="searching" @input="scheduleSearch" @keyup.enter="doSearch">
          </div>
          <!-- Search Results - shown directly under search bar -->
          <div v-if="searchQuery.trim().length > 0" class="mt-2 border rounded bg-light" style="max-height: 300px; overflow-y: auto;">
            <div v-if="searching" class="text-center p-2"><small>Searching...</small></div>
            <div v-if="searchError" class="text-danger small p-2">{{ searchError }}</div>
            <ul v-if="!searching && searchResults.length > 0" class="list-group list-group-flush">
              <li v-for="u in searchResults" :key="u.User_Id" class="list-group-item d-flex align-items-center" style="font-size: 0.9rem;">
                <div class="me-2">
                  <img v-if="u.Photo_url" :src="u.Photo_url" class="rounded-circle" style="width:28px;height:28px;object-fit:cover;">
                  <div v-else class="rounded-circle bg-secondary text-white d-inline-flex align-items-center justify-content-center" style="width:28px;height:28px;font-size:0.7rem;">{{ u.Username.slice(0,2).toUpperCase() }}</div>
                </div>
                <div class="flex-grow-1">
                  <div>{{ u.Username }}</div>
                </div>
                <button class="btn btn-xs btn-sm btn-outline-primary" style="padding: 2px 8px; font-size: 0.75rem;" @click="startPrivateChat(u.User_Id)">Start</button>
              </li>
            </ul>
            <div v-if="!searching && searchResults.length === 0" class="text-center text-muted p-2" style="font-size: 0.85rem;">No users found</div>
          </div>
        </div>
        <div class="overflow-auto flex-grow-1">
          <div v-if="loading" class="text-center p-3">
            <LoadingSpinner />
          </div>
          <div 
            v-for="conv in conversations" 
            v-else 
            :key="conv.Chat_Id"
            class="p-3 border-bottom list-group-item-action cursor-pointer"
            :class="{ 'bg-light': selectedConversation && selectedConversation.Chat_Id === conv.Chat_Id }"
            @click="selectConversation(conv)"
          >
            <div class="d-flex align-items-center justify-content-between">
              <div class="d-flex align-items-center flex-grow-1">
                <div class="me-3">
                  <img v-if="conv.Photo_url" :src="conv.Photo_url" class="rounded-circle conv-avatar" :alt="conv.Chat_Name">
                  <div v-else class="conv-avatar conv-avatar-placeholder">{{ conv.Chat_Name }}</div>
                </div>
                <div v-if="conv.Chat_Type === &quot;group&quot;" class="flex-grow-1">
                  <div strong class="text-truncate d-block">{{ conv.Chat_Name }}</div strong>  
                  <div v-if="conv.ContentType === 'text'" class="text-truncate text-muted small">{{ conv.Sender }}:{{ conv.LastMessage }}</div>
                  <div v-else-if="conv.ContentType === 'image'" class="text-truncate text-muted small">{{ conv.Sender }}: 📷 Image</div>
                  <div v-else class="text-truncate text-muted small">	No messages yet</div>
                </div>
                <div v-else class="flex-grow-1">
                  <strong class="text-truncate d-block">{{ conv.Chat_Name }}</strong>
                  <div v-if="conv.ContentType === 'text'" class="text-truncate text-muted small">{{ conv.LastMessage }}</div>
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
            <strong>{{ selectedConversation.Chat_Name }}</strong>
          </div>

          <div class="flex-grow-1 overflow-auto p-3 d-flex flex-column gap-2">
            <div 
              v-for="msg in chatMessages" 
              :key="msg.Message_Id" 
              class="d-flex flex-column" 
              :class="msg.Sender === myUsername || msg.Sender === myUserId ? 'align-items-end' : 'align-items-start'"
            >
              <div 
                class="p-2 rounded"
                :class="msg.Sender === myUsername || msg.Sender === myUserId ? 'bg-primary text-white' : 'bg-white border'"
                style="max-width: 75%;"
              >
                <div v-if="msg.Content_Type === 'text'">{{ msg.Content }}</div>
                <div v-else-if="msg.Content_Type === 'image'">
                  <img :src="msg.Content" class="message-image rounded" :alt="'Image from ' + msg.Sender">
                </div>
              </div>
              <small class="text-muted" style="font-size: 0.75rem;">
                {{ formatDate(msg.Sent_At) }}
              </small>
            </div>
          </div>

          <div class="p-3 bg-white border-top">
            <form class="d-flex gap-2 align-items-center" @submit.prevent="sendMessage">
              <input 
                v-model="newMessage" 
                type="text" 
                class="form-control" 
                placeholder="Type a message..."
                :disabled="sending"
              >
              <input type="file" accept="image/*" class="form-control form-control-file ms-2" style="max-width:140px;" @change="onImageSelected">
              <button v-if="imageData" type="button" class="btn btn-outline-secondary ms-2" @click="removeImage">Remove Image</button>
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

    <!-- New Group Modal -->
    <div v-if="showGroupModal" class="modal-backdrop" @click.self="closeGroupModal">
      <div class="modal-dialog modal-search p-3" style="max-width: 520px;">
        <h5 class="mb-3">New Group</h5>
				
        <!-- Group Name -->
        <div class="mb-3">
          <label class="form-label small">Group Name</label>
          <input v-model="groupName" type="text" class="form-control form-control-sm" placeholder="Enter group name">
        </div>
				
        <!-- Group Photo -->
        <div class="mb-3">
          <label class="form-label small">Group Photo</label>
          <input type="file" accept="image/*" class="form-control form-control-sm" @change="onGroupPhotoSelected">
          <div v-if="groupPhoto" class="mt-2">
            <img :src="groupPhoto" class="rounded" style="max-width: 100px; max-height: 100px; object-fit: cover;" :alt="groupPhotoFile">
          </div>
        </div>
				
        <!-- Search Users to Add -->
        <div class="mb-3">
          <label class="form-label small">Add Members</label>
          <input v-model="groupSearchQuery" type="text" class="form-control form-control-sm" placeholder="Search for users" @input="scheduleGroupSearch" @keyup.enter="doGroupSearch">
        </div>
				
        <!-- Group Search Results -->
        <div v-if="groupSearchQuery.trim().length > 0" class="mb-3 border rounded bg-light" style="max-height: 250px; overflow-y: auto;">
          <div v-if="groupSearching" class="text-center p-2"><small>Searching...</small></div>
          <ul v-if="!groupSearching && groupSearchResults.length > 0" class="list-group list-group-flush">
            <li v-for="u in groupSearchResults" :key="u.User_Id" class="list-group-item d-flex align-items-center">
              <div class="me-2">
                <img v-if="u.Photo_url" :src="u.Photo_url" class="rounded-circle" style="width:28px;height:28px;object-fit:cover;">
                <div v-else class="rounded-circle bg-secondary text-white d-inline-flex align-items-center justify-content-center" style="width:28px;height:28px;font-size:0.7rem;">{{ u.Username.slice(0,2).toUpperCase() }}</div>
              </div>
              <div class="flex-grow-1">
                <div>{{ u.Username }}</div>
              </div>
              <input v-model="selectedForGroup" type="checkbox" :value="u.User_Id" class="form-check-input">
            </li>
          </ul>
          <div v-if="!groupSearching && groupSearchResults.length === 0" class="text-center text-muted p-2" style="font-size: 0.85rem;">No users found</div>
        </div>
				
        <!-- Selected Members -->
        <div v-if="selectedForGroup.length > 0" class="mb-3">
          <small class="text-muted">Selected members: <strong>{{ selectedForGroup.length }}</strong></small>
        </div>
				
        <!-- Error Message -->
        <div v-if="createGroupError" class="alert alert-danger alert-sm mb-3" role="alert">
          {{ createGroupError }}
        </div>
				
        <!-- Buttons -->
        <div class="d-flex justify-content-end gap-2">
          <button class="btn btn-sm btn-secondary" @click="closeGroupModal">Close</button>
          <button class="btn btn-sm btn-primary" :disabled="!groupName.trim() || selectedForGroup.length < 1" @click="createGroup">Create Group</button>
        </div>
      </div>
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
.message-image {
	max-width: 60%;
	height: auto;
	border-radius: 8px;
}
.msg-status {
	font-size: 0.9rem;
}

.modal-backdrop {
	position: fixed;
	top: 0;
	left: 0;
	right: 0;
	bottom: 0;
	background: rgba(0,0,0,0.35);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 2000;
	pointer-events: auto;
}
.modal-search {
	background: #fff;
	border-radius: 6px;
	max-width: 520px;
	width: 100%;
	pointer-events: auto;
}

</style>