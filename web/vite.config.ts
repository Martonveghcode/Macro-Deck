import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { createHash } from 'node:crypto'
import { readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

// Keep the editor and its defaults available even without the optional renderers.
const backgrounds = new Set(['Backdrop', 'render', 'ascii', 'heat', 'liquid', 'snow'])
const folder = (name: string) => backgrounds.has(name) ? 'assets/backgrounds/' : 'assets/'

export default defineConfig({
  plugins: [svelte(), {
    name: 'background-manifest',
    writeBundle({dir}, bundle) {
      if (!dir) throw Error('Missing output directory')
      const manifest: Record<string,string> = {}
      for (const file of Object.keys(bundle).sort()) {
        if (!file.startsWith('assets/backgrounds/')) continue
        manifest[file] = createHash('sha256').update(readFileSync(join(dir, file))).digest('hex')
      }
      for (const name of ['Backdrop', 'ascii', 'heat', 'liquid', 'snow']) {
        if (!Object.keys(manifest).some(f => f.startsWith('assets/backgrounds/'+name+'-') && f.endsWith('.js')))
          throw Error('Missing external renderer: '+name)
      }
      writeFileSync(join(dir,'backgrounds.json'), JSON.stringify(manifest))
    }
  }],
  build: {
    target: 'chrome96',
    rolldownOptions: {
      output: {
        chunkFileNames: chunk => folder(chunk.name)+'[name]-[hash].js',
        assetFileNames: asset => folder(asset.names[0]?.split('.')[0] ?? '')+'[name]-[hash][extname]'
      }
    }
  }
})
