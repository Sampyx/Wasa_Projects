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
			myUsername: sessionStorage.getItem('username'),
			myUserId: sessionStorage.getItem('authToken'),
		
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
			
			showGroupSettings: false,
			groupEditName: '',
			groupEditPhoto: '',
			groupEditPhotoFile: null,
			groupMembers: [],
			groupMembersLoading: false,
			groupMembersError: null,
			groupMemberSearchQuery: '',
			groupMemberSearching: false,
			groupMemberSearchResults: [],
			groupMemberSearchTimer: null,
			groupSettingsError: null,
			groupSettingsSuccess: null,
		
			reactionPickerFor: null,
			reactionOptions: ['👍','❤️','😂','😮','😢','🎉','🔥','👏'],
		
			replyTo: null,
			// membership flag — true when current user is part of the selected chat
			isMemberInSelectedChat: true,
			hoverMessageId: null,
			showForwardModal: false,
			forwardMessage: null,
			forwardSearchQuery: '',
			forwardSearching: false,
			forwardSearchResults: [],
			forwardSearchTimer: null,
			forwardError: null,
			forwardSuccess: null,
			
			pollTimer: null,
			pollIntervalMs: 6000,
		}
	},
	async mounted() {
		await this.getConversations();
		this.startPolling();
	},
	beforeUnmount() {
		this.stopPolling();
	},
	methods: {
		startPolling() {
			this.stopPolling();
			this.pollTimer = setInterval(() => {
				this.getConversations(true);
				this.refreshActiveChat();
			}, this.pollIntervalMs);
		},
		stopPolling() {
			if (this.pollTimer) {
				clearInterval(this.pollTimer);
				this.pollTimer = null;
			}
		},
		async refreshActiveChat() {
			if (!this.selectedConversation) return;
			await this.getConversation(this.selectedConversation.Chat_Id);
			// Also refresh membership for active group so UI updates if user is kicked
			if (this.selectedConversation && this.selectedConversation.Chat_Type === 'group') {
				await this.loadGroupMembers();
				this.isMemberInSelectedChat = (this.groupMembers || []).some(m => Number(m.User_Id) === Number(this.myUserId));
			}
		},
		
		scrollChatToBottom() {
			const el = this.$refs.messagesContainer;
			if (!el) return;
			try {
				el.scrollTop = el.scrollHeight;
			} catch (e) {
				
			}
		},
		async getConversations(silent = false) {
			if (!silent) {
				this.loading = true;
			}
			try {
				const response = await axios.get('/chats');
				this.conversations = response.data;
				
			} catch (e) {
				this.errormsg = e.response ? (e.response.data.message || JSON.stringify(e.response.data)) : e.message;
			} finally {
				if (!silent) {
					this.loading = false;
				}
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
		
		scheduleSearch() {
		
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
		async markMessagesAsRead() {
			if (!this.selectedConversation) return;
			try {
				await axios.patch(`/chats/${this.selectedConversation.Chat_Id}/messages/read`);
				await this.getConversations();
			} catch (e) {
				console.error('Mark messages as read failed', e);
			}
		},
		async startPrivateChat(userId) {
			try {
				const resp = await axios.post('/chats', { user_id: userId });
				await this.getConversations();
				const newChat = resp.data;
				this.searchQuery = '';
				this.searchResults = [];
			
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
			this.showGroupSettings = false;
			await this.getConversation(conv.Chat_Id);
		},
		async getConversation(conversationId) {
			try {
				const response = await axios.get(`/chats/${conversationId}/messages`);
				this.chatMessages = response.data;
				this.reactionPickerFor = null;
				await this.markMessagesAsRead();
				// Refresh membership for groups so UI is correct when user is removed
				if (this.selectedConversation && this.selectedConversation.Chat_Type === 'group') {
					await this.loadGroupMembers();
					this.isMemberInSelectedChat = (this.groupMembers || []).some(m => Number(m.User_Id) === Number(this.myUserId));
				} else {
					this.isMemberInSelectedChat = true;
				}
				this.$nextTick(() => {
					this.scrollChatToBottom();
					setTimeout(() => this.scrollChatToBottom(), 120);
				});
			} catch (e) {
				this.errormsg = e.response ? e.response.data.message : e.message;
			}
		},
		async openGroupSettings() {
			if (!this.selectedConversation || this.selectedConversation.Chat_Type !== 'group') return;
			// ensure membership is fresh before opening
			await this.loadGroupMembers();
			this.isMemberInSelectedChat = (this.groupMembers || []).some(m => Number(m.User_Id) === Number(this.myUserId));
			if (!this.isMemberInSelectedChat) {
				alert('You are not a member of this group');
				return;
			}
			this.groupEditName = this.selectedConversation.Chat_Name || '';
			this.groupEditPhoto = this.selectedConversation.Photo_url || '';
			this.groupEditPhotoFile = null;
			this.groupMemberSearchQuery = '';
			this.groupMemberSearchResults = [];
			this.groupSettingsError = null;
			this.groupSettingsSuccess = null;
			this.showGroupSettings = true;
			await this.loadGroupMembers();
		},
		closeGroupSettings() {
			this.showGroupSettings = false;
			if (this.groupMemberSearchTimer) {
				clearTimeout(this.groupMemberSearchTimer);
				this.groupMemberSearchTimer = null;
			}
		},
		async loadGroupMembers() {
			if (!this.selectedConversation) return;
			this.groupMembersLoading = true;
			this.groupMembersError = null;
			try {
				const resp = await axios.get(`/groups/${this.selectedConversation.Chat_Id}/members?chat_id=${this.selectedConversation.Chat_Id}`);
				this.groupMembers = resp.data || [];
				// Update membership flag immediately
				this.isMemberInSelectedChat = (this.groupMembers || []).some(m => Number(m.User_Id) === Number(this.myUserId));
			} catch (e) {
				this.groupMembersError = e.response ? (e.response.data || e.response.statusText) : e.message;
				// If loading members fails, mark as non-member to prevent actions
				this.isMemberInSelectedChat = false;
			} finally {
				this.groupMembersLoading = false;
			}
		},
		onGroupEditPhotoSelected(e) {
			const file = e.target.files && e.target.files[0];
			if (!file) return;
			this.groupEditPhotoFile = file.name;
			const reader = new FileReader();
			reader.onload = (ev) => { this.groupEditPhoto = ev.target.result; };
			reader.readAsDataURL(file);
		},
		async saveGroupSettings() {
			if (!this.selectedConversation) return;
			this.groupSettingsError = null;
			this.groupSettingsSuccess = null;
			const chatId = this.selectedConversation.Chat_Id;
			try {
				if (this.groupEditName && this.groupEditName.trim() !== this.selectedConversation.Chat_Name) {
					await axios.put(`/groups/${chatId}/name?chat_id=${chatId}`, { group_name: this.groupEditName.trim() });
				}
				if (this.groupEditPhoto && this.groupEditPhoto !== this.selectedConversation.Photo_url) {
					await axios.put(`/groups/${chatId}/photo?chat_id=${chatId}`, { group_icon: this.groupEditPhoto });
				}
				this.groupSettingsSuccess = 'Group updated';
				await this.getConversations();
			} catch (e) {
				this.groupSettingsError = e.response ? (e.response.data || e.response.statusText) : e.message;
			}
		},
		scheduleGroupMemberSearch() {
			if (!this.groupMemberSearchQuery || this.groupMemberSearchQuery.trim().length === 0) {
				this.groupMemberSearchResults = [];
				if (this.groupMemberSearchTimer) {
					clearTimeout(this.groupMemberSearchTimer);
					this.groupMemberSearchTimer = null;
				}
			} else {
				if (this.groupMemberSearchTimer) {
					clearTimeout(this.groupMemberSearchTimer);
				}
				this.groupMemberSearchTimer = setTimeout(() => {
					this.doGroupMemberSearch();
					this.groupMemberSearchTimer = null;
				}, this.searchDebounceMs);
			}
		},
		async doGroupMemberSearch() {
			if (!this.groupMemberSearchQuery || this.groupMemberSearchQuery.trim().length < 1) return;
			this.groupMemberSearching = true;
			try {
				const resp = await axios.get(`/search/users?query=${encodeURIComponent(this.groupMemberSearchQuery.trim())}`);
				this.groupMemberSearchResults = resp.data || [];
			} catch (e) {
				console.error('Group member search failed', e);
			} finally {
				this.groupMemberSearching = false;
			}
		},
		async addGroupMember(userId) {
			if (!this.selectedConversation) return;
			this.groupSettingsError = null;
			try {
				await axios.put(`/groups/${this.selectedConversation.Chat_Id}/members?chat_id=${this.selectedConversation.Chat_Id}`, { user_id: userId });
				await this.loadGroupMembers();
			} catch (e) {
				this.groupSettingsError = e.response ? (e.response.data || e.response.statusText) : e.message;
			}
		},
		async removeGroupMember(userId) {
			if (!this.selectedConversation) return;
			this.groupSettingsError = null;
			try {
				await axios.delete(`/groups/${this.selectedConversation.Chat_Id}/members?chat_id=${this.selectedConversation.Chat_Id}&user_id=${userId}`);
				await this.loadGroupMembers();
			} catch (e) {
				this.groupSettingsError = e.response ? (e.response.data || e.response.statusText) : e.message;
			}
		},
		async sendMessage() {
				if (!this.isMemberInSelectedChat) { alert('You are not a member of this chat'); return; }
			if (!this.newMessage.trim() && !this.imageData) return;
			if (!this.selectedConversation) return;
			this.sending = true;
			try {
				let message;
				if (this.imageData) {
					// Support both image and text caption
					message = { content: this.newMessage || '', file_content: this.imageData, content_type: 'image' };
				} else {
					message = { content: this.newMessage, content_type: 'text' };
				}
				if (this.replyTo) {
					message.reply_to_message_id = this.replyTo.Message_Id;
				}
				await axios.post(`/chats/${this.selectedConversation.Chat_Id}/messages`, message);
				this.newMessage = '';
				this.imageData = null;
				this.imageName = '';
				this.replyTo = null;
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
		startReply(msg) {
			if (!this.isMemberInSelectedChat) { alert('You are not a member of this chat'); return; }
			this.replyTo = msg;
			this.$nextTick(() => {
				const input = this.$el.querySelector('input[type="text"]');
				if (input) input.focus();
			});
		},
		cancelReply() {
			this.replyTo = null;
		},
		formatDate(dateStr) {
			if (!dateStr) return '';
			return new Date(dateStr).toLocaleString([], { hour: '2-digit', minute: '2-digit' });

		},
		getReactionSummary(msg) {
			const reactions = msg.Reactions || [];
			const map = new Map();
			reactions.forEach((r) => {
				const key = r.Emoji;
				if (!map.has(key)) {
					map.set(key, { emoji: key, count: 0, users: [], myReactionId: null });
				}
				const entry = map.get(key);
				entry.count += 1;
				entry.users.push(r.Username);
				if (r.Username === this.myUsername) {
					entry.myReactionId = r.Reaction_Id;
				}
			});
			return Array.from(map.values());
		},
		getMyReaction(msg) {
			const reactions = msg.Reactions || [];
			return reactions.find((r) => r.Username === this.myUsername) || null;
		},
		async toggleReaction(msg, emoji) {
			if (!this.selectedConversation) return;
			if (!this.isMemberInSelectedChat) { alert('You are not a member of this chat'); return; }
			const myReaction = this.getMyReaction(msg);
			if (myReaction && myReaction.Emoji === emoji) {
				await this.removeReaction(msg, myReaction.Reaction_Id);
				return;
			}
			if (myReaction) {
				await this.removeReaction(msg, myReaction.Reaction_Id);
			}
			await this.addReaction(msg, emoji);
		},
		async addReaction(msg, emoji) {
			try {
				await axios.post(`/chats/${this.selectedConversation.Chat_Id}/messages/${msg.Message_Id}/reactions`, { emoji });
				await this.getConversation(this.selectedConversation.Chat_Id);
			} catch (e) {
				console.error('Add reaction failed', e);
			}
		},
		async removeReaction(msg, reactionId) {
			try {
				await axios.delete(`/chats/${this.selectedConversation.Chat_Id}/messages/${msg.Message_Id}/reactions?reactionId=${reactionId}`);
				await this.getConversation(this.selectedConversation.Chat_Id);
			} catch (e) {
				console.error('Remove reaction failed', e);
			}
		},
		// --- Forward / Delete message ---
		openForwardModal(msg) {
			this.forwardMessage = msg;
			this.showForwardModal = true;
			this.forwardSearchQuery = '';
			this.forwardSearchResults = [];
			this.forwardError = null;
			this.forwardSuccess = null;
		},
		closeForwardModal() {
			this.showForwardModal = false;
			if (this.forwardSearchTimer) {
				clearTimeout(this.forwardSearchTimer);
				this.forwardSearchTimer = null;
			}
		},
		scheduleForwardSearch() {
			if (!this.forwardSearchQuery || this.forwardSearchQuery.trim().length === 0) {
				this.forwardSearchResults = [];
				if (this.forwardSearchTimer) {
					clearTimeout(this.forwardSearchTimer);
					this.forwardSearchTimer = null;
				}
			} else {
				if (this.forwardSearchTimer) {
					clearTimeout(this.forwardSearchTimer);
				}
				this.forwardSearchTimer = setTimeout(() => {
					this.doForwardSearch();
					this.forwardSearchTimer = null;
				}, this.searchDebounceMs);
			}
		},
		async doForwardSearch() {
			if (!this.forwardSearchQuery || this.forwardSearchQuery.trim().length < 1) return;
			this.forwardSearching = true;
			try {
				const resp = await axios.get(`/search/users?query=${encodeURIComponent(this.forwardSearchQuery.trim())}`);
				this.forwardSearchResults = resp.data || [];
			} catch (e) {
				console.error('Forward search failed', e);
			} finally {
				this.forwardSearching = false;
			}
		},
		async forwardToUser(user) {
			if (!this.forwardMessage) return;
			this.forwardError = null;
			try {
				// create or fetch private chat
				const resp = await axios.post('/chats', { user_id: user.User_Id });
				const destChat = resp.data;
				await axios.post(`/chats/${this.forwardMessage.Chat_Id}/messages/${this.forwardMessage.Message_Id}/forward`, { destination_chat_id: destChat.Chat_Id });
				this.forwardSuccess = 'Message forwarded.';
				this.showForwardModal = false;
				await this.getConversations();
			} catch (e) {
				this.forwardError = e.response ? (e.response.data || e.response.statusText) : e.message;
			}
		},
		async forwardToChat(chatId) {
			if (!this.forwardMessage) return;
			this.forwardError = null;
			try {
				await axios.post(`/chats/${this.forwardMessage.Chat_Id}/messages/${this.forwardMessage.Message_Id}/forward`, { destination_chat_id: chatId });
				this.forwardSuccess = 'Message forwarded.';
				this.showForwardModal = false;
				await this.getConversations();
			} catch (e) {
				this.forwardError = e.response ? (e.response.data || e.response.statusText) : e.message;
			}
		},
		async deleteMessage(msg) {
			console.log('deleteMessage called', msg.Message_Id, msg.Chat_Id, 'msg.Sender', msg.Sender, 'myUsername', this.myUsername);
			try {
				await axios.delete(`/chats/${msg.Chat_Id}/messages/${msg.Message_Id}`);
				await this.getConversation(this.selectedConversation.Chat_Id);
				await this.getConversations();
			} catch (e) {
				console.error('Delete message failed', e);
				let errText = 'Delete failed.';
				if (e.response && e.response.data) {
					const data = e.response.data;
					if (typeof data === 'string') {
						try { const parsed = JSON.parse(data); errText = parsed.error || parsed.message || data } catch (_) { errText = data }
					} else if (typeof data === 'object' && data !== null) {
						errText = data.error || data.message || JSON.stringify(data)
					} else {
						errText = e.response.statusText || errText
					}
				} else {
					errText = e.message || errText
				}
				alert(errText);
			}
		},
		confirmDeleteFromPicker(msg) {
			console.log('confirmDeleteFromPicker called', msg.Message_Id, 'chat', msg.Chat_Id, 'msg.Sender', msg.Sender, 'myUsername', this.myUsername);
			this.reactionPickerFor = null;
			// Client-side guard: only allow deleting messages if you're the sender
			if (msg.Sender !== this.myUsername) {
				alert('You can only delete messages you sent.');
				return;
			}
			if (confirm('Delete this message?')) {
				this.deleteMessage(msg);
			}
		},
		logout() {
			sessionStorage.removeItem('authToken');
			sessionStorage.removeItem('username');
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
                <div v-if="conv.Chat_Type === 'group'" class="flex-grow-1">
                  <div class="text-truncate d-block"><strong>{{ conv.Chat_Name }}</strong></div>  
                  <div v-if="conv.ContentType === 'text'" class="text-truncate text-muted small">{{ conv.Sender }}: {{ (conv.LastMessage.length > 12 ? conv.LastMessage.slice(0, 12) + '...' : conv.LastMessage) }}</div>
                  <div v-else-if="conv.ContentType === 'image'" class="text-truncate text-muted small">
                      <span v-if="conv.LastMessage && conv.LastMessage.length > 0">{{ conv.Sender }}: 📷 {{ conv.LastMessage }}</span>
                      <span v-else>{{ conv.Sender }}: 📷 Image</span>
                  </div>
                  <div v-else class="text-truncate text-muted small">	No messages yet</div>
                </div>
                <div v-else class="flex-grow-1">
                  <strong class="text-truncate d-block">{{ conv.Chat_Name }}</strong>
                  <div v-if="conv.ContentType === 'text'" class="text-truncate text-muted small">{{ (conv.LastMessage.length > 12 ? conv.LastMessage.slice(0, 12) + '...' : conv.LastMessage) }}</div>
                  <div v-else-if="conv.ContentType === 'image'" class="text-truncate text-muted small">
                      <span v-if="conv.LastMessage && conv.LastMessage.length > 0">📷 {{ conv.LastMessage }}</span>
                      <span v-else>📷 Image</span>
                  </div>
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
				<div class="d-flex align-items-center justify-content-between">
					<div class="d-flex align-items-center gap-2">
						<div>
							<img v-if="selectedConversation.Photo_url" :src="selectedConversation.Photo_url" class="rounded-circle" style="width:36px;height:36px;object-fit:cover;">
							<div v-else class="rounded-circle bg-secondary text-white d-inline-flex align-items-center justify-content-center" style="width:36px;height:36px;font-weight:600">{{ selectedConversation.Chat_Name.slice(0,2).toUpperCase() }}</div>
						</div>
						<strong>{{ selectedConversation.Chat_Name }}</strong>
					</div>
					<button v-if="selectedConversation.Chat_Type === 'group' && isMemberInSelectedChat" class="btn btn-sm btn-outline-primary" @click="openGroupSettings">Group settings</button>
				</div>
          </div>

          <div ref="messagesContainer" class="messages-container flex-grow-1 overflow-auto p-3 d-flex flex-column gap-2">
            <div 
              v-for="msg in chatMessages" 
              :key="msg.Message_Id" 
              class="d-flex flex-column"
            >
              
              <div v-if="selectedConversation && selectedConversation.Chat_Type === 'group' && msg.Sender !== myUsername" class="d-flex align-items-start gap-2">
                <div class="me-2">
                  <img v-if="msg.Photo_url" :src="msg.Photo_url" class="rounded-circle" style="width:36px;height:36px;object-fit:cover;">
                  <div v-else class="rounded-circle bg-secondary text-white d-inline-flex align-items-center justify-content-center" style="width:36px;height:36px;font-size:0.7rem;">{{ msg.Sender.slice(0,2).toUpperCase() }}</div>
                </div>
                <div>
                  <div class="small text-muted mb-1">{{ msg.Sender }}</div>
                  <div class="p-2 rounded bg-white border message-bubble">
                    <div v-if="msg.Is_Forwarded" class="text-muted small fst-italic mb-1"><i class="bi bi-forward"></i> Forwarded</div>
                    <div v-if="msg.Reply_To_Message_Id" class="reply-snippet small mb-1 border-start ps-2">
                      <strong>{{ msg.Reply_To_Sender }}</strong>:
                      <span v-if="msg.Reply_To_Content_Type === 'text'">{{ (msg.Reply_To_Content && msg.Reply_To_Content.length > 40) ? msg.Reply_To_Content.slice(0,40) + '...' : msg.Reply_To_Content }}</span>
                      <span v-else>📷 Image</span>
                    </div>
                    <div v-if="msg.Content_Type === 'image'">
                        <img :src="msg.File_Content || msg.Content" class="message-image rounded mb-1" :alt="'Image from ' + msg.Sender">
                        <div v-if="msg.Content && msg.File_Content">{{ msg.Content }}</div>
                    </div>
                    <div v-else>{{ msg.Content }}</div>
                  </div>
                  <div v-if="msg.Content !== '🚫 This message was deleted'" class="d-flex align-items-center gap-2 mt-1 reaction-row">
                    <div class="d-flex align-items-center gap-2 me-2 message-actions">
                      <div class="position-relative">
                        <button v-if="isMemberInSelectedChat" class="btn btn-sm btn-light reaction-add" @click="reactionPickerFor = reactionPickerFor === msg.Message_Id ? null : msg.Message_Id">+</button>
                        <div v-if="reactionPickerFor === msg.Message_Id" class="reaction-picker">
                          <div class="d-flex flex-wrap gap-1 mb-2">
                            <button v-for="emoji in reactionOptions" :key="emoji" class="btn btn-sm" @click="isMemberInSelectedChat ? toggleReaction(msg, emoji) : null">{{ emoji }}</button>
                          </div>
                          <hr class="my-1" />
                          <button class="btn btn-sm btn-light w-100 text-start" @click.stop="reactionPickerFor = null; openForwardModal(msg)">Forward</button>
                          <button v-if="isMemberInSelectedChat" class="btn btn-sm btn-light w-100 text-start" @click.stop="reactionPickerFor = null; startReply(msg)">Reply</button>
                          <button v-if="msg.Sender === myUsername" class="btn btn-sm btn-light w-100 text-start text-danger mt-1" @click.stop="confirmDeleteFromPicker(msg)">Delete</button>
                        </div>
                      </div>
                    </div>
                    <div class="d-flex flex-wrap gap-1">
                      <button
                        v-for="reaction in getReactionSummary(msg)"
                        :key="reaction.emoji"
                        class="btn btn-sm reaction-chip"
                        :class="reaction.myReactionId ? 'reaction-chip-active' : 'reaction-chip-muted'"
                        :title="reaction.users.join(', ')"
                      >
                        <span @click.stop="toggleReaction(msg, reaction.emoji)" style="cursor:pointer">{{ reaction.emoji }}</span>
                        <span class="ms-1" @click.stop="showReactionUsers(msg, reaction.emoji)" style="cursor:pointer">{{ reaction.count }}</span>
                      </button>
                    </div>
                  </div>
                  <small class="text-muted d-flex align-items-center gap-2" style="font-size: 0.75rem;">
                    {{ formatDate(msg.Sent_At) }}
                  </small>
                </div>
              </div>

              <div v-else :class="msg.Sender === myUsername ? 'd-flex flex-column align-items-end' : 'd-flex flex-column align-items-start'">
                <div 
                  class="p-2 rounded message-bubble"
                  :class="msg.Sender === myUsername ? 'bg-primary text-white' : 'bg-white border'"
                >
                  <div v-if="msg.Is_Forwarded" class="small fst-italic mb-1" :class="msg.Sender === myUsername ? 'text-white-50' : 'text-muted'"><i class="bi bi-forward"></i> Forwarded</div>
                  <div v-if="msg.Reply_To_Message_Id" class="reply-snippet small mb-1 border-start ps-2" :class="msg.Sender === myUsername ? 'text-white-50' : 'text-muted'">
                    <strong>{{ msg.Reply_To_Sender }}</strong>:
                    <span v-if="msg.Reply_To_Content_Type === 'text'">{{ (msg.Reply_To_Content && msg.Reply_To_Content.length > 40) ? msg.Reply_To_Content.slice(0,40) + '...' : msg.Reply_To_Content }}</span>
                    <span v-else>📷 Image</span>
                  </div>
                  <div v-if="msg.Content_Type === 'image'">
                      <img :src="msg.File_Content || msg.Content" class="message-image rounded mb-1" :alt="'Image from ' + msg.Sender">
                      <div v-if="msg.Content && msg.File_Content">{{ msg.Content }}</div>
                  </div>
                  <div v-else>{{ msg.Content }}</div>
                </div>
                <div v-if="msg.Content !== '🚫 This message was deleted'" class="d-flex align-items-center gap-2 mt-1 reaction-row">
                  <div class="d-flex align-items-center gap-2 me-2 message-actions">
                    <div class="position-relative">
                      <button v-if="isMemberInSelectedChat" class="btn btn-sm btn-light reaction-add" @click="reactionPickerFor = reactionPickerFor === msg.Message_Id ? null : msg.Message_Id">+</button>
                      <div v-if="reactionPickerFor === msg.Message_Id" class="reaction-picker">
                        <div class="d-flex flex-wrap gap-1 mb-2">
                          <button v-for="emoji in reactionOptions" :key="emoji" class="btn btn-sm" @click="toggleReaction(msg, emoji)">{{ emoji }}</button>
                        </div>
                        <hr class="my-1" />
                        <button class="btn btn-sm btn-light w-100 text-start" @click.stop="reactionPickerFor = null; openForwardModal(msg)">Forward</button>
                        <button v-if="isMemberInSelectedChat" class="btn btn-sm btn-light w-100 text-start" @click.stop="reactionPickerFor = null; startReply(msg)">Reply</button>
                        <button v-if="msg.Sender === myUsername" class="btn btn-sm btn-light w-100 text-start text-danger mt-1" @click.stop="confirmDeleteFromPicker(msg)">Delete</button>
                      </div>
                    </div>
                  </div>
                  <div class="d-flex flex-wrap gap-1">
                    <button
                      v-for="reaction in getReactionSummary(msg)"
                      :key="reaction.emoji"
                      class="btn btn-sm reaction-chip"
                      :class="reaction.myReactionId ? 'reaction-chip-active' : 'reaction-chip-muted'"
                      :title="reaction.users.join(', ')"
                    >
                      <span @click.stop="toggleReaction(msg, reaction.emoji)" style="cursor:pointer">{{ reaction.emoji }}</span>
                      <span class="ms-1" @click.stop="showReactionUsers(msg, reaction.emoji)" style="cursor:pointer">{{ reaction.count }}</span>
                    </button>
                  </div>
                </div>
                <small class="text-muted d-flex align-items-center gap-2" style="font-size: 0.75rem;">
                  {{ formatDate(msg.Sent_At) }}
                  <span
                      v-if="msg.Sender === myUsername"
                      class="read-receipt"
                      :class="msg.Status === 'read' ? 'read-receipt-read' : 'read-receipt-sent'"
                  >
                      ✓✓
                  </span>
                </small>
              </div>
            </div>
          </div>

          <div class="p-3 bg-white border-top">
            <div v-if="replyTo" class="reply-preview border rounded p-2 mb-2 d-flex justify-content-between align-items-center">
              <div class="small text-truncate" style="max-width:80%;">
                <strong>{{ replyTo.Sender }}</strong>:
                <span v-if="replyTo.Content_Type === 'text'">{{ (replyTo.Content && replyTo.Content.length > 120) ? replyTo.Content.slice(0,120) + '...' : replyTo.Content }}</span>
                <span v-else>📷 Image</span>
              </div>
              <button type="button" class="btn btn-sm btn-outline-secondary ms-2" @click="cancelReply">x</button>
            </div>
            <div v-if="!isMemberInSelectedChat" class="alert alert-warning small mb-2">You are not a member of this chat — you cannot send messages or react.</div>
            <form class="d-flex gap-2 align-items-center" @submit.prevent="sendMessage">
              <input 
                v-model="newMessage" 
                type="text" 
                class="form-control" 
                :placeholder="isMemberInSelectedChat ? 'Type a message...' : 'You are not a member of this chat'"
                :disabled="sending || !isMemberInSelectedChat"
              >
              <input type="file" accept="image/*" class="form-control form-control-file ms-2" style="max-width:140px;" @change="onImageSelected" :disabled="!isMemberInSelectedChat">
              <button v-if="imageData" type="button" class="btn btn-outline-secondary ms-2" @click="removeImage" :disabled="!isMemberInSelectedChat">Remove Image</button>
              <button type="submit" class="btn btn-primary ms-2" :disabled="sending || (!newMessage.trim() && !imageData) || !isMemberInSelectedChat">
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

    <div v-if="showGroupModal" class="modal-backdrop" @click.self="closeGroupModal">
      <div class="modal-dialog modal-search p-3" style="max-width: 520px;">
        <h5 class="mb-3">New Group</h5>
		
        <div class="mb-3">
          <label class="form-label small">Group Name</label>
          <input v-model="groupName" type="text" class="form-control form-control-sm" placeholder="Enter group name">
        </div>
		
        <div class="mb-3">
          <label class="form-label small">Group Photo</label>
          <input type="file" accept="image/*" class="form-control form-control-sm" @change="onGroupPhotoSelected">
          <div v-if="groupPhoto" class="mt-2">
            <img :src="groupPhoto" class="rounded" style="max-width: 100px; max-height: 100px; object-fit: cover;" :alt="groupPhotoFile">
          </div>
        </div>
		
        <div class="mb-3">
          <label class="form-label small">Add Members</label>
          <input v-model="groupSearchQuery" type="text" class="form-control form-control-sm" placeholder="Search for users" @input="scheduleGroupSearch" @keyup.enter="doGroupSearch">
        </div>
		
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
				
        <div v-if="selectedForGroup.length > 0" class="mb-3">
          <small class="text-muted">Selected members: <strong>{{ selectedForGroup.length }}</strong></small>
        </div>
				
        <div v-if="createGroupError" class="alert alert-danger alert-sm mb-3" role="alert">
          {{ createGroupError }}
        </div>
		
        <div class="d-flex justify-content-end gap-2">
          <button class="btn btn-sm btn-secondary" @click="closeGroupModal">Close</button>
          <button class="btn btn-sm btn-primary" :disabled="!groupName.trim() || selectedForGroup.length < 1" @click="createGroup">Create Group</button>
        </div>
      </div>
    </div>

    <div v-if="showGroupSettings" class="modal-backdrop" @click.self="closeGroupSettings">
      <div class="modal-dialog modal-search p-3" style="max-width: 620px;">
        <h5 class="mb-3">Group Settings</h5>
        <div class="mb-3">
          <label class="form-label small">Group Name</label>
          <input v-model="groupEditName" type="text" class="form-control form-control-sm" placeholder="Group name">
        </div>
        <div class="mb-3">
          <label class="form-label small">Group Photo</label>
          <input type="file" accept="image/*" class="form-control form-control-sm" @change="onGroupEditPhotoSelected">
          <div v-if="groupEditPhoto" class="mt-2">
            <img :src="groupEditPhoto" class="rounded" style="max-width: 100px; max-height: 100px; object-fit: cover;" :alt="groupEditPhotoFile">
          </div>
        </div>
        <div class="d-flex justify-content-end gap-2 mb-3">
          <button class="btn btn-sm btn-outline-secondary" @click="closeGroupSettings">Close</button>
          <button class="btn btn-sm btn-primary" @click="saveGroupSettings">Save</button>
        </div>
        <div v-if="groupSettingsError" class="alert alert-danger alert-sm mb-3" role="alert">
          {{ groupSettingsError }}
        </div>
        <div v-if="groupSettingsSuccess" class="alert alert-success alert-sm mb-3" role="alert">
          {{ groupSettingsSuccess }}
        </div>

        <hr>
        <h6 class="mb-2">Members</h6>
        <div v-if="groupMembersLoading" class="text-center p-2"><small>Loading members...</small></div>
        <div v-if="groupMembersError" class="text-danger small mb-2">{{ groupMembersError }}</div>
        <ul v-if="!groupMembersLoading && groupMembers.length > 0" class="list-group list-group-flush mb-3">
          <li v-for="m in groupMembers" :key="m.User_Id" class="list-group-item d-flex align-items-center">
            <div class="me-2">
              <img v-if="m.Photo_url" :src="m.Photo_url" class="rounded-circle" style="width:28px;height:28px;object-fit:cover;">
              <div v-else class="rounded-circle bg-secondary text-white d-inline-flex align-items-center justify-content-center" style="width:28px;height:28px;font-size:0.7rem;">{{ m.Username.slice(0,2).toUpperCase() }}</div>
            </div>
            <div class="flex-grow-1">{{ m.Username }}</div>
            <button class="btn btn-sm btn-outline-danger" @click="removeGroupMember(m.User_Id)">Remove</button>
          </li>
        </ul>
        <div v-if="!groupMembersLoading && groupMembers.length === 0" class="text-muted small mb-3">No members found</div>

        <div class="mb-2">
          <label class="form-label small">Add Members</label>
          <input v-model="groupMemberSearchQuery" type="text" class="form-control form-control-sm" placeholder="Search for users" @input="scheduleGroupMemberSearch" @keyup.enter="doGroupMemberSearch">
        </div>
        <div v-if="groupMemberSearchQuery.trim().length > 0" class="border rounded bg-light" style="max-height: 220px; overflow-y: auto;">
          <div v-if="groupMemberSearching" class="text-center p-2"><small>Searching...</small></div>
          <ul v-if="!groupMemberSearching && groupMemberSearchResults.length > 0" class="list-group list-group-flush">
            <li v-for="u in groupMemberSearchResults" :key="u.User_Id" class="list-group-item d-flex align-items-center">
              <div class="me-2">
                <img v-if="u.Photo_url" :src="u.Photo_url" class="rounded-circle" style="width:28px;height:28px;object-fit:cover;">
                <div v-else class="rounded-circle bg-secondary text-white d-inline-flex align-items-center justify-content-center" style="width:28px;height:28px;font-size:0.7rem;">{{ u.Username.slice(0,2).toUpperCase() }}</div>
              </div>
              <div class="flex-grow-1">{{ u.Username }}</div>
              <button class="btn btn-sm btn-outline-primary" @click="addGroupMember(u.User_Id)">Add</button>
            </li>
          </ul>
          <div v-if="!groupMemberSearching && groupMemberSearchResults.length === 0" class="text-center text-muted p-2" style="font-size: 0.85rem;">No users found</div>
        </div>
      </div>
    </div>
  </div>

   
    <div v-if="showForwardModal" class="modal-backdrop" @click.self="closeForwardModal">
      <div class="modal-dialog modal-search p-3" style="max-width: 520px;">
        <h5 class="mb-3">Forward message</h5>
        <div class="mb-2">
          <label class="form-label small">Forward to existing private chat</label>
          <ul class="list-group list-group-flush mb-2">
            <li v-for="c in conversations" :key="c.Chat_Id" class="list-group-item d-flex align-items-center justify-content-between">
              <div>{{ c.Chat_Name }}</div>
              <button class="btn btn-sm btn-primary" @click="forwardToChat(c.Chat_Id)">Forward</button>
            </li>
          </ul>
        </div>
        <hr>
        <div class="mb-3">
          <label class="form-label small">Or search user to start private chat</label>
          <input v-model="forwardSearchQuery" type="text" class="form-control form-control-sm" placeholder="Search users" @input="scheduleForwardSearch" @keyup.enter="doForwardSearch">
        </div>
        <div v-if="forwardSearchQuery.trim().length > 0" class="border rounded bg-light" style="max-height: 220px; overflow-y: auto;">
          <div v-if="forwardSearching" class="text-center p-2"><small>Searching...</small></div>
          <ul v-if="!forwardSearching && forwardSearchResults.length > 0" class="list-group list-group-flush">
            <li v-for="u in forwardSearchResults" :key="u.User_Id" class="list-group-item d-flex align-items-center justify-content-between">
              <div class="d-flex align-items-center gap-2">
                <div>
                  <img v-if="u.Photo_url" :src="u.Photo_url" class="rounded-circle" style="width:28px;height:28px;object-fit:cover;">
                </div>
                <div>{{ u.Username }}</div>
              </div>
              <button class="btn btn-sm btn-primary" @click="forwardToUser(u)">Start chat & Forward</button>
            </li>
          </ul>
          <div v-if="!forwardSearching && forwardSearchResults.length === 0" class="text-center text-muted p-2" style="font-size: 0.85rem;">No users found</div>
        </div>
        <div v-if="forwardError" class="alert alert-danger small mt-2">{{ forwardError }}</div>
        <div class="d-flex justify-content-end gap-2 mt-3">
          <button class="btn btn-sm btn-secondary" @click="closeForwardModal">Close</button>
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

.read-receipt {
	font-size: 0.75rem;
	letter-spacing: -1px;
}

.read-receipt-sent {
	color: #6c757d;
}

.read-receipt-read {
	color: #0d6efd;
}

.reaction-add {
	width: 26px;
	height: 26px;
	padding: 0;
	border-radius: 50%;
	font-weight: 600;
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

.reaction-users-popover {
	position: absolute;
	bottom: 120%;
	left: 0;
	background: #fff;
	border: 1px solid #e0e0e0;
	border-radius: 6px;
	box-shadow: 0 6px 16px rgba(0,0,0,0.12);
	padding: 6px;
	min-width: 140px;
	z-index: 20;
}

/* Reaction picker: use absolute positioning so it doesn't push the message */
.reaction-picker {
	position: absolute;
	top: 100%;
	left: 0;
	background: #fff;
	border: 1px solid #e0e0e0;
	border-radius: 6px;
	box-shadow: 0 8px 24px rgba(0,0,0,0.12);
	padding: 8px;
	min-width: 160px;
	z-index: 50;
	display: flex;
	flex-direction: column;
	gap: 6px;
	animation: pop-in 120ms ease-out;
}


.d-flex.flex-column.align-items-end .reaction-picker {
	right: 0;
	left: auto;
}

@keyframes pop-in {
	from { transform: scale(0.96); opacity: 0; }
	to { transform: scale(1); opacity: 1; }
}

.message-actions {
	position: relative;
}
.message-actions button {
	margin-left: 6px;
}


.message-bubble {
	max-width: min(75%, 820px);
	overflow-wrap: break-word;
	word-break: normal;
	white-space: pre-line;
	box-sizing: border-box;
}


.message-bubble .message-image {
	max-width: 100%;
	height: auto;
}

.reply-snippet {
	background: rgba(0,0,0,0.03);
	padding: 4px 8px;
	border-radius: 4px;
}
.reply-preview {
	background: rgba(0,0,0,0.03);
}


.messages-container {
	overflow-x: hidden;
}

</style>