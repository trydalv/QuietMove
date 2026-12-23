let branchesPromise
// The replay cursor stays at the selected PGN row. The variation has its
// own timeline and an abortable search for the currently displayed node.
function setupVariation({board,tiles,men,positions,frames,paint,place,values,orientSquare,current,restore,getPGN}){
 const status=el('lineStatus'),promotion=el('promotion')
 let trail=[],index=0,base=0,waiting=false,returnFocus
 let selected=-1,drag=null,queued=null
 const node=()=>trail[index]
 const practice=setupPractice(positions,button,enter,exit,clear,replayChoice,resetChoice)
 let choice=null,choiceTimer
 function resetChoice(){
  clearTimeout(choiceTimer)
  choice=null
 }
 // Keep the solution node intact so an in-flight search can still finish.
 function replayChoice(played){
  resetChoice()
  clear()
  const target=played?{p:positions[base+1],frame:frames[base+1],advantage:values[base+1]}:node()
  choice=trail[0]
  redraw()
  const playTarget=()=>{choice=target;redraw()}
  if(matchMedia('(prefers-reduced-motion: reduce)').matches)playTarget()
  else choiceTimer=setTimeout(playTarget,260)
 }
 const frame=()=>node()?.frame||frames[current()]
 const position=()=>node()?.p||positions[current()]
 const name=sq=>'abcdefgh'[sq%8]+(8-Math.floor(sq/8))
 const tile=sq=>tiles[orientSquare(sq)]
 const ours=sq=>{
  const kind=frame().board[sq]?.kind
  return kind&&(kind===kind.toUpperCase())===(position().fen.split(' ')[1]==='w')
 }
 function button(label,fn){
  const b=document.createElement('button')
  b.textContent=label
  b.onclick=fn
  return b
 }
 function enter(start,move){
  if(!trail.length)returnFocus=document.activeElement
  resetChoice()
  const rewind=practice.active&&practice.locked&&index>0
  clear()
  base=start
  index=0
  const p=positions[base]
  trail=[{p:{...p},frame:frames[base],advantage:values[base]}]
  if(!practice.active)boardMode.set(boardMode.live?'snapshot':'explore')
  el('origin').textContent=(base?'After '+p.after:'From the starting position')+
   (positions[base+1]?' · Game continued with '+positions[base+1].after:'')
  redraw()
  load(move,rewind)
  if(!practice.active&&returnFocus?.tagName==='BUTTON')board.focus({preventScroll:true})
 }
 function exit(){
  resetChoice()
  if(!trail.length&&!practice.active)return
  const focus=practice.active?el('train'):returnFocus
  const hadTrail=trail.length>0
  if(!boardMode.frozen)boardMode.set(boardMode.live?'broadcast':'review')
  else boardMode.cancel()
  clear()
  trail=[]
  waiting=false
  if(hadTrail)restore()
  if(focus?.isConnected&&focus!==document.body&&!document.querySelector('dialog[open]'))focus.focus({preventScroll:true})
 }
 el('explore').onclick=()=>enter(current())
 el('showReply').onclick=()=>enter(current(),positions[current()].bestMove)
 el('tryBest').onclick=()=>enter(current()-1,positions[current()-1].bestMove)
 el('returnGame').onclick=exit
 el('retrySearch').onclick=()=>load()
 el('deepSearch').onclick=()=>load(null,false,true)
 el('keepLine').onclick=()=>{
  const line=trail.slice(1,index+1).map(v=>v.p.after).join(' ')
  if(line&&el('savedLines').saveLine(base,line))el('keepLine').textContent='Variation saved'
  else el('keepLine').textContent='Could not save variation'
 }
 function seek(i){
  if(practice.active)return
  if(i<0||i>=trail.length)return
  boardMode.cancel()
  clear()
  waiting=false
  index=i
  redraw()
  if(!node().lines&&!node().p.terminal)load()
 }
 function play(move){
  if(practice.active&&index)return
  if(waiting||!node()?.p.legal?.includes(move))return
  clear()
  if(trail[index+1]?.p.played===move)seek(index+1)
  else load(move)
 }
 function redraw(){
  const {p,frame,advantage}=choice||node()
  paint(p,frame,advantage,index,trail.length-1)
  if(practice.active){
   practice.render(node(),index)
   if(practice.locked&&index&&choice!==trail[0]&&!el('comparison').hidden){
    el('current').textContent=p.after
    board.setAttribute('aria-label','Practice · '+p.after)
   }
   return
  }
  const path=el('path')
  el('keepLine').disabled=!index
  el('keepLine').textContent='Save variation'
  path.replaceChildren()
  trail.forEach(({p},i)=>{
   const b=button(i?p.after:'Start',()=>seek(i))
   if(i===index)b.setAttribute('aria-current','step')
   path.append(b)
  })
  const active=path.children[index]
  path.scrollTop=active.offsetTop
  drawBook(p)
  drawLines()
 }
 let savedSource=false,bookSequence=0
 async function drawBook(p){
  const sequence=++bookSequence
  const panel=el('bookPanel'),moves=el('bookMoves')
  panel.hidden=true
  if(!p.legal?.length)return
  try{
   branchesPromise??=fetch('/branches').then(res=>res.json()).catch(()=>{branchesPromise=null;return {}})
   const [book,history]=await Promise.all([branchesPromise,library.history()])
   if(sequence!==bookSequence||node()?.p!==p||practice.active||!board.isConnected||el('variation').hidden)return
   const key=bookKey(p)
   const entries=Object.values(book[key]||{}).filter(b=>p.legal.includes(b.Move)).sort((a,b)=>b.Count-a.Count)
   const saved=[...(history.get(key)?.values()||[])].filter(b=>p.legal.includes(b.move)).sort((a,b)=>b.total-a.total)
   if(!entries.length&&!saved.length)return
   el('bookName').textContent=openingBook.get(key)?.name||'Opening explorer'
   el('bookSources').hidden=!entries.length||!saved.length
   function display(useSaved){
    el('bookSource').setAttribute('aria-pressed',!useSaved)
    el('savedSource').setAttribute('aria-pressed',useSaved)
    moves.replaceChildren()
    moves.scrollTop=0
    el('bookDetail').textContent=useSaved?'Saved games · White wins / draws / Black wins':'Counts show opening lines in the book.'
    if(useSaved&&!entries.length)el('bookName').textContent=openingBook.get(key)?.name||'Saved games'
    for(const entry of useSaved?saved:entries){
     const san=entry.san||entry.SAN
     const b=button(san,()=>play(entry.move||entry.Move))
     const n=document.createElement('small')
     n.textContent=useSaved?' '+entry.total+' · '+[entry.white,entry.draw,entry.black].join('/'):' '+entry.Count
     b.append(n)
     b.title='Play '+san+' · '+(useSaved?entry.total+' saved · '+entry.white+' White wins, '+entry.draw+' draws, '+entry.black+' Black wins':entry.Count+' book lines')
     b.setAttribute('aria-label',b.title)
     moves.append(b)
    }
   }
   el('bookSource').onclick=()=>display(savedSource=false)
   el('savedSource').onclick=()=>display(savedSource=true)
   display(saved.length>0&&(savedSource||!entries.length))
   panel.hidden=false
  }catch{panel.hidden=true}
 }
 function drawLines(){
  const {p,lines}=node()
  el('deepSearch').disabled=!!p.terminal
  el('retrySearch').hidden=true
  el('toMove').textContent=p.terminal?p.terminal[0].toUpperCase()+p.terminal.slice(1):(p.fen.split(' ')[1]==='w'?'White':'Black')+' to move'
  el('lineDepth').textContent=lines?'Stockfish · Depth '+lines[0].depth:''
  status.textContent=p.terminal?'End of variation. Step back to explore another move.':lines?'Evaluation for White':'Evaluating…'
  const list=el('lines')
  list.replaceChildren()
  for(const line of lines||[]){
   const b=button('',()=>play(line.move))
   const score=document.createElement('strong'),first=document.createElement('b'),rest=document.createElement('span')
   score.textContent=scoreText(line)
   first.textContent=line.san[0]
   rest.textContent=line.san.slice(1).join('  ')
   b.title='Play '+line.san[0]
   b.append(score,first,rest)
   list.append(b)
  }
 }
 async function load(move,rewind=false,deep=false){
  const controller=boardMode.search()
  waiting=!!move
  if(practice.active&&move&&!practice.locked)el('feedback').textContent='Checking your move…'
  // Let the attempted move finish reversing before playing the solution.
  if(rewind&&!matchMedia('(prefers-reduced-motion: reduce)').matches){
   await new Promise(resolve=>setTimeout(resolve,300))
   if(controller.signal.aborted)return
  }
  const moves=trail.slice(1,index+1).map(v=>v.p.played)
  if(move)moves.push(move)
  const payload={pgn:getPGN(),ply:base,moves,legalOnly:practice.active&&!move,deep}
  el('retrySearch').hidden=true
  status.textContent=deep?'Searching deeper…':move?'Playing move…':'Evaluating…'
  try{
   for await(const update of updates('/variation',payload,controller.signal)){
    if(controller.signal.aborted)return
    if(update.fen){
     waiting=false
     if(move){
      const next=snapshots([update],node().frame)[0]
      trail.length=index+1
      trail.push({p:update,frame:next})
      index++
      if(update.terminal)node().advantage=update.terminal==='checkmate'?(update.fen.split(' ')[1]==='b'?1:-1):0
      redraw()
     }else{
      Object.assign(node().p,update)
      if(!practice.active){drawBook(node().p);if(!deep)drawLines()}
      highlight()
      if(queued!==null){const to=queued;queued=null;drop(to)}
      if(practice.active)return
     }
     if(payload.legalOnly)return
    }else if(update.lines){
     node().lines=update.lines
     node().tactic=update.tactic
     node().advantage=update.advantage
     const {unit,value}=update.lines[0]
     Object.assign(node().p,{unit,value})
     if(practice.active){redraw();return}
     drawLines()
     if(!drag){paint(node().p,node().frame,node().advantage,index,trail.length-1);highlight()}
    }
   }
   if(!controller.signal.aborted&&!node().lines&&!node().p.terminal)throw Error('Search interrupted.')
  }catch(e){
   if(controller.signal.aborted)return
   waiting=false
   if(practice.active){practice.error(e.message);return}
   status.textContent=e.message
   el('retrySearch').hidden=false
  }
 }
 function highlight(){
  for(const t of tiles){
   t.classList.remove('picked','legal','take')
   t.setAttribute('aria-pressed','false')
  }
  if(selected<0)return
  tile(selected).classList.add('picked')
  tile(selected).setAttribute('aria-pressed','true')
  for(const move of position().legal||[]){
   if(squareIndex(move)!==selected)continue
   const to=squareIndex(move.slice(2))
   tile(to).classList.add(frame().board[to]?'take':'legal')
  }
 }
 function drop(to){
  if(selected<0)return
  if(!position().legal){queued=to;return}
  const pair=name(selected)+name(to)
  const matches=position().legal.filter(m=>m.startsWith(pair))
  selected=-1
  highlight()
  if(matches.length===1)play(matches[0])
  if(matches.length>1){
   promotion.returnValue=''
   promotion.onclose=()=>{if(promotion.returnValue)play(pair+promotion.returnValue)}
   promotion.showModal()
  }
 }

 // Pointer coordinates are converted back to the same a8-first square
 // indices used by snapshots, including when the board is flipped.
 function square(e){
  const r=board.getBoundingClientRect()
  const x=Math.floor(8*(e.clientX-r.left)/r.width),y=Math.floor(8*(e.clientY-r.top)/r.height)
  return x<0||x>7||y<0||y>7?-1:orientSquare(y*8+x)
 }
 function stopDrag(){
  if(!drag)return
  if(drag.piece){
   drag.piece.classList.remove('dragging')
   place(drag.piece,drag.from)
  }
  drag=null
 }
 function clear(){
  stopDrag()
  selected=-1
  queued=null
  highlight()
  marks.replaceChildren()
  if(promotion.open)promotion.close('')
 }
 const ns='http://www.w3.org/2000/svg'
 const marks=document.createElementNS(ns,'svg')
 marks.setAttribute('viewBox','0 0 800 800')
 marks.setAttribute('aria-hidden','true')
 board.append(marks)
 const engineMarks=marks.cloneNode(false)
 board.append(engineMarks)
 function arrow(move){
  engineMarks.replaceChildren()
  if(move)mark(squareIndex(move),squareIndex(move.slice(2)),engineMarks)
 }
 function mark(from,to,layer=marks){
  const key=from+'-'+to
  const prior=layer.querySelector('[data-mark="'+key+'"]')
  if(prior){prior.remove();return}
  const center=sq=>[orientSquare(sq)%8*100+50,Math.floor(orientSquare(sq)/8)*100+50]
  const [x,y]=center(from),[a,b]=center(to)
  const path=document.createElementNS(ns,'path')
  path.dataset.mark=key
  if(from===to){
   path.setAttribute('d','M'+(x-50)+' '+(y-50)+'h100v100h-100Z')
  }else if(Math.abs((a-x)*(b-y))===100*200){
   // Knight: travel two squares first, then point along the short leg.
   const horizontal=Math.abs(a-x)===200
   const cx=horizontal?a:x,cy=horizontal?y:b
   const angle=Math.atan2(b-cy,a-cx)*180/Math.PI
   const side=Math.sign((a-cx)*(y-cy)-(b-cy)*(x-cx))
   path.setAttribute('transform','translate('+cx+' '+cy+') rotate('+angle+') scale(1 '+side+')')
   path.setAttribute('d','M-9 200V-9H62V-26L100 0 62 26V9H9V200Z')
  }else{
   const length=Math.hypot(a-x,b-y),angle=Math.atan2(b-y,a-x)*180/Math.PI
   path.setAttribute('transform','translate('+x+' '+y+') rotate('+angle+')')
   path.setAttribute('d','M0 -9H'+(length-38)+'V-26L'+length+' 0l-38 26V9H0Z')
  }
  layer.append(path)
 }
 board.oncontextmenu=e=>e.preventDefault()
 board.onkeydown=e=>{
  if(e.altKey||e.ctrlKey||e.metaKey||e.shiftKey||current()<0)return
  const at=tiles.indexOf(e.target)
  const activate=e.key==='Enter'||e.key===' '
  if(at<0&&!activate)return
  if(!activate&&!['ArrowLeft','ArrowRight','ArrowUp','ArrowDown','Escape'].includes(e.key))return
  e.preventDefault()
  e.stopPropagation()
  if(at<0){
   tile(position().fen.split(' ')[1]==='w'?52:12).focus({preventScroll:true})
   return
  }
  if(e.key==='Escape'){
   clear()
   board.focus({preventScroll:true})
   return
  }
  if(!activate){
   const x=at%8,y=Math.floor(at/8)
   const dx=Number(e.key==='ArrowRight')-Number(e.key==='ArrowLeft')
   const dy=Number(e.key==='ArrowDown')-Number(e.key==='ArrowUp')
   if(x+dx>=0&&x+dx<8&&y+dy>=0&&y+dy<8)tiles[at+dx+8*dy].focus({preventScroll:true})
   return
  }
  if(e.repeat||drag||waiting||position().terminal)return
  const announce=text=>el('boardAnnouncement').textContent=text
  if(boardMode.live&&!trail.length){announce('Choose Explore position to play moves on a tournament board.');return}
  if(practice.active&&(!trail.length||index||practice.locked))return
  const sq=orientSquare(at)
  if(ours(sq)){
   if(!trail.length)enter(current())
   selected=selected===sq?-1:sq
   queued=null
   highlight()
   announce(selected<0?'Selection cleared':name(sq)+' selected. Choose a destination.')
  }else if(selected<0)announce('Select a piece belonging to the side to move.')
  else if(position().legal&&!tiles[at].matches('.legal,.take'))announce('Illegal destination. Choose another square.')
  else{announce('Moving to '+name(sq));drop(sq)}
 }
 board.onpointerdown=e=>{
  if(practice.active&&(!trail.length||index||practice.locked))return
  if(!e.isPrimary||drag||waiting||![0,2].includes(e.button))return
  const from=square(e)
  if(from<0)return
  board.setPointerCapture(e.pointerId)
  if(e.button===2){drag={from,mark:true};return}
  marks.replaceChildren()
  if(boardMode.live&&!trail.length)return
  if(position().terminal)return
  if(!ours(from)){drop(from);return}
  if(!trail.length)enter(current())
  const same=selected===from
  selected=from
  queued=null
  highlight()
  drag={from,same,x:e.clientX,y:e.clientY,piece:men[frame().board[from].id]}
 }
 board.onpointermove=e=>{
  if(!e.isPrimary||!drag?.piece)return
  if(!drag.moved&&Math.hypot(e.clientX-drag.x,e.clientY-drag.y)<5)return
  drag.moved=true
  const r=board.getBoundingClientRect()
  drag.piece.classList.add('dragging')
  drag.piece.style.transform='translate('+(e.clientX-r.left-r.width/16)+'px,'+(e.clientY-r.top-r.height/16)+'px)'
 }
 board.onpointerup=e=>{
  if(!drag||!e.isPrimary)return
  const {from,same,moved,mark:marking}=drag,to=square(e)
  stopDrag()
  if(marking){if(to>=0)mark(from,to)}
  else if(to<0||same&&!moved){selected=-1;highlight()}
  else if(to!==from)drop(to)
  if(node()?.lines&&!waiting){paint(node().p,node().frame,node().advantage,index,trail.length-1);highlight()}
 }
 board.onpointercancel=clear
 return {get active(){return !!trail.length},get index(){return index},get last(){return trail.length-1},seek,exit,clear,redraw,arrow}
}
