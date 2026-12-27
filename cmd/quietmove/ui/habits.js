// Shows which mistakes a player repeats. The shared core does the counting, so
// that every version of the app gives the same answer.
const habits=(()=>{
 const info=el('habitsInfo'),list=el('habitList'),rest=el('habitsRest'),update=el('updateReviews')
 let latest=0,running,problem=''
 // What the core needs from a review, and the names to show for it.
 function collect(data,side){
  const names=new Map(),moves=[]
  data.positions.forEach((p,ply)=>{
   const r=p.review
   if(!r||!(r.expectedPointsLost>0))return
   const {kind,slip,theme,piece}=r.cause||{}
   moves.push({ply,opponent:r.side!==side,loss:r.expectedPointsLost,cause:r.cause?{kind,slip,theme,piece}:null})
   names.set(ply,{move:p.after,reason:r.reason})
  })
  return {counted:{reasonVersion:data.reasonVersion||0,moves},names}
 }
 const plural=(n,one)=>n===1?'1 '+one:n+' '+one+'s'
 function card(habit,total,top,games,{restore,practice}){
  const box=document.createElement('details'),head=document.createElement('summary')
  const title=document.createElement('strong'),numbers=document.createElement('span'),bar=document.createElement('i')
  title.textContent=habit.title
  numbers.textContent=(habit.count===1?'Once':plural(habit.count,'time'))+' in '+habit.games+' of '+plural(total,'game')+' · Opponents '+habit.opponent
  bar.style.width=Math.max(2,100*habit.cost/top)+'%'
  head.append(title,numbers,bar)
  const row=document.createElement('div'),detail=document.createElement('span'),train=document.createElement('button')
  row.className='row'
  detail.textContent=habit.detail||''
  train.textContent='Practice '+plural(habit.count,'position')
  const failed=()=>info.textContent='Could not reopen this review.'
  train.onclick=()=>practice(habit.moves.map(m=>({item:games[m.game].item,ply:m.ply}))).catch(failed)
  row.append(detail,train)
  box.append(head,row)
  for(const m of habit.moves){
   const game=games[m.game],b=document.createElement('button'),why=document.createElement('span')
   const {move,reason}=game.habits.names.get(m.ply)
   b.textContent=move+' · vs '+game.opponent
   why.textContent=reason||''
   b.append(why)
   b.onclick=()=>restore(game.item,m.ply).catch(failed)
   box.append(b)
  }
  return box
 }
 async function draw(games,actions){
  const turn=++latest
  list.replaceChildren()
  rest.textContent=''
  update.hidden=true
  let found
  try{found=await publicGame('/habits',{games:games.map(g=>g.habits.counted)})}
  catch{if(turn===latest)info.textContent='Could not count the mistakes in these games.';return}
  if(turn!==latest)return
  const repeated=found.habits.filter(h=>h.repeated),rare=found.habits.filter(h=>!h.repeated)
  const top=Math.max(...found.habits.map(h=>h.cost))
  const add=(habit,to)=>to.append(card(habit,found.games,top,games,actions))
  if(!found.games)info.textContent='These games were reviewed before Quiet Move explained mistakes.'
  else info.textContent=(repeated.length?'Mistakes that return, the most expensive first.':'No mistake returns in '+plural(found.games,'game')+' so far.')+
   (found.games<10?' About ten games give a clearer picture.':'')
  for(const habit of repeated)add(habit,list)
  if(rare.length){
   const box=document.createElement('details'),head=document.createElement('summary')
   box.className='rare'
   head.textContent='Less often · '+rare.length
   box.append(head)
   for(const habit of rare)add(habit,box)
   list.append(box)
  }
  if(found.games)rest.textContent=found.explained+' of '+plural(found.costly,'costly move')+' '+(found.explained===1?'has':'have')+' a proven reason, and only those count.'+
   (found.unclear?' '+found.unclear+' of them lost material without a clear pattern.':'')
  if(problem)info.textContent=problem
  problem=''
  if(found.outdated.length){
   update.hidden=false
   update.textContent='Update '+plural(found.outdated.length,'older review')
   update.onclick=()=>renew(found.outdated.map(i=>games[i].item),actions)
  }
 }
 async function renew(items,{renew,refresh}){
  if(running){running.abort();return}
  const controller=running=new AbortController()
  try{
   await renew(items,(n,part)=>update.textContent='Updating '+n+' of '+items.length+(part?' · '+part:'')+' · Stop',controller.signal)
  }catch(e){if(!controller.signal.aborted)problem=e.message}
  running=null
  await refresh()
 }
 el('library').addEventListener('close',()=>running?.abort())
 return {collect,draw}
})()
