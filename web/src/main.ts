import { mount } from 'svelte'
import App from './App.svelte'
import './style.css'

const target = document.getElementById('app')!
if (location.pathname==='/settings') {
  import('./Studio.svelte').then(({default:Studio})=>mount(Studio,{target}))
} else mount(App, {target})
