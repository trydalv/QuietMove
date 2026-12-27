async function publicGame(path,body,signal){
 const response=await fetch(path,{method:'POST',headers:{'X-Quiet-Move':'desktop','Content-Type':'application/json'},body:JSON.stringify(body),signal})
 if(!response.ok)throw Error((await response.text()).trim())
 return response.json()
}
function loadPublic(dialog,pgn){
 if(!replacePGN(pgn))return
 dialog.close()
 el('pgn').focus()
 message('Game loaded. Choose Analyze game or create a GIF.')
}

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
