// Keep Silk Open supplies the silent clip and recommends reloading it after playback.
// https://gitlab.com/DaGammla/keep-silk-open
const silentClip = 'https://dagammla.gitlab.io/keep-silk-open/media.mp3'

export function keepSilkOpen() {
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

  audio.addEventListener('ended', play)
  waitForTap()
}
