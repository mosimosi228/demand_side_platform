import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import 'vue-multiselect/dist/vue-multiselect.css'
import '@vuepic/vue-datepicker/dist/main.css'
import './index.css'
import VueToast from 'vue-toast-notification'
import 'vue-toast-notification/dist/theme-sugar.css'

createApp(App).use(router).use(VueToast, { position: 'top-right', duration: 4000, dismissible: true }).mount('#app')
