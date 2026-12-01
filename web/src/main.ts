import { createApp } from 'vue'
import App from './App.vue'
import { projectName } from './brand'
import router from './router'
import { bootTheme } from './theme'
import 'vue-multiselect/dist/vue-multiselect.css'
import '@vuepic/vue-datepicker/dist/main.css'
import './index.css'
import VueToast from 'vue-toast-notification'
import 'vue-toast-notification/dist/theme-sugar.css'

bootTheme()
document.title = projectName

createApp(App).use(router).use(VueToast, { position: 'top-right', duration: 4000, dismissible: true }).mount('#app')
