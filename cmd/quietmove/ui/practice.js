// Training reuses the variation board. The recorded move and evaluation
// remain hidden until the player solves the position or asks for the answer.
// If the user's side is unknown, the board faces the side that is practiced.
function setupPractice(positions,button,enter,exit,clear,replayChoice,resetChoice,face){
 const choices=el('choices'),feedback=el('feedback')
 const errors=positions.map((p,i)=>i).filter(i=>costlyGrades.includes(positions[i].review?.label))
 let queue=[],step=0,outcomes=[],locked=false,finished=false
 const solved=()=>outcomes.filter(result=>result==='solved').length
 const original=()=>positions[queue[step]]
 const before=()=>positions[queue[step]-1]
 // The explanation may name another good move than the engine's favorite. The
 // review has already confirmed it, so it solves the position too.
 const explained=()=>{
  const {kind,move}=original().review.cause||{}
  return /^(missed-|won-less|recaptured-less)/.test(kind)&&move!==original().review.recommendedSAN?move:''
 }
 const comparison=el('comparison')
 // The solution is the move that ended the exercise. It may differ from the
 // engine's favorite.
 let showingPlayed=false,lastComparison,verdict,solution
 el('train').textContent='Retry mistakes · '+errors.length
 el('train').disabled=!errors.length
 el('train').title=errors.length?'Practice the costly moves of this game':'No costly moves in this review'
 el('endTraining').onclick=exit
 let nextDue
 el('train').startDue=(ply,next,remaining)=>{
  el('train').onclick()
  nextDue=next
  el('nextDue').textContent='Next position · '+remaining+' left'
  queue=[ply]
  outcomes=[]
  step=0
  choices.hidden=true
  el('exercise').hidden=false
  face(original().review.side)
  start()
 }
 el('train').onclick=()=>{
  exit()
  nextDue=null
  boardMode.set('practice')
  el('exercise').hidden=true
  choices.hidden=false
  choices.replaceChildren()
  const intro=document.createElement('p')
  intro.textContent='Choose a side to practice its costly moves.'
  choices.append(intro)
  for(const side of ['White','Black','Both sides']){
   const items=errors.filter(i=>side==='Both sides'||positions[i].review.side===side)
   if(!items.length||side==='Both sides'&&choices.children.length<3)continue
   choices.append(button(side+' · '+items.length,()=>{
    queue=items
    step=0
    outcomes=[]
    choices.hidden=true
    el('exercise').hidden=false
    if(side!=='Both sides')face(side)
    start()
   }))
  }
  choices.querySelector('button')?.focus()
 }
 function count(){
  el('count').textContent='Position '+(step+1)+' of '+queue.length+' · '+solved()+' solved'
 }
 function start(){
  el('nextDue').hidden=true
  el('advance').hidden=false
  showingPlayed=false
  lastComparison=null
  comparison.hidden=true
  locked=false
  finished=false
  const side=original().review.side
  count()
  el('prompt').textContent=side+' to move'
  feedback.textContent='Find a stronger move. Drag a piece or select its starting square and destination.'
  el('hintMove').hidden=outcomes[step]==='hinted'
  el('answer').hidden=false
  el('again').textContent='Try again'
  el('again').onclick=start
  el('again').hidden=true
  el('advance').textContent=step+1===queue.length?'Skip and finish':'Skip'
  enter(queue[step]-1)
  el('replay').focus({preventScroll:true})
 }
 function compare({p,lines,tactic,frame},failed=false){
  if(lastComparison?.p===p&&lastComparison.lines===lines&&lastComparison.failed===failed)return
  lastComparison={p,lines,tactic,frame,failed}
  const focused=comparison.contains(document.activeElement)?document.activeElement.dataset.choice:null
  const game=original(),side=game.review.side
  const opponent=side==='White'?'Black':'White'
  comparison.hidden=false
  comparison.replaceChildren('Evaluation for White · + favors White, − favors Black')
  function card(label,position,detail,line,played=false){
   const article=button('',()=>{
    showingPlayed=played
    for(const card of comparison.querySelectorAll('button'))card.setAttribute('aria-pressed',card===article)
    replayChoice(played)
   }),title=document.createElement('strong')
   article.dataset.choice=played?'played':'solution'
   article.setAttribute('aria-pressed',played===showingPlayed)
   article.title='Replay '+position.after+' on the board'
   const score=document.createElement('span')
   const end=position.unit||position.terminal?scoreText(position):failed?'—':'…'
   score.textContent=scoreText(before())+' → '+end
   title.append(label,score)
   article.append(title,detail)
   if(line){
    const continuation=document.createElement('span')
    continuation.className='line'
    continuation.textContent=line
    article.append(continuation)
   }
   comparison.append(article)
   if(focused===article.dataset.choice)article.focus({preventScroll:true})
  }
  const reply=positions[queue[step]+1]?.review?.recommendedSAN||game.bestMove
  const problem=game.review.tactic?.detail||game.review.reason||
   (reply?'The engine recommends '+reply+' for '+opponent+'.':'')
  card('Played · '+game.after,game,problem,reply&&!problem.includes(reply)?'Engine reply · '+reply:'',true)
  const pick=p.played===before().bestMove
  let why=failed?'The continuation is not available.':'Checking the continuation…'
  if(p.terminal)why=p.terminal==='checkmate'?side+' delivers checkmate.':'This secures a draw.'
  else if(lines){
   const best=lines[0]
   const sign=side==='White'?1:-1
   const knightTargets=[]
   const board=frame.board,to=frame.to
   if(board[to]?.kind.toLowerCase()==='n'){
    const names={p:'pawn',b:'bishop',n:'knight',q:'queen',r:'rook',k:'king'}
    board.forEach(({kind},sq)=>{
     const dx=sq%8-to%8,dy=Math.floor(sq/8)-Math.floor(to/8)
     if(dx*dx+dy*dy===5&&(kind===kind.toUpperCase())===(side==='Black'))
      knightTargets.push('the '+names[kind.toLowerCase()]+' on '+'abcdefgh'[sq%8]+(8-Math.floor(sq/8)))
    })
   }
   if(tactic)why=tactic.detail
   else if(best.unit==='mate')why=(best.value*sign>0?side:opponent)+' has a forced mate in '+Math.abs(best.value)+'.'
   else if(game.unit==='mate'&&game.value*sign<0)why='The engine no longer sees a forced mate for '+opponent+'.'
   else if(reply&&!p.legal.includes(game.bestMove))why=opponent+' can no longer play '+reply+' from the same square. The engine now suggests '+best.san[0]+'.'
   else if(knightTargets.length)why='The knight on '+p.played.slice(2,4)+' attacks '+knightTargets.join(' and ')+'.'
   else if(p.after.endsWith('+'))why=opponent+' must respond to the check. The engine suggests '+best.san[0]+'.'
   else if(game.unit==='cp'&&(p.value-game.value)*sign>0){
    const gain=((p.value-game.value)*sign/100).toFixed(2)
    why=side+' gets a position rated '+gain+' pawns better than in the game, even after '+opponent+' replies with '+best.san[0]+'.'
   }else why='The fresh search shows no clear gain over the recorded move. '+opponent+' can reply with '+best.san[0]+'.'
  }
  card((pick?'Engine pick · ':'Your move · ')+p.after,p,why,lines?'Possible line · '+lines[0].san.join(' '):'')
 }
 function reveal(success,text,move){
  if(locked)return
  locked=true
  solution=move
  clear()
  library.schedule(before(),success,outcomes[step]==='hinted')
  outcomes[step]=success?'solved':'revealed'
  count()
  verdict=text
  feedback.textContent=text
  if(success)el('prompt').textContent='Solved'
  el('hintMove').hidden=el('answer').hidden=el('again').hidden=true
  el('advance').textContent=step+1===queue.length?'Finish':'Next position'
  if(nextDue){
   el('advance').hidden=true
   el('nextDue').hidden=false
  }
 }
 el('hintMove').onclick=()=>{
  outcomes[step]='hinted'
  feedback.textContent='Look at the piece on '+before().bestMove.slice(0,2)+'.'
  el('hintMove').hidden=true
 }
 el('answer').onclick=()=>{
  reveal(false,'Solution · '+[original().review.recommendedSAN,explained()].filter(Boolean).join(' or '),before().bestMove)
  el('prompt').textContent='Engine solution'
  enter(queue[step]-1,solution)
 }
 el('advance').onclick=()=>{
  resetChoice()
  if(finished){step=0;outcomes=[];start();return}
  if(!locked){
   outcomes[step]='skipped'
   library.schedule(before(),false,false)
   if(nextDue){el('nextDue').onclick();return}
  }
  if(step+1<queue.length){step++;start();return}
  locked=finished=true
  boardMode.cancel()
  comparison.hidden=true
  clear()
  el('count').textContent='Practice complete'
  el('prompt').textContent=solved()+' of '+queue.length+' solved'
  feedback.textContent='Moves solved with hints count. Revealed or skipped positions do not.'
  el('hintMove').hidden=el('answer').hidden=el('again').hidden=true
  el('advance').textContent='Practice again'
 }
 el('nextDue').onclick=async()=>{
  const next=nextDue
  if(!next||el('nextDue').disabled)return
  el('nextDue').disabled=true
  try{await next()}catch{feedback.textContent='Could not open the next saved game. Return to the library to resume.'}
  finally{el('nextDue').disabled=false}
 }
 function render(entry,index){
  if(!index||finished)return
  const {p,lines}=entry
  if(locked){
   if(p.played===solution){
    if(lines||p.terminal)feedback.textContent=verdict
    compare(entry)
   }
   return
  }
  if(p.played===before().bestMove||p.terminal==='checkmate'){
   reveal(true,p.after+(p.terminal==='checkmate'?' is checkmate!':' matches the engine’s choice.'),p.played)
   compare(entry)
   return
  }
  if(explained()&&p.after.replace(/^\d+\.+\s*/,'')===explained()){
   reveal(true,p.after+' is the move from the explanation. The engine slightly prefers '+original().review.recommendedSAN+'.',p.played)
   compare(entry)
   return
  }
  if(!lines&&!p.terminal)return
  const side=original().review.side
  const expected=wdl=>(wdl[side==='White'?0:2]+wdl[1]/2)/1000
  const score=p.terminal?0.5:expected(lines[0].wdl)
  const loss=expected(before().wdl)-score
  if(p.played!==original().played&&loss<=0.02){
   reveal(true,p.after+' is a strong alternative. The engine originally preferred '+original().review.recommendedSAN+'.',p.played)
   compare(entry)
   return
  }
  feedback.textContent=scoreText(before())+' → '+scoreText(p)+' (White)\n'+p.after+(p.played===original().played?' repeats the game move.':score>expected(original().wdl)?' improves on the game move. Look for an even stronger option.':' leaves room for improvement.')+
   (lines?' The engine replies with '+lines[0].san[0]+'.':' The position is drawn.')
  el('again').hidden=false
 }
 function error(text){
  if(finished)return
  feedback.textContent=text
  const retry=el('again')
  retry.hidden=false
  if(!locked)return
  if(lastComparison)compare(lastComparison,true)
  retry.textContent='Retry analysis'
  retry.onclick=()=>{
   retry.hidden=true
   showingPlayed=false
   feedback.textContent='Checking the continuation…'
   enter(queue[step]-1,solution)
  }
 }
 return {get active(){return boardMode.training},get locked(){return locked},render,error}
}
