async function publicGame(path,body,signal){
 const response=await fetch(path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body),signal})
 if(!response.ok)throw Error((await response.text()).trim())
 return response.json()
}
function loadPublic(dialog,pgn){
 if(!replacePGN(pgn))return
 dialog.close()
 el('pgn').focus()
 message('Game loaded. Choose Analyze game or create a GIF.')
}

/* tournaments */
/* live analysis */
function spectator(){
 const dialog=el('viewer'),status=el('liveStatus'),slider=el('cursor'),pickerStatus=el('pickerStatus')
 const results=el('results'),rows=el('rows'),history=el('history')
 const tours=tournamentBrowser(display,pickerStatus)
 const live=liveAnalysis()
 let request,timer,game,draw,source,prior,returning=false
 let frozen=false,pending
 function thaw(){
  frozen=false
  pending=null
  results.classList.remove('frozen')
  el('returnGame').textContent='Back to game'
 }
 function resume(){
  if(!frozen)return false
  const latest=pending
  thaw()
  if(latest)display(...latest)
  slider.value=slider.max
  draw(+slider.value,true)
  return true
 }
 el('exploreLive').onclick=()=>{
  if(!source?.round||!source.pgn||game.Positions[+slider.value].terminal)return
  frozen=true
  results.classList.add('frozen')
  el('returnGame').textContent='Return to latest'
  el('explore').click()
 }
 function stopManual(){clearTimeout(timer);request?.abort()}
 function stop(){
  stopManual()
  tours.close()
  if(!game)return
  thaw()
  leaveVariation()
  live.stop()
  game=null
  source=null
  results.classList.remove('broadcast')
  setColumns(false)
  el('broadcastInfo').hidden=el('broadcastBar').hidden=true
  history.open=prior.history
  el('study').classList.toggle('expanded',prior.expanded)
  el('replay').setAttribute('aria-label','Analysis board')
  el('clearFilters').hidden=true
  el('edit').hidden=el('results').hidden=true
  el('input').hidden=false
 }
 stopWatching=stop
 function restore(){
  const saved=prior
  stop()
  if(lastReview){
   report(lastReview,true,!saved.stored,saved.stored)
   slider.value=saved.ply
   slider.dispatchEvent(new Event('input'))
   setEditor(saved.editor)
  }
  el('status').textContent=saved.status
 }
 function browse(){
  if(frozen)leaveVariation()
  stopManual()
  returning=false
  pickerStatus.textContent=''
  dialog.showModal()
  if(game&&source.round)tours.back()
  else tours.open()
 }
 el('watch').onclick=el('changeMatch').onclick=browse
 el('stopWatch').onclick=()=>dialog.close()
 dialog.onclose=()=>{
  if(returning){returning=false;return}
  stopManual()
  if(game&&source.round)tours.resume(source)
  else{
   tours.close()
   if(game&&!game.PGN)followManual(source.key)
  }
 }
 el('stopFeed').onclick=restore
 el('catchUp').onclick=()=>{slider.value=slider.max;slider.dispatchEvent(new Event('input'))}
 function load(analyze){
  if(!game?.PGN)return
  if(!replacePGN(game.PGN))return
  if(analyze)run('analyze')
  else el('pgn').focus()
 }
 el('loadFinished').onclick=()=>load(false)
 el('analyzeFinished').onclick=()=>load(true)
 function playerBars(){
  const group=el('players')
  group.querySelectorAll('.player').forEach(b=>b.remove())
  for(const side of ['White','Black']){
   const key=side.toLowerCase(),name=document.createElement('span'),line=document.createElement('div')
   line.className='player'
   line.dataset.side=side
   name.className='name'
   const elo=game.Game[key+'Elo']
   name.textContent=(game.Game[key]||side)+(elo?' ('+elo+')':'')
   const captures=document.createElement('span'),clock=document.createElement('strong')
   captures.className='captures'
   captures.id=key+'Captures'
   clock.id=key+'Clock'
   clock.title='Recorded time after the last move'
   line.append(name,captures,clock)
   group.append(line)
  }
 }
 function setColumns(live){
  const head=rows.closest('table').tHead.rows[0]
  for(const [i,cell] of [...head.cells].entries()){
   cell.dataset.label??=cell.textContent
   cell.hidden=live&&i>2
   cell.textContent=live?['Move','Player','Clock'][i]||'':cell.dataset.label
  }
 }
 function position(i){
  el('exploreLive').hidden=!source.round||!source.pgn||!!game.Positions[i].terminal
  live.seek(i)
  const p=game.Positions[i],last=game.Positions.length-1
  const white=p.fen.split(' ')[1]==='w'
  for(const side of ['white','black']){
   const turn=white===(side==='white'),clock=el(side+'Clock')
   clock.textContent=game.Clocks?.[i-(turn?2:1)]||''
   clock.parentElement.classList.toggle('onMove',turn&&(!game.PGN||i<last))
  }
  el('catchUp').textContent=i===last?'Latest':'Latest +'+(last-i)
  el('readout').textContent=p.after
  el('liveHelp').textContent=game.PGN?'Review this completed game with Stockfish or load the PGN for export.':
   (white?'White':'Black')+' to move · Right-drag to draw arrows.'+(source.round?'':' Analysis unlocks when the game ends.')
 }
 function display(next,label,tour=null){
  const key=tour?tour.round.ID+'/'+tour.id:label
  const first=!game||source.key!==key
  if(frozen&&!first){
   pending=[next,label,tour]
   const count=next.Positions.length-game.Positions.length
   el('returnGame').textContent='Return to latest'+(count>0?' +'+count:' · updated')
   return
  }
  if(frozen){thaw();leaveVariation()}
  const oldPosition=game?.Positions[+slider.value]
  if(tour)stopManual()
  if(!game){
   if(results.hidden)lastReview=null
   prior={ply:slider.value,editor:!el('input').hidden,history:history.open,expanded:el('study').classList.contains('expanded'),stored:el('saveGame').disabled,status:el('status').textContent}
   leaveVariation()
   chartResize?.disconnect()
   results.hidden=false
   results.classList.add('broadcast')
   setColumns(true)
   el('input').hidden=el('edit').hidden=true
   el('study').classList.remove('expanded')
   el('broadcastBar').hidden=el('broadcastInfo').hidden=false
   history.open=true
   el('stopFeed').textContent=lastReview?'Back to review':'Back to editor'
  }
  if(dialog.open){
   returning=true
   dialog.close()
   window.scrollTo(0,0)
  }
  const follow=first||slider.value===slider.max
  source={...tour,key}
  game=next
  el('broadcastName').textContent=tour?.round.Name||'Lichess · '+label
  el('changeMatch').textContent=tour?'All boards':'Change game'
  status.textContent=game.PGN?'Finished · '+game.Game.result:tour?label:'Delayed · '+new Date().toLocaleTimeString()
  el('finishTools').hidden=!game.PGN
  el('broadcastOpening').textContent=identifyOpening({positions:game.Positions})?.title||''
  slider.max=game.Positions.length-1
  if(follow)slider.value=slider.max
  if(first){
   rows.replaceChildren()
   playerBars()
   draw=setupReplay(game.Positions.slice(),[],position,{pgn:()=>source.pgn,resume})
   slider.oninput=()=>{if(!frozen)draw(+slider.value)}
   rows.onclick=e=>{
    const row=e.target.closest('tr')
    if(row){slider.value=row.sectionRowIndex;slider.oninput()}
   }
  }else draw.refresh(game.Positions)
  while(rows.rows.length>game.Positions.length)rows.deleteRow(-1)
  game.Positions.forEach((p,i)=>{
   let row=rows.rows[i]
   if(!row){
    row=rows.insertRow()
    row.insertCell().append(document.createElement('button'))
    row.insertCell()
    row.insertCell()
   }
   row.cells[0].firstChild.textContent=p.after
   row.cells[1].textContent=i?(p.fen.split(' ')[1]==='w'?'Black':'White'):''
   row.cells[2].textContent=game.Clocks?.[i-1]||''
  })
  live.update(game,source,draw,first)
  const index=+slider.value
  if(first||oldPosition?.fen!==game.Positions[index].fen||index!==draw.current)draw(index,true)
  else position(index)
 }
 el('watchForm').onsubmit=e=>{
  e.preventDefault()
  const match=el('matchID').value.trim().match(/^(?:(?:https?:\/\/)?(?:www\.)?lichess\.org\/(?:game\/)?)?([a-zA-Z0-9]{8})(?:\/(?:white|black))?\/?(?:[?#].*)?$/)
  if(!match){pickerStatus.textContent='Enter a public Lichess game URL or eight-character ID.';return}
  followManual(match[1])
 }
 function followManual(id){
  stopManual()
  request=new AbortController()
  const {signal}=request
  pickerStatus.textContent='Connecting to Lichess…'
  async function poll(){
   try{
    const next=await publicGame('/live',{id},signal)
    if(signal.aborted)return
    if(dialog.open)tours.close()
    display(next,id)
    if(game.PGN)return
   }catch(err){
    if(signal.aborted)return
    const out=dialog.open?pickerStatus:status
    out.textContent=err.message
    if(dialog.open&&!err.message.startsWith('No playable'))return
    out.textContent+=' Retrying in one minute.'
    timer=setTimeout(poll,60000)
    return
   }
   timer=setTimeout(poll,15000)
  }
  poll()
 }
}
spectator()


function importGames(){
 const dialog=el('imports'),status=el('importStatus'),result=el('profileResult')
 const provider=el('provider'),player=el('username'),archive=el('archive'),list=el('publicList')
 const filter=el('filterPublic'),side=el('publicSide'),outcome=el('publicOutcome')
 const older=el('olderPublic')
 let nextBefore=0
 let findReview=()=>null,version=0
 function reviewLink(row){
  const item=findReview(row.pgn)
  row.querySelector('.reopen')?.remove()
  if(!item)return
  const reopen=document.createElement('button')
  reopen.className='reopen'
  reopen.textContent='Open review'
  reopen.title=[item.opening,item.mode==='rating'?'Rating-aware':'Objective',item.accuracy].filter(Boolean).join(' · ')
  reopen.onclick=()=>library.restore(item,0,dialog).catch(()=>status.textContent='Review unavailable. Select the game to load its PGN.')
  row.append(reopen)
 }
 async function refreshReviews(){
  const ticket=++version
  const lookup=await library.reviewed().catch(()=>()=>null)
  if(ticket!==version||!dialog.open)return
  findReview=lookup
  for(const row of list.children)reviewLink(row)
 }
 function clockLabel(value){
  const parts=value?.match(/^(\d+)(?:\+(\d+))?$/)
  if(!parts)return value
  const seconds=+parts[1]
  return (seconds%60===0?seconds/60+' min':seconds+' s')+(+parts[2]?' + '+parts[2]+' s':'')
 }
 function filterGames(resetScroll=true){
  let count=0
  const q=filter.value.trim().toLowerCase()
  for(const row of list.children){
   row.hidden=!row.dataset.search.includes(q)||
    !!side.value&&side.value!==row.dataset.side||
    !!outcome.value&&outcome.value!==row.dataset.outcome
   if(!row.hidden)count++
  }
  el('gameCount').textContent=list.children.length?count+' of '+list.children.length+' games':'No completed standard games found.'
  if(resetScroll)list.scrollTop=0
 }
 side.onchange=outcome.onchange=filter.oninput=()=>filterGames()
 let request
 function cancel(){
  request?.abort()
  el('searchPlayer').disabled=false
  status.textContent=''
  result.hidden=true
  list.replaceChildren()
 }
 el('profiles').onclick=()=>{
  dialog.showModal()
  refreshReviews()
  if(result.hidden)player.focus()
  else filter.focus({preventScroll:true})
 }
 el('closeImport').onclick=()=>dialog.close()
 dialog.onclose=()=>{
  request?.abort()
  el('searchPlayer').disabled=older.disabled=false
  status.textContent=''
 }
 provider.onchange=player.oninput=cancel
 older.onclick=()=>lookup('',nextBefore)
 archive.onchange=()=>lookup(archive.value)
 el('lookup').onsubmit=e=>{e.preventDefault();lookup('')}
 async function lookup(month,until=0){
  if(until)request?.abort()
  else cancel()
  const source=provider.value
  request=new AbortController()
  const {signal}=request
  status.textContent=until?'Loading older games…':'Looking up public games…'
  el('searchPlayer').disabled=older.disabled=true
  try{
   const p=await publicGame('/profile',{provider:source,player:player.value.trim(),month,until},signal)
   if(signal.aborted)return
   status.textContent=''
   result.hidden=false
   el('profileName').textContent=[p.Title,p.Username,p.Count.All?p.Count.All.toLocaleString()+' games':p.Followers?p.Followers.toLocaleString()+' followers':''].filter(Boolean).join(' · ')
   archive.replaceChildren()
   archive.hidden=!p.Months?.length
   for(const date of p.Months||[])archive.add(new Option(date,date))
   if(month)archive.value=month
   const games=p.Games||[]
   nextBefore=p.NextBefore
   older.hidden=!nextBefore
   el('publicFilters').hidden=!games.length&&!list.children.length
   if(!until)side.value=outcome.value=filter.value=''
   for(const pgn of games){
    const tags=Object.fromEntries([...pgn.matchAll(/^\[(\w+) "([^"]*)"\]/gm)].map(m=>[m[1],m[2]]))
    const row=document.createElement('article'),b=document.createElement('button'),detail=document.createElement('span')
    row.pgn=pgn
    const name=p.Username.toLowerCase()
    const color=['White','Black'].find(s=>tags[s]?.toLowerCase()===name)
    row.dataset.side=color||''
    row.dataset.outcome=!color?'':tags.Result==='1/2-1/2'?'Draw':(tags.Result==='1-0')===(color==='White')?'Win':'Loss'
    b.textContent=(tags.White||'White')+' vs '+(tags.Black||'Black')
    const utc=tags.UTCTime&&tags.UTCTime!=='??:??:??'?tags.UTCTime.slice(0,5)+' UTC':''
    const opening=tags.Opening||tags.ECO
    const sourceName=source==='chess'?'Chess.com':'Lichess'
    detail.textContent=[row.dataset.outcome,tags.Result,[tags.UTCDate||tags.Date,utc].filter(Boolean).join(' '),clockLabel(tags.TimeControl),opening&&opening!=='?'?sourceName+' · '+opening:''].filter(Boolean).join(' · ')
    row.dataset.search=[b.textContent,detail.textContent,tags.TimeControl,tags.ECO,tags.Event].join(' ').toLowerCase()
    b.append(detail)
    b.onclick=()=>{
     loadPublic(dialog,pgn)
     if(!dialog.open){
      list.querySelector('[aria-current]')?.removeAttribute('aria-current')
      b.setAttribute('aria-current','true')
     }
    }
    row.append(b)
    reviewLink(row)
    list.append(row)
   }
   filterGames(!until)
  }catch(e){if(!signal.aborted)status.textContent=e.message}
  finally{if(!signal.aborted)el('searchPlayer').disabled=older.disabled=false}
 }
}
importGames()
