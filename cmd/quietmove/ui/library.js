// Opening keys include only legally capturable en passant targets.
function bookKey(p){return p.fen.split(' ',3).join(' ')+(p.ep?' '+p.ep:'')}
const openingBook=new Map()
for(const [key,code,name] of [/* opening positions */])
 openingBook.set(key,{code,name})

function identifyOpening(data){
 const key=bookKey
 const positions=data.positions
 if(key(positions[0])!=='rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq')return null
 let match=null
 const seen=new Set()
 for(let ply=1;ply<positions.length&&ply<=50;ply++){
  const position=key(positions[ply])
  if(seen.has(position))continue
  seen.add(position)
  const entry=openingBook.get(position)
  if(entry)match={...entry,ply,title:entry.code+' · '+entry.name}
 }
 return match
}

// Keep lightweight search records separate from the full game reports.
const library=(()=>{
 const dialog=el('library'),save=el('saveGame'),notice=el('storageNotice')
 let dbPromise,current,items=[],favorites=false,historyPromise
 const knownOpenings=new Map(),savedGames=new Map()
 const normalize=pgn=>pgn.trim().replaceAll('\r\n','\n')
 // Older library records have only the original PGN Opening tag. Enrich them
 // in memory so opening search works without rewriting a user's saved games.
 // Keep annotations, tags (including FEN) and grading. Normalize only
 // formatting outside comments so an annotated PGN is never discarded.
 function canonical(pgn){
  const tags=[],moves=[]
  for(const token of normalize(pgn).match(/\[\w+\s+"(?:[^"\\]|\\.)*"\s*\]|\{[^}]*\}|;[^\n]*|[^\s{;]+/g)||[]){
   if(token.startsWith('[')){tags.push(token);continue}
   const move=token.replace(/^\d+\.+/,'')
   if(move&&move!=='...')moves.push(move)
  }
  return JSON.stringify([tags.sort(),moves])
 }
 function identity(id){
  const [pgn,grading]=JSON.parse(id)
  return JSON.stringify([canonical(pgn),grading])
 }
 async function backup(){
  const records=[]
  await transaction('readonly',(games,reviews)=>{
   const req=games.openCursor()
   req.onsuccess=()=>{
    const cursor=req.result
    if(!cursor)return
    const meta=cursor.value,read=reviews.get(meta.id)
    read.onsuccess=()=>{records.push({meta,record:read.result});cursor.continue()}
   }
  })
  return {format:'quiet-move-library',version:1,records}
 }
 async function validateBackup(file){
  if(file?.format!=='quiet-move-library'||file.version!==1||!Array.isArray(file.records))throw Error('Unsupported backup.')
  const seen=new Set()
  for(const {meta,record} of file.records){
   const {data,pgn}=record
   const [original,grading]=JSON.parse(meta.id)
   if(typeof pgn!=='string'||canonical(pgn)!==canonical(original)||!Number.isFinite(meta.time)||
      !['objective','rating'].includes(meta.mode)||data.grading.mode!==meta.mode||
      JSON.stringify(data.grading)!==JSON.stringify(grading)||!data.game||!data.summary.white||!data.summary.black||
      !Array.isArray(data.positions)||data.positions.length!==data.summary.advantage.length||
      seen.has(meta.id))throw Error('Invalid review.')
   seen.add(meta.id)
   const positions=await publicGame('/validate',{pgn})
   if(positions.length!==data.positions.length||positions.some((p,i)=>{
    const saved=data.positions[i]
    return saved.fen!==p.fen||saved.played!==p.played||!Number.isFinite(saved.value)||
     !['mate','cp'].includes(saved.unit)||!Array.isArray(saved.wdl)||saved.wdl.length!==3||
     (i>0&&typeof saved.review?.label!=='string')
   }))throw Error('Review does not match PGN.')
  }
 }
 async function merge(file){
  await validateBackup(file)
  let added=0
  await transaction('readwrite',(games,reviews)=>{
   const keys=games.getAllKeys()
   keys.onsuccess=()=>{
    const known=new Set(keys.result.map(identity))
    for(const {meta,record} of file.records){
     const key=identity(meta.id)
     if(known.has(key))continue
     known.add(key)
     games.add(meta)
     reviews.add(record,meta.id)
     added++
    }
   }
  })
  historyPromise=null
  return added
 }
 const backupStatus=el('backupStatus')
 el('backup').onclick=async()=>{
  try{
   const file=await backup()
   const name='quiet-move-library-'+new Date().toISOString().slice(0,10)+'.json'
   if(!await saveFile(name,new Blob([JSON.stringify(file)],{type:'application/json'}))){
    backupStatus.textContent='Save cancelled'
    return
   }
   backupStatus.textContent=file.records.length+' reviews exported. Keep the backup private.'
  }catch{backupStatus.textContent='Could not export this library.'}
 }
 el('restoreBackup').onclick=()=>el('backupFile').click()
 el('backupFile').onchange=async e=>{
  const file=e.target.files[0]
  if(!file)return
  e.target.value=''
  el('restoreBackup').disabled=true
  backupStatus.textContent='Checking reviews…'
  try{
   const data=JSON.parse(await file.text())
   const added=await merge(data)
   backupStatus.textContent=added+' imported · '+(data.records.length-added)+' already saved'
   items=await metadata()
   render()
  }catch{backupStatus.textContent='Import failed. Check the backup version, game data and available local storage.'}
  finally{el('restoreBackup').disabled=false}
 }
 // Names whose games were imported, the latest first.
 function imported(){
  try{return JSON.parse(localStorage.getItem('quiet.names'))||[]}catch{return []}
 }
 function remember(name){
  const key=name.toLowerCase()
  try{localStorage.setItem('quiet.names',JSON.stringify([key,...imported().filter(other=>other!==key)].slice(0,10)))}catch{}
 }
 function countNames(games){
  savedGames.clear()
  for(const name of games.flatMap(g=>[g.white,g.black])){
   const key=name?.trim().toLowerCase()
   savedGames.set(key,(savedGames.get(key)||0)+1)
  }
 }
 // The user is the player whose games were imported. Between two such players,
 // or without one, it is the player with more saved games.
 function side(game){
  const names=imported()
  const [white,black]=[game.white,game.black].map(name=>{
   const key=name?.trim().toLowerCase()
   if(!key||key==='?')return [0,0,0]
   const at=names.indexOf(key)
   return [at<0?0:1,savedGames.get(key)||0,-at]
  })
  const i=white.findIndex((value,i)=>value!==black[i])
  return i<0?'':white[i]>black[i]?'White':'Black'
 }
 async function metadata(){
  const games=await transaction('readonly',store=>store.getAll())
  countNames(games)
  const missing=games.filter(g=>!g.indexedOpening&&!knownOpenings.has(g.id))
  if(missing.length)await transaction('readonly',(_,reviews)=>{
   for(const g of missing){
    const lookup=reviews.get(g.id)
    lookup.onsuccess=()=>{
     const data=lookup.result?.data
     if(data?.positions?.length)knownOpenings.set(g.id,identifyOpening(data)?.title||g.opening)
    }
   }
  })
  for(const g of games)if(knownOpenings.has(g.id))g.opening=knownOpenings.get(g.id)
  return games.sort((a,b)=>b.time-a.time)
 }
 async function reviewed(){
  const latest=new Map()
  for(const g of await metadata()){
   const [pgn]=JSON.parse(g.id)
   if(!latest.has(canonical(pgn)))latest.set(canonical(pgn),g)
  }
  return pgn=>latest.get(canonical(pgn))
 }
 // A repeated position or multiple grading passes must not inflate game counts.
 async function history(){
  if(!historyPromise)historyPromise=(async()=>{
   const index=new Map(),seenGames=new Set()
   await transaction('readonly',(_,reviews)=>{
    const req=reviews.openCursor()
    req.onsuccess=()=>{
     const cursor=req.result
     if(!cursor)return
     const {pgn,data}=cursor.value
     const gameKey=canonical(pgn)
     if(!seenGames.has(gameKey)){
      seenGames.add(gameKey)
      const seenPositions=new Set()
      for(let i=0;i<Math.min(data.positions.length-1,50);i++){
       const key=bookKey(data.positions[i])
       if(seenPositions.has(key))continue
       seenPositions.add(key)
       const {played,after}=data.positions[i+1]
       if(!played)continue
       if(!index.has(key))index.set(key,new Map())
       const moves=index.get(key)
       if(!moves.has(played))moves.set(played,{move:played,san:after.replace(/^\d+\.+\s*/,''),total:0,white:0,draw:0,black:0})
       const line=moves.get(played)
       line.total++
       const result=data.game.result
       if(result==='1-0')line.white++
       if(result==='0-1')line.black++
       if(result==='1/2-1/2')line.draw++
      }
     }
     cursor.continue()
    }
   })
   return index
  })().catch(()=>{historyPromise=null;return new Map()})
  return historyPromise
 }
 function open(){
  if(!dbPromise)dbPromise=new Promise((resolve,reject)=>{
   const req=indexedDB.open('chess-studio',1)
   req.onupgradeneeded=()=>{
    req.result.createObjectStore('games',{keyPath:'id'})
    req.result.createObjectStore('reviews')
   }
   req.onsuccess=()=>resolve(req.result)
   req.onerror=()=>reject(req.error)
  })
  return dbPromise
 }
 async function transaction(mode,action){
  const db=await open()
  return new Promise((resolve,reject)=>{
   const tx=db.transaction(['games','reviews'],mode)
   const request=action(tx.objectStore('games'),tx.objectStore('reviews'))
   tx.oncomplete=()=>resolve(request?.result)
   tx.onabort=()=>reject(tx.error)
  })
 }
 function saved(value){
  save.disabled=value
  save.textContent=value?'✓ Saved':'Save game'
 }
 // The searchable summary of a review.
 function describe(pgn,data){
  const tag=key=>pgn.match(new RegExp('^\\s*\\['+key+'\\s+"([^"]*)"','m'))?.[1]||''
  const accuracy=side=>data.summary[side].accuracy==null?'—':data.summary[side].accuracy.toFixed(1)+'%'
  return {indexedOpening:true,white:data.game.white||'White',black:data.game.black||'Black',
   result:data.game.result,mode:data.grading.mode,date:tag('Date'),event:tag('Event'),opening:identifyOpening(data)?.title||tag('Opening'),
   accuracy:accuracy('white')+' / '+accuracy('black'),moves:data.positions.length-1}
 }
 // Saves a review. The same game with the same grading is replaced and keeps
 // its star.
 async function store(id,record,time=Date.now()){
  await transaction('readwrite',(games,reviews)=>{
   const all=games.getAllKeys()
   all.onsuccess=()=>{
    const key=identity(id)
    const target=all.result.includes(id)?id:all.result.find(other=>identity(other)===key)||id
    const existing=games.get(target)
    existing.onsuccess=()=>games.put({id:target,...describe(record.pgn,record.data),time,favorite:existing.result?.favorite||false})
    reviews.put(record,target)
   }
  })
  historyPromise=null
 }
 // Jobs for the queue. Imported games keep the order they were listed in.
 function newJobs(pgns){
  const now=Date.now()
  return pgns.map((text,i)=>{
   const pgn=normalize(text)
   return {pgn,grading:{mode:'objective'},store:data=>store(JSON.stringify([pgn,data.grading]),{pgn,data,white:'',black:''},now-i)}
  })
 }
 // An updated review keeps its place, and a game removed meanwhile stays removed.
 function updateJobs(list){
  return list.map(({id})=>{
   const [pgn,grading]=JSON.parse(id)
   return {pgn,grading,store:async data=>{
    await transaction('readwrite',(games,reviews)=>{
     const meta=games.get(id),old=reviews.get(id)
     old.onsuccess=()=>{
      if(!meta.result||!old.result)return
      games.put({...meta.result,...describe(old.result.pgn,data)})
      reviews.put({...old.result,data},id)
     }
    })
    historyPromise=null
   }}
  })
 }
 async function review(data,sample,stored,storedID){
  const pgn=normalize(el('pgn').value)
  const id=storedID||JSON.stringify([pgn,data.grading])
  current=id
  notice.hidden=true
  saved(stored)
  const record={pgn,data,white:el('whiteElo').value,black:el('blackElo').value}
  save.onclick=async()=>{
   save.disabled=true
   save.textContent='Saving…'
   try{
    await store(id,record)
    markSaved(pgn)
    if(current===id){saved(true);notice.hidden=true}
   }catch{
    if(current!==id)return
    saved(false)
    notice.textContent='Unable to save in Quiet Move. Your current review is still available.'
    notice.hidden=false
   }
  }
  if(stored)return
  if(!sample)return save.onclick()
  try{
   const existing=await transaction('readonly',games=>games.get(id))
   if(current===id&&existing)saved(true)
  }catch{}
 }
 function button(text,fn){
  const b=document.createElement('button')
  b.textContent=text
  b.onclick=async()=>{
   try{await fn()}catch{el('libraryCount').textContent='Could not access this game. Please try again.'}
  }
  return b
 }
 // Opens a saved game, seen from the given side or else from the user's.
 async function restore({item,ply=0,side},source=dialog){
  const record=await transaction('readonly',(_,reviews)=>reviews.get(item.id))
  if(!record)throw Error('Missing review')
  if(!replacePGN(record.pgn,true))return
  source.close()
  el('mode').value=item.mode
  el('ratings').hidden=item.mode!=='rating'
  el('whiteElo').value=record.white
  el('blackElo').value=record.black
  report(record.data,true,false,true,item.id,side)
  if(ply){
   el('cursor').value=ply
   el('cursor').dispatchEvent(new Event('input'))
  }
  return true
 }
 function trainingKey(p){return 'quiet.practice.'+p.fen.split(' ',4).join(' ')}
 function progress(p){
  try{return JSON.parse(localStorage.getItem(trainingKey(p)))||{}}catch{return {}}
 }
 function schedule(p,success,hinted){
  if(!p.fen)return
  const old=progress(p)
  const streak=success&&!hinted?Math.min(5,(old.streak||0)+1):0
  const days=success?[1,2,4,7,14,30][streak]:0
  const due=Date.now()+(days?days*86400000:600000)
  try{localStorage.setItem(trainingKey(p),JSON.stringify({streak,due}))}catch{}
 }
 async function duePositions(){
  const games=new Map((await metadata()).map(g=>[g.id,g]))
  const due=new Map(),now=Date.now()
  await transaction('readonly',(_,reviews)=>{
   const req=reviews.openCursor()
   req.onsuccess=()=>{
    const cursor=req.result
    if(!cursor)return
    const item=games.get(cursor.key)
    if(item){
     const ps=cursor.value.data.positions
     ps.forEach((p,i)=>{
      if(!i||!costlyGrades.includes(p.review?.label)||!ps[i-1].bestMove)return
      const key=trainingKey(ps[i-1]),when=progress(ps[i-1]).due||0
      if(when<=now&&(!due.has(key)||due.get(key).item.time<item.time))due.set(key,{item,ply:i,when})
     })
    }
    cursor.continue()
   }
  })
  return [...due.values()].sort((a,b)=>a.when-b.when||b.item.time-a.item.time)
 }
 // Goes through positions of different games one by one.
 async function practice(list){
  const target=list[0],left=list.slice(1)
  if(!await restore({...target,ply:0}))return
  el('train').startDue(target.ply,left.length?()=>practice(left):null,left.length)
  el('study').scrollIntoView({block:'start'})
 }
 el('duePractice').onclick=async()=>{
  const status=el('dueStatus')
  el('duePractice').disabled=true
  try{
   const list=await duePositions()
   if(!list.length){status.textContent='No positions due right now.';return}
   await practice(list)
  }catch{status.textContent='Could not load training positions.'}
  finally{el('duePractice').disabled=false}
 }
 function render(){
  const query=el('findGame').value.toLowerCase().trim().split(/\s+/)
  const matches=items.filter(g=>{
   const text=[g.white,g.black,g.event,g.date,g.opening,g.result].join(' ').toLowerCase()
   return (!favorites||g.favorite)&&query.every(term=>text.includes(term))
  })
  el('libraryCount').textContent=!items.length?'No saved games yet. Analyze a PGN or save the sample to get started.':
   matches.length?matches.length+' of '+items.length+' games · Most recent first':'No matching games.'
  const list=el('games')
  list.replaceChildren()
  for(const g of matches){
   const row=document.createElement('article')
   const star=button(g.favorite?'★':'☆',async()=>{
    const updated={...g,favorite:!g.favorite}
    await transaction('readwrite',games=>games.put(updated))
    g.favorite=updated.favorite
    render()
   })
   star.setAttribute('aria-label','Favorite '+g.white+' vs '+g.black)
   star.setAttribute('aria-pressed',g.favorite)
   const game=button(g.white+' vs '+g.black,()=>restore({item:g}))
   const detail=document.createElement('span')
   detail.textContent=[g.result==='*'?'':g.result,g.date||new Date(g.time).toLocaleDateString(),g.event,g.opening].filter(Boolean).join(' · ')
   const stats=document.createElement('span')
   stats.textContent=[g.mode==='rating'?'Rating-aware':'Objective',g.moves+' half-moves','Accuracy '+g.accuracy].join(' · ')
   game.append(detail,stats)
   const remove=button('Remove',async()=>{
    if(!confirm('Remove '+g.white+' vs '+g.black+' from this library? The engine cache will stay on disk.'))return
    await transaction('readwrite',(games,reviews)=>{games.delete(g.id);reviews.delete(g.id)})
    historyPromise=null
    knownOpenings.delete(g.id)
    if(current&&identity(current)===identity(g.id)){saved(false);cleanPGN=''}
    items=items.filter(item=>item.id!==g.id)
    render()
   })
   row.append(star,game,remove)
   list.append(row)
  }
 }
 el('openLibrary').onclick=async()=>{
  tab(false)
  dialog.showModal()
  el('findGame').value=''
  el('games').replaceChildren()
  el('libraryCount').textContent='Loading games…'
  try{
   items=await metadata()
   render()
  }catch{el('libraryCount').textContent='Local storage is unavailable.'}
 }
 el('closeLibrary').onclick=()=>dialog.close()
 el('findGame').oninput=render
 el('favorites').onclick=()=>{
  favorites=!favorites
  el('favorites').setAttribute('aria-pressed',favorites)
  render()
 }
 function tab(stats){
  el('gamesTab').setAttribute('aria-pressed',!stats)
  el('statsTab').setAttribute('aria-pressed',stats)
  el('savedGames').hidden=stats
  el('statistics').hidden=!stats
 }
 el('gamesTab').onclick=()=>tab(false)
 el('statsTab').onclick=async()=>{
  tab(true)
  await readStats()
 }
 async function readStats(){
  el('statsBody').hidden=true
  el('statsInfo').textContent='Reading saved reviews…'
  try{
   const latest=new Map()
   const byID=new Map(items.map(g=>[g.id,g]))
   // Reduce each review as the cursor visits it, keeping full PGNs out of the chart.
   await transaction('readonly',(_,reviews)=>{
    const req=reviews.openCursor()
    req.onsuccess=()=>{
     const cursor=req.result
     if(!cursor)return
     const item=byID.get(cursor.key)
     if(item){
      const record=cursor.value
      const key=canonical(record.pgn)
      if(!latest.has(key)||latest.get(key).time<item.time)
       latest.set(key,{time:item.time,rows:playerRows(item,record.data)})
     }
     cursor.continue()
    }
   })
   showStats([...latest.values()].sort((a,b)=>b.time-a.time).flatMap(g=>g.rows),{restore,practice,update:async list=>{
    await queue.add(updateJobs(list))
    items=await metadata()
    if(!el('statistics').hidden)await readStats()
   }})
  }catch{el('statsInfo').textContent='Could not read saved reviews.'}
 }
 async function showHabits(name){
  el('imports').close()
  try{localStorage.setItem('quiet.player',name.toLowerCase())}catch{}
  el('statsPlayer').replaceChildren()
  el('statsColor').value=''
  if(!dialog.open)await el('openLibrary').onclick()
  items=await metadata()
  await el('statsTab').onclick()
 }
 transaction('readonly',games=>games.getAll()).then(countNames,()=>{})
 return {review,history,reviewed,restore,backup,merge,schedule,duePositions,newJobs,showHabits,remember,side}
})()

// Use objective grades throughout so rating overrides cannot change the totals.
function playerRows(item,data){
 const rows=[]
 const opening=identifyOpening(data)
 for(const side of ['White','Black']){
  const key=side.toLowerCase()
  const name=data.game[key]?.trim()
  if(!name||name==='?')continue
  const opponent=side==='White'?item.black:item.white
  const outcome=item.result==='1/2-1/2'?'draw':
   ['1-0','0-1'].includes(item.result)?((item.result==='1-0')===(side==='White')?'win':'loss'):'unknown'
  const errors=[]
  data.positions.forEach((p,ply)=>{
   const r=p.review
   if(r?.side!==side)return
   const grade=r.objectiveLabel||r.label
   if(costlyGrades.includes(grade))
    errors.push({grade,ply,move:p.after,loss:r.expectedPointsLost,theme:r.cause?r.cause.theme:r.tactic?.name})
  })
  rows.push({item,name,side,opponent,outcome,errors,opening,accuracy:data.summary[key].accuracy,habits:habits.collect(data,side)})
 }
 return rows
}

function showStats(rows,actions){
 const {restore}=actions
 const player=el('statsPlayer'),color=el('statsColor'),info=el('statsInfo')
 const names=new Map(),played=new Map()
 for(const row of rows){
  const key=row.name.toLowerCase()
  names.set(key,row.name)
  played.set(key,(played.get(key)||0)+1)
 }
 // Start with whoever was selected last, or else the most frequent player.
 let previous=player.value
 try{previous=previous||localStorage.getItem('quiet.player')}catch{}
 if(!names.has(previous))previous=[...played].sort((a,b)=>b[1]-a[1])[0]?.[0]
 player.replaceChildren()
 for(const [key,name] of [...names].sort((a,b)=>a[0].localeCompare(b[0])))
  player.add(new Option(name,key))
 if(previous)player.value=previous
 player.disabled=color.disabled=!names.size
 function draw(){
  const seen=new Set()
  const games=rows.filter(g=>{
   if(g.name.toLowerCase()!==player.value||color.value&&g.side!==color.value)return false
   if(seen.has(g.item.id))return false
   seen.add(g.item.id)
   return true
  })
  el('statsBody').hidden=!games.length
  if(!games.length){
   info.textContent=names.size?'No saved games with this color.':'Save a review with player names in the PGN to see statistics.'
   return
  }
  const count=outcome=>games.filter(g=>g.outcome===outcome).length
  const scored=games.filter(g=>Number.isFinite(g.accuracy))
  const avg=scored.reduce((sum,g)=>sum+g.accuracy,0)/scored.length
  info.textContent='Objective grades · '+games.length+' unique game'+(games.length===1?'':'s')+(count('unknown')?' · '+count('unknown')+' without a result':'')
  const metrics=el('metrics')
  metrics.replaceChildren()
  for(const [label,value] of [['Avg. accuracy',scored.length?avg.toFixed(1)+'%':'—'],['Wins',count('win')],['Draws',count('draw')],['Losses',count('loss')]]){
   const cell=document.createElement('div'),number=document.createElement('strong')
   number.textContent=value
   cell.append(number,label)
   metrics.append(cell)
  }
  habits.draw(games,actions)
  const trend=el('trend'),moments=el('moments')
  trend.replaceChildren()
  moments.replaceChildren()
  function link(game,ply=0){
   const b=document.createElement('button')
   b.onclick=()=>restore({item:game.item,ply,side:game.side}).catch(()=>info.textContent='Could not reopen this review.')
   return b
  }
  for(const game of games.slice(0,12).reverse()){
   const b=link(game),bar=document.createElement('i')
   const score=game.accuracy==null?'—':game.accuracy.toFixed(1)+'%'
   b.title=game.side+' vs '+game.opponent+' · '+score+' · '+new Date(game.item.time).toLocaleDateString()
   b.setAttribute('aria-label',b.title)
   bar.style.height=(game.accuracy||0)+'px'
   b.append(score,bar)
   trend.append(b)
  }
  const families=new Map(),list=el('openingStats')
  list.replaceChildren()
  for(const game of games){
   const family=game.opening?.name.split(':')[0]||'Unclassified'
   if(!families.has(family))families.set(family,[])
   families.get(family).push(game)
  }
  for(const [family,group] of [...families].sort((a,b)=>b[1].length-a[1].length)){
   const recent=group[0],button=link(recent,recent.opening?.ply)
   const record=['win','draw','loss'].map(result=>group.filter(g=>g.outcome===result).length)
   const scores=group.map(g=>g.accuracy).filter(Number.isFinite)
   const accuracy=scores.length?(scores.reduce((a,b)=>a+b,0)/scores.length).toFixed(1)+'% avg. accuracy':''
   const detail=document.createElement('span')
   detail.textContent=[group.length===1?'1 game':group.length+' games',record.join(' / ')+' W / D / L',accuracy].filter(Boolean).join(' · ')
   button.textContent=family
   button.title='Open latest review · '+(recent.opening?.title||recent.opponent)
   button.append(detail)
   list.append(button)
  }
  const errors=games.flatMap(game=>game.errors.map(e=>({...e,game}))).sort((a,b)=>b.loss-a.loss)
  el('breakdown').textContent=costlyGrades.map(label=>label+' · '+errors.filter(e=>e.grade===label).length).join('     ')
  for(const e of errors.slice(0,6)){
   const b=link(e.game,e.ply)
   b.textContent=[e.move,e.grade,e.theme,'vs '+e.game.opponent].filter(Boolean).join(' · ')
   moments.append(b)
  }
  if(!errors.length)moments.textContent='No costly moves in these games.'
 }
 player.onchange=()=>{
  try{localStorage.setItem('quiet.player',player.value)}catch{}
  draw()
 }
 color.onchange=draw
 draw()
}
