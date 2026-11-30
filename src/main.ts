import { createApp, h } from 'vue';
import Admin from './Admin.vue';
import Transfer from './Transfer.vue';
import './style.css';

const Page = location.pathname === '/admin' ? Admin : Transfer;
const version = import.meta.env.VITE_LOCALWEBS_VERSION;

createApp({
  render: () => [
    h(Page),
    h('footer', { class: 'muted mt-auto px-5 pb-5 text-center' }, `Localwebs ${version}`)
  ]
}).mount('#app');
