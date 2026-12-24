import { assistantWindow } from '../services/bridge.ts'
import { createApp } from 'vue'
import App from './App.vue'
import '../styles/tailwind.css'

if (assistantWindow) document.documentElement.classList.add('melina-window')
createApp(App).mount('#app')
