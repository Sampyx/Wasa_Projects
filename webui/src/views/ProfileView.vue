<template>
  <div class="container py-4">
    <div class="row">
      <div class="col-md-6">
        <h3>Profile</h3>
        <div class="card p-3">
          <div class="d-flex align-items-center mb-3">
            <div class="me-3">
              <img v-if="photoPreview" :src="photoPreview" class="rounded-circle profile-avatar" alt="avatar">
              <div v-else class="profile-avatar-placeholder">{{ initials(username) }}</div>
            </div>
            <div>
              <h5 class="mb-0">{{ username || 'Unnamed' }}</h5>
              <small class="text-muted">User ID: {{ userId || '—' }}</small>
            </div>
          </div>

          <div class="mb-3">
            <label class="form-label">Username</label>
            <div class="input-group">
              <input type="text" class="form-control" v-model="usernameInput" :disabled="savingName">
              <button class="btn btn-primary" :disabled="savingName || !usernameValid" @click="saveUsername">{{ savingName ? 'Saving...' : 'Save' }}</button>
            </div>
            <div class="form-text text-danger" v-if="nameError">{{ nameError }}</div>
            <div class="form-text text-success" v-if="nameSuccess">{{ nameSuccess }}</div>
          </div>

          <div class="mb-3">
            <label class="form-label">Photo</label>
            <div class="d-flex gap-2 align-items-center">
              <input type="file" accept="image/*" @change="onPhotoSelected" class="form-control form-control-file">
              <button class="btn btn-outline-primary" @click="savePhoto" :disabled="savingPhoto || !photoPreview">{{ savingPhoto ? 'Saving...' : 'Save Photo' }}</button>
            </div>
            <div class="form-text text-danger" v-if="photoError">{{ photoError }}</div>
            <div class="form-text text-success" v-if="photoSuccess">{{ photoSuccess }}</div>
            <div v-if="photoPreview && photoPreview.startsWith('data:')" class="form-text mt-2">Preview is a local image (will be uploaded as Data URL).</div>
          </div>

          <div class="mt-3 d-flex gap-2">
            <button class="btn btn-outline-danger" @click="logout">Logout</button>
            <button class="btn btn-secondary" @click="$router.push('/home')">Back to chats</button>
          </div>
        </div>
      </div>

      <div class="col-md-6">
        <h3>Account</h3>
        <div class="card p-3">
          <p class="mb-1"><strong>Username</strong></p>
          <p class="text-muted">{{ username }}</p>
          <p class="mb-1 mt-3"><strong>Photo URL</strong></p>
          <p class="text-muted">{{ photoPreview ? (photoPreview.length > 120 ? photoPreview.slice(0,120) + '...' : photoPreview) : '—' }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import axios from '../services/axios.js'
import LoadingSpinner from '../components/LoadingSpinner.vue'

export default {
  components: { LoadingSpinner },
  data() {
    return {
      userId: localStorage.getItem('authToken') || '',
      username: localStorage.getItem('username') || '',
      usernameInput: localStorage.getItem('username') || '',
      photoPreview: localStorage.getItem('photoURL') || '',
      savingName: false,
      savingPhoto: false,
      nameError: null,
      nameSuccess: null,
      photoError: null,
      photoSuccess: null,
    }
  },
  computed: {
    usernameValid() {
      const v = this.usernameInput && /^[a-zA-Z0-9._]+$/.test(this.usernameInput) && this.usernameInput.length >=3 && this.usernameInput.length <= 40
      return v
    }
  },
  methods: {
    initials(name) {
      if (!name) return ''
      const parts = name.trim().split(/\s+/)
      if (parts.length === 1) return parts[0].slice(0,2).toUpperCase()
      return (parts[0][0] + parts[parts.length-1][0]).toUpperCase()
    },
    async saveUsername() {
      this.nameError = null
      this.nameSuccess = null
      if (!this.usernameValid) {
        this.nameError = 'Username must be 3–40 chars: letters, numbers, dot or underscore.'
        return
      }
      this.savingName = true
      try {
        await axios.patch('/settings/username', { username: this.usernameInput })
        this.username = this.usernameInput
        localStorage.setItem('username', this.username)
        this.nameSuccess = 'Username updated successfully.'
      } catch (e) {
        console.error('Failed to update username', e)
        if (e.response) {
          // server may return plain text or JSON error
          const data = e.response.data
          if (typeof data === 'string') {
            try {
              const parsed = JSON.parse(data)
              this.nameError = parsed.error || parsed.message || data
            } catch (parseErr) {
              this.nameError = data
            }
          } else if (typeof data === 'object' && data !== null) {
            this.nameError = data.error || data.message || JSON.stringify(data)
          } else {
            this.nameError = e.response.statusText || 'Failed to update username'
          }
        } else {
          this.nameError = e.message || 'Network error'
        }
      } finally {
        this.savingName = false
      }
    },
    onPhotoSelected(e) {
      const file = e.target.files && e.target.files[0]
      if (!file) return
      const reader = new FileReader()
      reader.onload = (ev) => {
        // optionally resize/compress here if needed
        this.photoPreview = ev.target.result
      }
      reader.readAsDataURL(file)
    },
    async savePhoto() {
      this.photoError = null
      this.photoSuccess = null
      if (!this.photoPreview || this.photoPreview.length < 10) {
        this.photoError = 'Please choose a valid photo.'
        return
      }
      this.savingPhoto = true
      try {
        await axios.patch('/settings/photo', { photo_url: this.photoPreview })
        localStorage.setItem('photoURL', this.photoPreview)
        this.photoSuccess = 'Photo updated successfully.'
      } catch (e) {
        console.error('Failed to update photo', e)
        if (e.response) {
          const data = e.response.data
          if (typeof data === 'string') {
            try {
              const parsed = JSON.parse(data)
              this.photoError = parsed.error || parsed.message || data
            } catch (parseErr) {
              this.photoError = data
            }
          } else if (typeof data === 'object' && data !== null) {
            this.photoError = data.error || data.message || JSON.stringify(data)
          } else {
            this.photoError = e.response.statusText || 'Failed to update photo'
          }
        } else {
          this.photoError = e.message || 'Network error'
        }
      } finally {
        this.savingPhoto = false
      }
    },
    logout() {
      localStorage.removeItem('authToken')
      localStorage.removeItem('username')
      localStorage.removeItem('photoURL')
      this.$router.push('/login')
    }
  }
}
</script>

<style scoped>
.profile-avatar {
  width: 64px;
  height: 64px;
  object-fit: cover;
  border-radius: 50%;
}
.profile-avatar-placeholder {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: #6c757d;
  color: white;
  font-weight: 600;
}
</style>
