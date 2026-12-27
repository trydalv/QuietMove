const el=id=>document.getElementById(id)
// Grades that are worth another look and can be practiced.
const costlyGrades=['Mistake','Blunder','Missed Chance','Missed Win']
/* desktop */

const boardMode=(()=>{
 let mode='review',search
 function cancel(){search?.abort();search=null}
 function set(next){
  cancel()
  mode=next

  const exploring=next==='explore'
  const training=next==='practice'

  el('results').classList.toggle('trainingGame',training)
  el('review').classList.toggle('training',training)
  el('review').classList.toggle('exploring',exploring)
  el('practice').hidden=!training
  el('variation').hidden=!exploring
 }
 return {
  set,cancel,

  get training(){return mode==='practice'},
  search(){cancel();search=new AbortController();return search}
 }
})()
/* replay code */
/* study notes */
/* variation code */
/* practice code */
/* library code */
/* queue code */
/* habits code */
let leaveVariation=()=>{}
function setTheme(dark){
 document.documentElement.classList.toggle('dark',dark)
 el('theme').setAttribute('aria-pressed',dark)
 el('theme').title=dark?'Switch to light mode':'Switch to dark mode'
 if(!el('results').hidden)el('cursor').oninput()
}
let dark=document.documentElement.classList.contains('dark')
setTheme(dark)
el('theme').onclick=()=>{
 dark=!dark
 setTheme(dark)
 try{localStorage.setItem('studioDark',JSON.stringify(dark))}catch{}
}
function setEditor(open){
 el('input').hidden=!open
 el('edit').hidden=el('results').hidden
 el('edit').textContent=open?'Back to review':'Edit PGN'
 el('edit').setAttribute('aria-expanded',open)
}
el('edit').onclick=()=>{
 if(el('input').hidden)leaveVariation()
 setEditor(el('input').hidden)
 if(!el('input').hidden)el('pgn').select()
}
function message(text,error=false,id='status'){el(id).textContent=text;el(id).className=error?'error':''}
function gameSpeed(tags){
 const label=[tags.TimeClass,tags.Event].join(' ').match(/\b(bullet|blitz|rapid|classical|correspondence)\b/i)?.[1]
 if(label)return label[0].toUpperCase()+label.slice(1).toLowerCase()
 if(/^1\/\d+$/.test(tags.TimeControl))return 'Correspondence'
 const clock=tags.TimeControl?.match(/^(\d+)(?:\+(\d+))?$/)
 if(!clock)return ''
 const seconds=Number(clock[1])+40*Number(clock[2]||0)
 return seconds<180?'Bullet':seconds<600?'Blitz':seconds<3600?'Rapid':'Classical'
}
function gifFilename(pgn,now=new Date()){
 const tags={}
 for(const [,key,value] of pgn.matchAll(/^\s*\[(\w+)\s+"([^"\r\n]*)"\s*\]/gm))tags[key]=value.trim()
 const local=[now.getFullYear(),now.getMonth()+1,now.getDate()].map(n=>String(n).padStart(2,'0')).join('-')
 const date=[tags.Date,tags.UTCDate].map(v=>v?.replaceAll('.','-')).find(v=>
  /^\d{4}-\d\d-\d\d$/.test(v)&&Number.isFinite(Date.parse(v))&&new Date(v).toISOString().startsWith(v))||local
 const speed=gameSpeed(tags)||'Game'
 const players=[tags.White,tags.Black].filter(v=>v&&!/^unknown$/i.test(v))
  .map(v=>Array.from(v.replace(/[^\p{L}\p{M}\p{N}]+/gu,'-')).slice(0,20).join('').replace(/^-|-$/g,'')).filter(Boolean)
 return [date,speed,...(players.length?[players.join('-vs-')]:[])].join('_')+'.gif'
}

function gifMessage(text,error=false){message(text,error,'gifStatus')}
function link(id,blob){const a=el(id);if(a.href)URL.revokeObjectURL(a.href);a.href=URL.createObjectURL(blob);a.hidden=false}
function hint(){
 el('hint').textContent=el('pgn').value.trim()?'Choose Create GIF to preview your game.':'Paste a PGN or load the sample game.'
}

let cleanPGN=''
function markSaved(pgn){
 if(el('pgn').value.trim()===pgn.trim())cleanPGN=pgn.trim()
}
function replacePGN(pgn,recoverable=false){
 const editor=el('pgn'),current=editor.value.trim()
 const next=pgn.replaceAll('\r\n','\n')
 if(current&&current!==cleanPGN&&current!==next.trim()&&
    !confirm('Replace the unsaved PGN in the editor?'))return false
 editor.value=next
 cleanPGN=recoverable?editor.value.trim():''
 reset()
 return true
}
el('home').onclick=()=>{

 if(!el('results').hidden)leaveVariation()
 setEditor(el('results').hidden)
 el('export').open=false
 window.scrollTo(0,0)
}
function reset(){
 el('gifFrom').value=el('gifTo').value=''

 leaveVariation()
 for(const side of ['White','Black']){
  const field=el(side.toLowerCase()+'Elo')
  const tag=el('pgn').value.match(new RegExp('^\\s*\\['+side+'Elo\\s+"\\s*(\\d+)\\s*"\\s*\\]','m'))
  field.value=''
  field.placeholder=tag&&+tag[1]>0&&+tag[1]<=4000?'PGN · '+Number(tag[1]):'Objective'
 }
 el('save').hidden=true
 el('preview').hidden=true
 el('preview').removeAttribute('src')
 el('results').hidden=true
 setEditor(true)
 hint()
 message('')
 gifMessage('')
}
function filters(positions,side=''){
 el('clearFilters').hidden=!side
 const group=el('filters')
 group.replaceChildren()
 for(const name of ['All','Brilliant','Great','Only Move','Best','Excellent','Good','Inaccuracy',...costlyGrades,'Forced']){
  const count=positions.filter(p=>p.review&&(!side||side===p.review.side)&&(name==='All'||p.review.label===name)).length
  if(!count&&name!=='All')continue
  const button=document.createElement('button')
  button.className='grade '+name.replaceAll(' ','')
  button.textContent=name+' '+count
  button.disabled=!count
  button.setAttribute('aria-pressed',name==='All')
  button.onclick=()=>{
   el('clearFilters').hidden=!side&&name==='All'
   for(const b of group.children)b.setAttribute('aria-pressed',b===button)
   for(const row of el('rows').rows)row.hidden=!!side&&row.dataset.side!==side||name!=='All'&&row.dataset.grade!==name
   el('rows').closest('.table').scrollTop=0
  }
  group.append(button)
 }
 for(const row of el('rows').rows)row.hidden=!!side&&row.dataset.side!==side
 el('rows').closest('.table').scrollTop=0
}
function scoreText(p){
 return p.terminal||(p.unit==='mate'?(p.value<0?'−M':'M')+Math.abs(p.value):(p.value>0?'+':'')+(p.value/100).toFixed(2))
}
function overview(data,side){
 let selected=''
 const group=el('players')
 const rated=data.grading.mode==='rating'
 const adjusted=data.positions.filter(p=>p.review?.objectiveLabel).length
 el('gradingNote').hidden=!rated
 el('gradingNote').textContent=adjusted+' of '+(data.positions.length-1)+' grades differ from objective. Accuracy and engine scores are unchanged.'
 group.querySelectorAll('.player').forEach(b=>b.remove())
 el('clearFilters').onclick=()=>{
  selected=''
  for(const b of group.querySelectorAll('.player'))b.setAttribute('aria-pressed',false)
  filters(data.positions)
 }
 for(const side of ['White','Black']){
  const key=side.toLowerCase(),stats=data.summary[key]
  const button=document.createElement('button')
  button.className='player'
  const name=document.createElement('span'),captures=document.createElement('span')
  name.className='name'
  name.textContent=data.game[key]&&data.game[key]!=='?'?data.game[key]:side
  if(rated)name.textContent+=' · '+(data.grading[key]||'Objective')
  else if(data.game[key+'Elo'])name.textContent+=' ('+data.game[key+'Elo']+')'
  captures.className='captures'
  captures.id=key+'Captures'
  const accuracy=document.createElement('strong')
  accuracy.textContent=stats.accuracy==null?'—':stats.accuracy.toFixed(1)+'%'
  button.title=side+' · '+name.textContent+' · '+stats.moves+' moves · '+stats.decisions+' graded · Filter moves'
  button.setAttribute('aria-label',button.title+' · Accuracy '+accuracy.textContent)
  button.append(name,captures,accuracy)
  button.dataset.side=side
  button.setAttribute('aria-pressed',false)
  button.onclick=()=>{
   selected=selected===side?'':side
   for(const b of group.querySelectorAll('.player'))b.setAttribute('aria-pressed',b.dataset.side===selected)
   filters(data.positions,selected)
  }
  group.append(button)
 }
 const chart=el('chart'),slider=el('cursor'),values=data.summary.advantage,last=values.length-1
 slider.max=last
 slider.value=0
 const showBoard=setupReplay(data.positions,values,side)
 const notes=studyNotes(data,el('pgn').value)
 const critical=data.positions.flatMap((p,i)=>[...costlyGrades,'Only Move','Brilliant'].includes(p.review?.label)?[i]:[])
 el('critical').hidden=!critical.length
 function jumpCritical(direction){
  const target=(direction>0?critical:[...critical].reverse()).find(i=>(i-slider.value)*direction>0)
  if(target==null)return
  filters(data.positions)
  slider.value=target
  slider.dispatchEvent(new Event('input'))
 }
 el('prevCritical').onclick=()=>jumpCritical(-1)
 el('nextCritical').onclick=()=>jumpCritical(1)
 function draw(event){
  const index=+slider.value,p=data.positions[index]
  notes(index)
  el('prevCritical').disabled=!critical.some(i=>i<index)
  el('nextCritical').disabled=!critical.some(i=>i>index)
  el('readout').textContent=p.after+' · '+scoreText(p)+(p.review?' · '+p.review.label:'')
  if(event?.type==='input')leaveVariation()
  showBoard(index)
  plotEvaluation(chart,values,index)
 }
 chart.onpointerdown=e=>{
  leaveVariation()
  slider.value=Math.round((e.offsetX-7)/(chart.clientWidth-14)*last)
  draw()
 }
 slider.oninput=draw
 el('rows').onclick=e=>{
  const row=e.target.closest('tr')
  if(row){leaveVariation();slider.value=row.sectionRowIndex;draw()}
 }
 chartResize?.disconnect()
 chartResize=new ResizeObserver(draw)
 chartResize.observe(chart)
 draw()
}
let chartResize
function plotEvaluation(chart,values,index){
 const last=Math.max(1,values.length-1)
  const width=chart.clientWidth,height=chart.clientHeight
  if(!width)return
  const ratio=window.devicePixelRatio||1
  chart.width=width*ratio;chart.height=height*ratio
  const c=chart.getContext('2d')
  c.scale(ratio,ratio)
  const x=i=>7+i/last*(width-14),y=i=>height/2-values[i]*(height/2-8)
  c.fillStyle=dark?'#37463e':'#f2efe6';c.fillRect(0,0,width,height)
  c.fillStyle=dark?'#1b2621':'#dde5df';c.fillRect(0,height/2,width,height/2)
  c.fillStyle='#92a69a';c.fillRect(0,height/2,width,1)
  c.beginPath()
  let pen=false
  values.forEach((v,i)=>{
   if(!Number.isFinite(v)){pen=false;return}
   if(pen)c.lineTo(x(i),y(i))
   else c.moveTo(x(i),y(i))
   pen=true
  })
  c.lineJoin='round';c.strokeStyle=dark?'#a3e5ba':'#205341';c.lineWidth=2.5;c.stroke()
  c.fillStyle=dark?'#ffd377':'#956121';c.fillRect(x(index)-.75,0,1.5,height)
  if(!Number.isFinite(values[index]))return
  c.beginPath();c.arc(x(index),y(index),5,0,Math.PI*2);c.fill()
}
function report(data,hit,sample,stored=false,storedID,side=library.side(data.game)){

 leaveVariation()
 const opening=identifyOpening(data),jump=el('openingMove')
 jump.hidden=!opening
 if(opening){
  jump.textContent=opening.title+' · '+data.positions[opening.ply].after+' ↗'
  jump.title='Local opening book · Go to the matching position'
  jump.onclick=()=>{
   el('cursor').value=opening.ply
   el('cursor').dispatchEvent(new Event('input'))
  }
 }
 el('recapStatus').textContent=''
 el('rows').replaceChildren()
 filters(data.positions)
 for(const p of data.positions){
 const score=scoreText(p)
 const tr=el('rows').insertRow()
 const review=p.review
 const move=document.createElement('button')
 move.textContent=p.after
 tr.insertCell().append(move)
 const cell=tr.insertCell()
 if(review){
  tr.dataset.grade=review.label
  tr.dataset.side=review.side
  const chip=document.createElement('span')
  chip.className='grade '+review.label.replaceAll(' ','')
  chip.textContent=review.label
  cell.append(chip)
 }else cell.textContent='—'
 const loss=review?(review.expectedPointsLost*100).toFixed(2)+'%':'—'
 for(const v of [score,review?.recommendedSAN||'—',loss,p.bestMove||'—',p.depth||'—',p.wdl.join(' / ')])tr.insertCell().textContent=v
 }
 link('json',new Blob([JSON.stringify(data,null,2)],{type:'application/json'}))
 el('summary').textContent=[data.grading.mode==='rating'?'Rating-aware review':'Objective review',data.game.result==='*'?'':data.game.result,data.engine].filter(Boolean).join(' · ')
 el('results').hidden=false
 setEditor(false)
 overview(data,side)
 library.review(data,sample,stored,storedID)
 message(sample?'':hit?'Loaded analysis from the local cache.':'Analysis complete and saved locally.')
 if(!sample)window.scrollTo(0,0)
}
const options=[...document.querySelectorAll('.options input')]
const presets={
 highlights:{base:1,Start:1.5,Forced:0.4,Great:1.8,'Only Move':2,Brilliant:3,Mistake:1.5,Blunder:2.5,'Missed Chance':2.5,'Missed Win':2.5,Checkmate:4,End:2},
 quick:{base:0.35,Start:0.8,Forced:0.2,Great:0.8,'Only Move':1,Brilliant:1.5,Mistake:0.75,Blunder:1.25,'Missed Chance':1.25,'Missed Win':1.25,Checkmate:2,End:1}
}
const timingFields=new Map()
for(const name of ['Start','End','Checkmate','Forced','Best','Excellent','Good','Inaccuracy',...costlyGrades,'Only Move','Great','Brilliant']){
 const label=document.createElement('label')
 label.textContent=({Start:'Opening frame',End:'Final hold'})[name]||name
 const input=document.createElement('input')
 Object.assign(input,{type:'number',min:'0.01',max:'655.35',step:'0.01',placeholder:'Base'})
 label.append(input)
 el('timingGrid').append(label)
 timingFields.set(name,input)
}
function timing(){
 const durations={}
 if(el('pace').value!=='fixed'){
  for(const [key,input] of timingFields)if(input.value!=='')durations[key]=Math.round(input.valueAsNumber*1000)
 }
 return durations
}
function needsGrades(durations){
 return Object.keys(durations).some(k=>!['Start','End','Checkmate'].includes(k))
}
function describeTiming(){
 const t=timing()
 const examples=['Brilliant','Blunder','Checkmate'].filter(k=>t[k]).map(k=>k+' '+t[k]/1000+' s')
 el('timingSummary').textContent=(examples.length?examples.join(' · ')+'. ':'')+(needsGrades(t)?
  'Move timing uses the engine even with annotations off.':
  'This timing works without engine analysis.')
}
function changed(){
 describeTiming()
 el('toggle').textContent=options.every(c=>c.checked)?'Clear all':'Select all'
 if(el('preview').hasAttribute('src')){
  el('save').hidden=true
  gifMessage('Settings changed. Choose Create GIF to update the preview.')
 }
}
for(const control of document.querySelectorAll('#export select:not(#recapType),#export input:not([type=range])'))control.onchange=changed
el('recapType').onchange=()=>el('recapStatus').textContent=''
function gradingChanged(){
 leaveVariation()
 el('ratings').hidden=el('mode').value!=='rating'
 el('results').hidden=true
 setEditor(true)
 changed()
 message('Grading changed. Choose Analyze game or Create GIF to apply it.')
}
el('mode').onchange=gradingChanged
for(const input of [el('whiteElo'),el('blackElo')]){
 input.oninput=gradingChanged
 input.onchange=gradingChanged
}
for(const input of [...timingFields.values(),el('delay')])input.oninput=()=>{
 if(input!==el('delay')||presets[el('pace').value])el('pace').value='custom'
 changed()
}
el('pace').onchange=()=>{
 const mode=el('pace').value
 const preset=presets[mode]
 el('timingPanel').hidden=mode==='fixed'
 el('editor').open=mode==='custom'
 if(preset){
  el('delay').value=preset.base
  for(const [key,input] of timingFields)input.value=preset[key]??''
 }
 changed()
}
el('clearTiming').onclick=()=>{
 for(const input of timingFields.values())input.value=''
 el('pace').value='custom'
 changed()
}
el('toggle').onclick=()=>{
 const value=!options.every(c=>c.checked)
 for(const c of options)c.checked=value
 changed()
}
// A response chunk may contain several records or just part of a UTF-8 character.
async function* updates(path,payload,signal){
 const res=await desktopStream(path,payload,signal)
 if(!res.ok)throw Object.assign(Error((await res.text()).trim()),{status:res.status})
 const reader=res.body.pipeThrough(new TextDecoderStream()).getReader()
 let partial=''
 while(true){
  const {done,value}=await reader.read()
  if(done)return
  const lines=(partial+value).split('\n')
  partial=lines.pop()
  for(const line of lines){
   const update=JSON.parse(line)
   if(update.error)throw Error(update.error)
   yield update
  }
 }
}
async function analyzeGame(payload){
 const controller=new AbortController()
 el('work').hidden=false
 el('progress').removeAttribute('value')
 el('cancel').onclick=()=>controller.abort()
 message('Starting analysis…')
 try{
  for await(const update of updates('/analyze',payload,controller.signal)){
    if(update.report)return report(update.report,update.hit,false)
    el('progress').max=update.total
    el('progress').value=update.done
    const stage=update.phase==='positions'?'Analyzing positions':'Checking critical positions'
    message(stage+' · '+update.done+' of '+update.total)
  }
  throw Error('The analysis ended before a report arrived.')
 }catch(e){
  if(!controller.signal.aborted)throw e
  message('Analysis cancelled. Your PGN is still here.')
 }finally{
  el('work').hidden=true
  el('cancel').onclick=null
 }
}
async function run(action){
 if(action==='analyze')leaveVariation()
 const sample=action==='sample'
 const grading={mode:el('mode').value}
 if(grading.mode==='rating'&&action!=='sample'){
  for(const side of ['white','black']){
   const input=el(side+'Elo')
   if(!input.reportValidity())return
   if(input.value!=='')grading[side]=input.valueAsNumber
  }
 }
 if(action==='gif'){
  if(!el('gifFrom').reportValidity()||!el('gifTo').reportValidity())return
  if(!el('delay').reportValidity())return
  if(el('pace').value!=='fixed')for(const input of timingFields.values())if(!input.validity.valid){
   el('editor').open=true
   input.reportValidity()
   return
  }
 }
 const controls=document.querySelectorAll('#openLibrary,#profiles,#edit,#input button:not(#cancel),textarea,select,input,#export button,#downloadRecap')
 const controller=new AbortController()
 controls.forEach(c=>c.disabled=true)
 try{
 if(action==='sample'){
 const example=await fetch('/sample');if(!example.ok)throw Error('Sample missing. Paste a PGN to begin.')
 if(!replacePGN(await example.text(),true))return
 action='analyze'
 }
 const annotations=Object.fromEntries(options.map(c=>[c.id,c.checked]))
 if(action==='recap'){
  el('recapStatus').textContent='Preparing image…'
  const type=el('recapType').value
  const recap={summary:type!=='graph',graph:type!=='summary'}
  const res=await fetch('/recap',{method:'POST',headers:{'X-Quiet-Move':'desktop','Content-Type':'application/json'},body:JSON.stringify({pgn:el('pgn').value,grading,recap})})
  if(!res.ok)throw Error(await res.text())
  const saved=await saveFile(type==='graph'?'quiet-move-evaluation.png':'quiet-move-summary.png',await res.blob())
  el('recapStatus').textContent=saved?'PNG saved':'Save cancelled'
  return
 }
 const durations=action==='gif'?timing():{}
 const analyzed=options.some(c=>c.checked)||needsGrades(durations)
 const progress=analyzed?'Analyzing and rendering GIF…':'Rendering GIF…'
 const payload={pgn:el('pgn').value,grading}
 if(action==='gif'){
  gifMessage(progress)
  const cancel=el('cancelGIF')
  cancel.disabled=cancel.hidden=false
  cancel.onclick=()=>controller.abort()
  el('hint').textContent=progress
  Object.assign(payload,{size:+el('size').value,delay:Math.round(+el('delay').value*1000),annotations,timing:durations})
  Object.assign(payload,{from:+el('gifFrom').value,to:+el('gifTo').value,flip:el('gifView').value==='black',theme:el('gifTheme').value,smooth:el('smooth').checked})
 }else if(sample)payload.cacheOnly=true
 else return await analyzeGame(payload)
 const res=action==='gif'?await desktopStream('/gif',payload,controller.signal):await fetch('/'+action,{method:'POST',headers:{'X-Quiet-Move':'desktop','Content-Type':'application/json'},body:JSON.stringify(payload),signal:controller.signal})
 if(sample&&res.status===204)return
 if(!res.ok)throw Error(await res.text())
 if(action==='gif'){
 const reader=res.body.getReader(),chunks=[]
 let bytes=0
 while(true){
  const {done,value}=await reader.read()
  if(done)break
  chunks.push(value)
  bytes+=value.length
  gifMessage('Encoding GIF · '+(bytes/1048576).toFixed(1)+' MiB')
 }
 const blob=new Blob(chunks,{type:'image/gif'})
 const url=URL.createObjectURL(blob)
 try{
  const image=new Image()
  image.src=url
  await image.decode()
  controller.signal.throwIfAborted()
 }catch(error){
  URL.revokeObjectURL(url)
  throw Error('The GIF could not be previewed. Please try again.')
 }
 const save=el('save')
 if(save.href)URL.revokeObjectURL(save.href)
 save.href=url
 save.download=gifFilename(payload.pgn)
 save.hidden=false
 el('preview').src=url
 el('preview').hidden=false
 const seconds=Number(res.headers.get('X-Duration-Ms'))/1000
 gifMessage('GIF ready · '+seconds+' s per loop · '+el('size').value+' px board'+(analyzed?(res.headers.get('X-Cache')==='hit'?' · Cached analysis':' · New analysis saved'):''))
 }else report(await res.json(),res.headers.get('X-Cache')==='hit',sample)
 }catch(e){
  if(action==='recap')el('recapStatus').textContent=e.message
  else if(action==='gif')gifMessage(controller.signal.aborted?'Export cancelled.':e.message,!controller.signal.aborted)
  else message(e.message,true)
 }finally{el('cancelGIF').hidden=true;el('cancelGIF').onclick=null;hint();controls.forEach(c=>c.disabled=false)}
}
el('pgn').oninput=reset
el('sample').onclick=()=>run('sample')
el('render').onclick=()=>run('gif')
el('analyze').onclick=()=>run('analyze')
el('downloadRecap').onclick=()=>run('recap')
/* public games */
let setupTimer
async function engineStatus(action=''){
 clearTimeout(setupTimer)
 try{
  const res=await fetch('/status?action='+action,{method:'POST',headers:{'X-Quiet-Move':'desktop','Content-Type':'application/json'},body:'{}'})
  if(!res.ok)throw Error()
  const s=await res.json(),busy=s.State==='working',ready=s.State==='ready'
  el('engineInfo').textContent=ready?'Engine':busy?'Setting up…':'Engine offline'
  el('engineMessage').textContent=s.Message
  el('engineDetails').textContent=['Quiet Move '+(s.Version||'development'),'Desktop',
   s.Settings.threads+(s.Settings.threads===1?' thread · ':' threads · ')+s.Settings.hashMB+' MiB · '+(s.Settings.nodes?s.Settings.nodes.toLocaleString('en')+' nodes':s.Settings.milliseconds+' ms')+' per position',
   'Engine · '+s.Engine,'Cache · '+s.Cache].join('\n')
  el('cancelSetup').hidden=!busy
  el('retrySetup').hidden=ready||busy
  el('repairSetup').hidden=!s.Managed||ready||busy
  const notice=el('setupNotice')
  notice.textContent=[s.Notice,busy?s.Message:ready?'':'The engine is offline. Open Engine offline for details.',ready?'':'You can still edit PGNs and create GIFs with annotations off and fixed timing.'].filter(Boolean).join(' ')
  notice.hidden=!notice.textContent
  if(busy)setupTimer=setTimeout(()=>engineStatus(),750)
 }catch{el('engineMessage').textContent='Could not read engine status.'}
}
el('engineInfo').onclick=()=>{el('engineDialog').showModal();engineStatus()}
el('closeEngine').onclick=()=>el('engineDialog').close()
el('clearCache').onclick=async()=>{
 if(!confirm('Clear cached engine reports? Saved games and the engine will stay in place.'))return
 try{
  const res=await fetch('/status?action=clear',{method:'POST',headers:{'X-Quiet-Move':'desktop','Content-Type':'application/json'},body:'{}'})
  el('cacheInfo').textContent=res.ok?'Cache cleared. Saved games are unchanged.':await res.text()
 }catch{el('cacheInfo').textContent='Unable to reach Quiet Move.'}
}
for(const action of ['retry','cancel','repair'])el(action+'Setup').onclick=()=>engineStatus(action)
engineStatus()
run('sample')
