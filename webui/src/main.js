import {createApp, reactive} from 'vue'
import App from './App.vue'
import router from './router'
import axios from './services/axios.js';
import ErrorMsg from './components/ErrorMsg.vue'
import LoadingSpinner from './components/LoadingSpinner.vue'

import './assets/dashboard.css'
import './assets/main.css'

const app = createApp(App)
app.config.globalProperties.$axios = axios;
app.component("ErrorMsg", ErrorMsg);
app.component("LoadingSpinner", LoadingSpinner);
// Global error store (shown via ErrorMsg in App.vue)
const globalError = reactive({ message: null });
app.config.globalProperties.$globalError = globalError;

app.config.errorHandler = (err, instance, info) => {
  console.error('Vue error', err, info);
  globalError.message = err && err.message ? err.message : String(err);
};

window.addEventListener('error', (event) => {
  console.error('Window error', event.error || event.message);
  globalError.message = (event.error && event.error.message) || event.message || String(event.error || event);
});

window.addEventListener('unhandledrejection', (event) => {
  console.error('Unhandled rejection', event.reason);
  globalError.message = (event.reason && (event.reason.message || String(event.reason))) || 'Unhandled promise rejection';
});

app.use(router)
app.mount('#app')
