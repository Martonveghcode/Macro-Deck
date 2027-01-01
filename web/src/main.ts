import { mount } from 'svelte'
import { keepSilkOpen } from './keepSilkOpen'
import './style.css'

const target = document.getElementById('app')!
if (location.pathname==='/prompt/inbox'||location.pathname==='/api/prompt/inbox') {
  import('./PromptInbox.svelte').then(({default:Inbox})=>mount(Inbox,{target}))
} else if (location.pathname==='/settings') {
  import('./Studio.svelte').then(({default:Studio})=>mount(Studio,{target}))
} else {
  if (/Silk\//i.test(navigator.userAgent)) keepSilkOpen()
  import('./App.svelte').then(({default:App})=>mount(App,{target}))
}
