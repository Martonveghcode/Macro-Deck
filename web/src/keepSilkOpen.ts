import videoClip from './keepalive.mp4?no-inline'

// Keep Silk Open supplies the silent clip and recommends reloading it after playback.
// https://gitlab.com/DaGammla/keep-silk-open
const silentClip = 'https://dagammla.gitlab.io/keep-silk-open/media.mp3'

export function keepSilkOpen() {
  const video = document.createElement('video')
  video.className = 'silk-keepalive-video'
  video.setAttribute('aria-hidden', 'true')
  video.width = 2
  video.height = 2
  video.autoplay = true
  video.defaultMuted = true
  video.muted = true
  video.loop = true
  video.playsInline = true
  video.src = videoClip
  document.body.append(video)

  const audio = document.createElement('audio')
  audio.hidden = true
  document.body.append(audio)

  function play() {
    audio.src = `${silentClip}?q=${Date.now()}`
    void audio.play().catch(waitForTap)
  }

  function waitForTap() {
    document.addEventListener('click', play, {capture:true, once:true})
  }

  document.addEventListener('click', () => {
    if (video.paused) void video.play().catch(() => {})
  }, {capture:true, once:true})
  audio.addEventListener('ended', play)
  waitForTap()
}
