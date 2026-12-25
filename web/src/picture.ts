import type {Picture} from './api'

export function frame(data:string):Picture {
  return {data,size:115,zoom:100,x:0,y:0}
}

// The original stays in the file chooser. Only the small image enters the profile.
export async function compress(file:File):Promise<string> {
  if(!['image/png','image/jpeg','image/webp','image/avif','image/bmp','image/gif'].includes(file.type))
    throw new Error('Choose a PNG, JPEG, WebP, AVIF, BMP or GIF image.')
  if(file.size>24*1024*1024)throw new Error('Choose a file smaller than 24 MB.')
  const bitmap=await createImageBitmap(file)
  try {
    const canvas=document.createElement('canvas')
    for(const limit of [384,320,256,192]){
      const scale=Math.min(1,limit/Math.max(bitmap.width,bitmap.height))
      canvas.width=Math.max(1,Math.round(bitmap.width*scale))
      canvas.height=Math.max(1,Math.round(bitmap.height*scale))
      const context=canvas.getContext('2d')!
      context.imageSmoothingQuality='high'
      context.drawImage(bitmap,0,0,canvas.width,canvas.height)
      const data=canvas.toDataURL('image/webp',0.88)
      if(data.startsWith('data:image/webp;base64,')&&data.length<=96*1024)return data
    }
    throw new Error('Try a different image or a browser with WebP support.')
  } finally {bitmap.close()}
}
