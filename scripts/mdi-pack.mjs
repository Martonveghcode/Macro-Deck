// Run from the project root after npm pack @mdi/svg and extracting the archive.
import {readFile,readdir,writeFile,mkdir,copyFile} from 'node:fs/promises'
import {join} from 'node:path'
const source=process.argv[2]||'work/mdi-pack/package'
const dest=process.argv[3]||'outputs/icons'
await mkdir(dest,{recursive:true})
const paths={}
for(const name of (await readdir(join(source,'svg'))).sort()){
 if(!name.endsWith('.svg'))continue
 const svg=await readFile(join(source,'svg',name),'utf8')
 const path=svg.match(/<path d="([Mm][MmLlHhVvCcSsQqTtAaZz0-9eE+., -]+)"/)?.[1]
 if(!path||path.length>20000)throw Error('Unsupported path in '+name)
 paths[name.slice(0,-4)]=path
}
await writeFile(join(dest,'mdi.json'),JSON.stringify(paths))
await copyFile(join(source,'LICENSE'),join(dest,'LICENSE'))
console.log('Installed',Object.keys(paths).length,'icons')
