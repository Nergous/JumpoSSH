import '@xterm/xterm/css/xterm.css'
import { createApp } from 'vue'
import App from './App.vue'
import { i18n } from './i18n'
import './platform'
import './styles/themes.css'
import './styles/base.css'

createApp(App).use(i18n).mount('#app')
