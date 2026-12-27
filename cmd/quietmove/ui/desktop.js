// Stream responses arrive in order: metadata, data frames, empty end frame.
// The desktop runtime doesn't buffer the entire analysis before showing it.
async function desktopStream(path,payload,signal){
 const {Stream}=await import('/wails/runtime.js')
 signal.throwIfAborted()
 return new Promise((resolve,reject)=>{
  const socket=Stream(path.slice(1))
  let body,finished=false
  function finish(error){
   if(finished)return
   finished=true
   signal.removeEventListener('abort',abort)
   if(error){
    if(body)body.error(error)
    else reject(error)
   }else if(body)body.close()
   socket.close()
  }
  function abort(){finish(signal.reason)}
  signal.addEventListener('abort',abort,{once:true})
  socket.onopen=()=>{
   try{socket.send(JSON.stringify(payload))}catch(error){finish(error)}
  }
  socket.onmessage=({data})=>{
   if(finished)return
   try{
    if(!body){
     const meta=JSON.parse(new TextDecoder().decode(data))
     const stream=new ReadableStream({
      start(controller){body=controller},
      cancel(){finished=true;signal.removeEventListener('abort',abort);socket.close()}
     })
     resolve(new Response(stream,{status:meta.status,headers:{'X-Duration-Ms':meta.duration}}))
    }else if(!data.byteLength)finish()
    else body.enqueue(new Uint8Array(data))
   }catch(error){finish(error)}
  }
  socket.onerror=socket.onclose=()=>finish(Error('Quiet Move lost the analysis stream. Try again.'))
 })
}

async function saveFile(name,blob){
 const res=await fetch('/desktop/save?name='+encodeURIComponent(name),{
  method:'POST',headers:{'X-Quiet-Move':'desktop'},body:await blob.arrayBuffer()
 })
 if(!res.ok)throw Error(await res.text())
 return res.status===201
}

function saveFromLink(id){
 el(id).onclick=async event=>{
  event.preventDefault()
  try{
   const a=el(id)
   const saved=await saveFile(a.download,await (await fetch(a.href)).blob())
   if(id==='save')gifMessage(saved?'GIF saved.':'Save cancelled. Your GIF is still ready.')
  }catch(error){if(id==='save')gifMessage(error.message,true);else alert(error.message)}
 }
}
saveFromLink('save')
saveFromLink('json')

el('openPGN').onclick=()=>el('pgnFile').click()
el('pgnFile').onchange=async event=>{
 const file=event.target.files[0]
 event.target.value=''
 if(!file)return
 try{
  if(file.size>128*1024)throw Error('Choose a single PGN smaller than 128 KiB.')
  if(replacePGN(await file.text(),true))el('analyze').focus()
 }catch(error){message(error.message,true)}
}
