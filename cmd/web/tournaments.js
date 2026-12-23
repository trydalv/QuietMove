function tournamentBrowser(display,status){
 const schedule=el('schedule'),picker=el('roundPicker'),list=el('tours'),games=el('roundGames')
 const filter=el('boardFilter'),tabs=el('tourTabs')
 let events=[],view='live',round,selected,discovery,subscription,parse,refresh,tick,retry,redraw,mode
 const boards=new Map()
 let favorites=new Set()
 try{favorites=new Set(JSON.parse(localStorage.getItem('studioPlayers')||'[]'))}catch{}
 const node=(tag,text)=>{const n=document.createElement(tag);n.textContent=text;return n}
 const date=new Intl.DateTimeFormat(undefined,{month:'short',day:'numeric',hour:'numeric',minute:'2-digit'})
 function countdown(){
  for(const n of list.querySelectorAll('time')){
   const minutes=Math.ceil((Number(n.dataset.start)-Date.now())/60000)
   n.textContent=minutes<=0?'Awaiting broadcast':minutes>=1440?'In '+Math.floor(minutes/1440)+'d '+Math.floor(minutes%1440/60)+'h':minutes>=60?'In '+Math.floor(minutes/60)+'h '+minutes%60+'m':'In '+minutes+'m'
  }
 }
 function render(){
  for(const b of tabs.children)b.setAttribute('aria-pressed',b.dataset.view===view)
  list.replaceChildren()
  let rows=events.filter(e=>e.Status===view)
  if(!rows.length){
   list.append(node('p',({live:'No featured classical games live right now.',upcoming:'No upcoming classical rounds announced.',finished:'No recent classical results in this listing.'})[view]))
   if(view!=='live')return
   rows=events.filter(e=>e.Status==='upcoming')
   if(!rows.length)return
   list.append(node('strong','Up next'))
  }
  rows.sort((a,b)=>a.Status==='upcoming'?(a.StartsAt||Infinity)-(b.StartsAt||Infinity):a.Status==='finished'?b.FinishedAt-a.FinishedAt:b.Tier-a.Tier)
  for(const e of rows){
   const upcoming=e.Status==='upcoming'
   const row=document.createElement(upcoming?'article':'button')
   const stamp=e.FinishedAt||e.StartsAt
   row.append(node('strong',e.Name),node('span',[e.Round,e.TimeControl,stamp?date.format(stamp):''].filter(Boolean).join(' · ')))
   if(upcoming&&stamp){
    const time=node('time','')
    time.dataset.start=stamp
    row.append(time)
   }else if(!upcoming){
    row.onclick=()=>openRound(e)
    row.className=e.Status
   }
   list.append(row)
  }
  countdown()
 }
 async function discover(){
  discovery?.abort()
  discovery=new AbortController()
  const {signal}=discovery
  if(!events.length)list.replaceChildren(node('p','Checking Lichess broadcasts…'))
  try{
   const data=await publicGame('/tournaments',{},signal)
   if(signal.aborted)return
   events=data
   render()
  }catch(err){
   if(signal.aborted)return
   render()
   const again=node('button','Retry schedule')
   again.onclick=discover
   list.prepend(node('p',err.message),again)
  }
 }
 for(const b of tabs.children)b.onclick=()=>{view=b.dataset.view;render()}
 function playerKey(name){return name.toLowerCase().trim()}
 function star(name){
  const key=playerKey(name),on=favorites.has(key)
  const b=node('button',on?'★':'☆')
  b.className='playerStar'
  b.setAttribute('aria-pressed',on)
  b.setAttribute('aria-label','Favorite '+name)
  b.title=(on?'Remove favorite · ':'Favorite · ')+name
  b.onclick=()=>{
   if(on)favorites.delete(key)
   else favorites.add(key)
   try{localStorage.setItem('studioPlayers',JSON.stringify([...favorites]))}catch{}
   renderGames()
   games.scrollTop=0
  }
  return b
 }
 function renderGames(){
  if(!round||selected)return
  const q=filter.value.trim().toLowerCase()
  const all=[...boards.values()]
  const rows=all.filter(g=>[g.White,g.Black,g.Board].join(' ').toLowerCase().includes(q))
  const rank=g=>Number(favorites.has(playerKey(g.White))||favorites.has(playerKey(g.Black)))*4+Number(!g.done)*2+Number(g.peak>=2600)
  rows.sort((a,b)=>rank(b)-rank(a)||b.strength-a.strength||Number(a.Board)-Number(b.Board))
  el('roundDetail').textContent=[round.Round,all.filter(g=>!g.done).length+' in progress',all.length+' boards',mode].join(' · ')
  const content=document.createDocumentFragment()
  if(!rows.length)content.append(node('p',q?'No matching boards.':'Waiting for the first moves…'))
  for(const g of rows){
   const row=document.createElement('article'),b=document.createElement('button')
   b.className='pairing'
   for(const side of ['White','Black']){
    const line=node('span',g[side])
    line.className=side
    if(g[side+'Elo'])line.append(node('em',' '+g[side+'Elo']))
    b.append(line)
   }
   const score=node('strong',g.done?g.Result:'Live')
   if(g.Board)score.prepend(node('small','Board '+g.Board))
   b.append(score)
   b.onclick=()=>select(g)
   const flags=document.createElement('div')
   flags.append(star(g.White),star(g.Black))
   row.append(flags,b)
   content.append(row)
  }
  const scroll=games.scrollTop
  games.replaceChildren(content)
  games.scrollTop=scroll
 }
 filter.oninput=renderGames
 async function select(g){
  parse?.abort()
  parse=new AbortController()
  const {signal}=parse
  selected=g.id
  try{
   const next=await publicGame('/spectate',{pgn:g.pgn},signal)
   if(signal.aborted)return
   display(next,[round.Round,g.Board?'Board '+g.Board:'',mode].filter(Boolean).join(' · '),{round,id:g.id,analysisID:g.analysisID,pgn:g.pgn})
  }catch(err){
   if(signal.aborted)return
   if(el('viewer').open){
    selected=null
    renderGames()
    status.textContent=err.message
   }else el('liveStatus').textContent=err.message
  }
 }
 function update(pgn,analysisID){
  const g=Object.fromEntries([...pgn.matchAll(/^\[(\w+) "([^"]*)"\]/gm)].map(m=>[m[1],m[2]]))
  if(!g.White||!g.Black)return
  g.id=g.GameURL||g.Board||g.White+'|'+g.Black
  const previous=boards.get(g.id)
  if(previous?.pgn===pgn)return
  g.pgn=pgn
  g.analysisID=analysisID
  g.done=['1-0','0-1','1/2-1/2'].includes(g.Result)
  const ratings=[Number(g.WhiteElo)||0,Number(g.BlackElo)||0]
  g.peak=Math.max(...ratings)
  g.strength=ratings[0]+ratings[1]
  boards.set(g.id,g)
  if(g.id===selected)select(g)
  if(previous&&['White','Black','Result','WhiteElo','BlackElo','Board'].every(k=>previous[k]===g[k]))return
  if(!selected&&!redraw)redraw=setTimeout(()=>{redraw=null;renderGames()},100)
 }
 async function subscribe(stream){
  subscription?.abort()
  subscription=new AbortController()
  const {signal}=subscription
  const ongoing=round.Status==='live'
  let received=false,failed=false
  try{
   for await(const data of updates('/round',{id:round.ID,stream},signal)){
    if(signal.aborted)return
    received=true
    mode=ongoing?(stream?'Streaming':'15s refresh'):'Finished'
    update(data.pgn,data.analysisID)
   }
   if(signal.aborted)return
   if(!received&&!ongoing)mode='No games published'
  }catch(err){
   if(signal.aborted)return
   failed=true
   mode='Connection interrupted'
   if(!ongoing)status.textContent=err.message
   if(/rate limit/i.test(err.message)){
    mode='Retrying in 1 min'
    if(selected)el('liveStatus').textContent=mode
    retry=setTimeout(()=>subscribe(false),60000)
    renderGames()
    return
   }
  }
  if(ongoing&&received&&!failed&&boards.size&&[...boards.values()].every(g=>g.done)){
   mode='Finished'
  }else if(ongoing){
   mode=failed&&!stream?'Disconnected · retrying':'15s refresh'
   if(selected&&el('finishTools').hidden)el('liveStatus').textContent=round.Round+' · '+mode
   retry=setTimeout(()=>subscribe(false),stream&&!received?0:15000)
  }
  renderGames()
 }
 function leaveRound(){
  subscription?.abort()
  parse?.abort()
  clearTimeout(retry)
  clearTimeout(redraw)
  redraw=null
  selected=round=null
  boards.clear()
  games.replaceChildren()
  picker.hidden=true
  schedule.hidden=false
  status.textContent=''
 }
 function openRound(e){
  pauseSchedule()
  leaveRound()
  round=e
  mode='Connecting…'
  schedule.hidden=true
  picker.hidden=false
  filter.value=''
  el('roundTitle').textContent=e.Name
  renderGames()
  subscribe(e.Status==='live')
 }
 el('allTournaments').onclick=()=>{leaveRound();startSchedule()}
 function pauseSchedule(){
  clearInterval(refresh)
  clearInterval(tick)
  discovery?.abort()
 }
 function close(){
  pauseSchedule()
  leaveRound()
 }
 function open(){
  close()
  view='live'
  el('manualLink').open=false
  startSchedule()
 }
 function startSchedule(){
  pauseSchedule()
  if(events.length)render()
  discover()
  refresh=setInterval(discover,300000)
  tick=setInterval(countdown,30000)
 }
 function back(){
  parse?.abort()
  selected=null
  if(round)renderGames()
  else {open();el('manualLink').open=true;el('matchID').select()}
 }
 function resume(source){
  if(round?.ID!==source.round.ID)openRound(source.round)
  selected=source.id
  if(boards.has(selected))select(boards.get(selected))
 }
 return {open,close,back,resume}
}
