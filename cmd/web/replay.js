// Square zero is a8, matching FEN and the GIF's drawing order.
function squareIndex(s) {
 return (8-Number(s[1]))*8+s.charCodeAt(0)-97
}

// Keep a stable identity for each piece across arbitrary jumps. FEN supplies
// occupancy (including en passant captures) and the promoted piece type.
function snapshots(positions,base) {
 let previous=base?.board||[]
 let captured=base?.captured||''
 return positions.map(p=>{
  const from=p.played?squareIndex(p.played):-1
  const to=p.played?squareIndex(p.played.slice(2)):-1
  const castle=previous[from]?.kind.toLowerCase()==='k'&&Math.abs(to-from)===2
  const board=[]
  for(const kind of p.fen.split(' ')[0].replaceAll('/','')){
   if(Number(kind)){board.length+=Number(kind);continue}
   const sq=board.length
   let origin=sq===to?from:sq
   if(castle&&sq===(from+to)/2)origin=to>from?from+3:from-4
   board.push({kind,id:previous[origin]?.id??sq})
  }
  // Compare identities rather than piece counts, so promotions, en passant
  // and games starting from a partial FEN don't add phantom captures.
  const active=new Set()
  board.forEach(piece=>active.add(piece.id))
  previous.forEach(piece=>{if(!active.has(piece.id))captured+=piece.kind})
  previous=board
  return {board,from,to,captured}
 })
}

function showCaptures(captured){
 for(const side of ['white','black']){
  const strip=el(side+'Captures')
  strip.replaceChildren()
  const kinds=side==='white'?'pnbrq':'PNBRQ'
  for(const kind of kinds){
   for(const taken of captured){
    if(taken!==kind)continue
    const icon=document.createElement('span')
    icon.className='man'
    icon.dataset.piece=kind
    strip.append(icon)
   }
  }
 }
}

function describeMove(previous,p){
 const r=p.review
 el('moveName').textContent=r?p.after:'Starting position'
 const grade=el('moveGrade')
 grade.hidden=!r
 grade.className=r?'grade '+r.label.replaceAll(' ',''):''
 grade.textContent=r?.label||''
 const facts=el('moveFacts')
 facts.replaceChildren()
 function fact(label,value){
  const cell=document.createElement('div'),text=document.createElement('strong')
  text.textContent=value
  cell.append(label,text)
  facts.append(cell)
 }
 const turn=p.fen.split(' ')[1]==='w'?'White':'Black'
 if(r){
  fact('White evaluation',scoreText(previous)+' → '+scoreText(p))
  fact('Engine pick',r.recommendedSAN)
  fact('Score loss',(100*r.expectedPointsLost).toFixed(1)+'%')
 }else{
  fact('To move',turn)
  fact('White evaluation',scoreText(p))
  fact('Engine pick',p.bestMove||'—')
 }
 let reason=r?.reason
 if(!r)reason='Select a move to compare it with Stockfish’s choice.'
 else if(p.terminal==='checkmate')reason=r.side+' delivered checkmate.'
 else if(p.terminal==='stalemate')reason='The game ended in stalemate.'
 else if(p.terminal==='draw')reason='The game ended in an automatic draw.'
 else if(!reason&&r.label==='Forced')reason='This was the only legal move.'
 else if(!reason&&previous.bestMove===p.played)reason=r.side+' played Stockfish’s first choice.'
 else if(!reason)reason=r.side+' could have played '+r.recommendedSAN+' instead. '+turn+' to move.'
 if(r?.objectiveLabel)reason+=' Objective grade · '+r.objectiveLabel+'.'
 el('reason').textContent=reason
 const tactic=r?.tactic
 el('tactic').hidden=!tactic
 if(tactic){
  el('motif').textContent=tactic.name
  el('explanation').textContent=tactic.detail
  el('showReply').hidden=!tactic.replySAN
  el('showReply').textContent='Play '+(tactic.replySAN||'')
 }
}

function setupReplay(positions,values,livePosition,broadcast) {
 const frames=snapshots(positions),board=el('replay'),rows=el('rows').rows
 const slider=el('cursor'),list=el('rows').closest('.table')
 let end=positions.length-1
 let flipped=el('flip').getAttribute('aria-pressed')==='true'
 function orient(){
  el('flip').setAttribute('aria-pressed',flipped)
  el('players').classList.toggle('flipped',flipped)
  for(const [id,labels] of [['files','abcdefgh'],['ranks','87654321']]){
   const chars=[...labels]
   if(flipped)chars.reverse()
   el(id).replaceChildren(...chars.map(c=>{
    const span=document.createElement('span')
    span.textContent=c
    return span
   }))
  }
 }
 orient()
 board.replaceChildren()
 function add(className){
  const node=document.createElement('div')
  node.className=className
  board.append(node)
  return node
 }
 const tiles=Array.from({length:64},()=>add(''))
 for(const tile of tiles){
  tile.tabIndex=-1
  tile.setAttribute('role','button')
 }
 const men=frames[0].board.map(()=>add('man'))
 const badge=add('marker')
 const symbol=document.createElement('span')
 badge.append(symbol)
 function place(node,sq){
  if(flipped)sq=63-sq
  node.style.transform='translate('+(sq%8)*100+'%,'+Math.floor(sq/8)*100+'%)'
 }
 function seek(i){
  if(variation.active){variation.seek(i);return}
  slider.value=i
  slider.dispatchEvent(new Event('input'))
 }
 function keys(){
  const i=variation.active?variation.index:+slider.value
  return {Home:0,ArrowLeft:i-1,ArrowRight:i+1,End:variation.active?variation.last:end}
 }
 for(const [id,key] of Object.entries({first:'Home',prev:'ArrowLeft',next:'ArrowRight',last:'End'})){
  el(id).onclick=()=>seek(keys()[key])
 }
 document.onkeydown=e=>{
  if(document.querySelector('dialog[open]'))return
  if(e.key==='Escape'&&(variation.active||!el('practice').hidden)){variation.exit();return}
  if(el('results').hidden||e.altKey||e.ctrlKey||e.metaKey||e.shiftKey||e.target.closest('textarea,input,select,[contenteditable]'))return
  const box=board.getBoundingClientRect()
  if(!el('study').contains(e.target)&&(box.bottom<=0||box.top>=innerHeight))return
  const target=keys()[e.key]
  if(typeof target==='number'){e.preventDefault();seek(target)}
 }
 el('columns').onclick=()=>{
  const open=el('study').classList.toggle('expanded')
  el('columns').textContent=open?'Fewer stats':'More stats'
  el('columns').setAttribute('aria-expanded',open)
 }
 let current=-1
 const variation=setupVariation({
  board,tiles,men,positions,frames,paint,place,values,
  orientSquare:sq=>flipped?63-sq:sq,
  current:()=>current,
  getPGN:()=>broadcast?broadcast.pgn():el('pgn').value,
  restore:()=>broadcast?.resume()||show(current,true)
 })
 leaveVariation=variation.exit
 el('flip').onclick=()=>{
  board.classList.add('flipping')
  flipped=!flipped
  orient()
  variation.clear()
  if(variation.active)variation.redraw()
  else show(current,true)
  // Commit the new orientation before restoring normal move transitions.
  void board.offsetWidth
  board.classList.remove('flipping')
 }
 let lastFrame
 function paint(p,frame,value,index,last){
  const {from,to,board:state,captured}=frame
  tiles.forEach((tile,i)=>{
   const sq=flipped?63-i:i
   const shade=(Math.floor(sq/8)+sq)%2
   tile.className='tile'+(shade+(sq===from||sq===to?2:0))
   const piece=state[sq]?.kind
   const kind={p:'pawn',r:'rook',n:'knight',b:'bishop',q:'queen',k:'king'}[piece?.toLowerCase()]
   const square='abcdefgh'[sq%8]+(8-Math.floor(sq/8))
   tile.setAttribute('aria-label',square+', '+(piece?(piece===piece.toUpperCase()?'White ':'Black ')+kind:'empty'))
  })
  men.forEach(node=>node.style.opacity=0)
  state.forEach(({kind,id},sq)=>{
   const node=men[id]
   node.dataset.piece=kind
   node.style.opacity=1
   node.style.zIndex=sq===to||sq===lastFrame?.from?2:1
   place(node,sq)
  })
  badge.hidden=!p.review
  if(p.review){
   symbol.className='grade '+p.review.label.replaceAll(' ','')
   place(badge,to)
  }
  if(livePosition&&!variation.active){
   el('current').textContent=p.after
   board.setAttribute('aria-label','Broadcast · '+p.after)
   if(captured!==lastFrame?.captured)showCaptures(captured)
   lastFrame=frame
   el('first').disabled=el('prev').disabled=index===0
   el('last').disabled=el('next').disabled=index===last
   return
  }
  const score=p.unit||p.terminal?scoreText(p):'…'
  el('current').textContent=p.after+' · '+score
  if(!el('practice').hidden)el('current').textContent=p.fen.split(' ')[1]==='w'?'White to move':'Black to move'
  board.setAttribute('aria-label',variation.active?'Variation · '+el('current').textContent:el('readout').textContent)
  // A pending search has no score yet. Only a real zero means equal.
  if(Number.isFinite(value))el('meter').firstElementChild.style.height=(50+50*value)+'%'
  el('meter').setAttribute('aria-label','White evaluation '+score)
  if(captured!==lastFrame?.captured)showCaptures(captured)
  lastFrame=frame
  el('first').disabled=el('prev').disabled=index===0
  el('last').disabled=el('next').disabled=index===last
 }
 function show(index,force=false){
  if(index===current&&!force)return
  variation.clear()
  const p=positions[index],previous=positions[index-1]
  paint(p,frames[index],values[index],index,end)
  if(livePosition)livePosition(index)
  else describeMove(previous,p)
  el('explore').disabled=!!p.terminal
  el('tryBest').hidden=!previous||previous.bestMove===p.played
  el('tryBest').textContent='Try '+(p.review?.recommendedSAN||'')
  if(current>=0&&rows[current]){
   rows[current].classList.remove('selected')
   rows[current].querySelector('button').removeAttribute('aria-current')
  }
  current=index
  show.current=index
  const row=rows[index]
  row.classList.add('selected')
  row.querySelector('button').setAttribute('aria-current','step')
  if(!row.hidden){
   const bounds=row.getBoundingClientRect(),view=list.getBoundingClientRect()
   const top=view.top+list.querySelector('thead').offsetHeight
   if(bounds.top<top)list.scrollTop+=bounds.top-top-1
   else if(bounds.bottom>view.bottom)list.scrollTop+=bounds.bottom-view.bottom+1
  }
 }
 if(livePosition)show.refresh=next=>{
  positions.splice(0,positions.length,...next)
  frames.splice(0,frames.length,...snapshots(positions))
  end=positions.length-1
 }
 if(livePosition)show.annotate=(index,grade,move)=>{
  badge.hidden=!grade
  if(grade){
   symbol.className='grade '+grade.replaceAll(' ','')
   place(badge,frames[index].to)
  }
  variation.arrow(move)
 }
 return show
}
