function liveAnalysis(){
 const panel=el('liveAnalysis'),results=el('results'),chart=el('chart'),slider=el('cursor')
 const rows=el('rows').rows,headers=el('rows').closest('table').tHead.rows[0].cells
 const mode=el('spectatorMode'),state=el('searchState'),run=el('runLive'),budget=el('liveBudget')
 const options=[...el('liveOptions').querySelectorAll('input')]
 let game,draw,id,controller,current=0,scores=[],grades=[],provider=[],quiet=false,held
 const observer=new ResizeObserver(graph)
 const enabled=()=>!!id&&!quiet
 function restoreSettings(){
  try{
   const prefs=JSON.parse(localStorage.getItem('liveSettings')||'{}')
   quiet=prefs.quiet===true
   if(['80','200','600'].includes(prefs.ms))budget.value=prefs.ms
   for(const c of options)if(typeof prefs[c.id]==='boolean')c.checked=prefs[c.id]
  }catch{}
 }
 restoreSettings()
 function save(){
  const prefs={quiet,ms:budget.value}
  for(const c of options)prefs[c.id]=c.checked
  try{localStorage.setItem('liveSettings',JSON.stringify(prefs))}catch{}
 }
 function broadcastScore(value){
  if(!value)return
  const mate=value.startsWith('#')
  const n=Number(mate?value.slice(1):value)
  if(!Number.isFinite(n))return
  return {unit:mate?'mate':'cp',value:mate?n:Math.round(n*100),advantage:mate?Math.sign(n):Math.tanh(n/4)}
 }
 function get(i){return scores[i]||provider[i]}
 let pendingGraph
 function graph(){
  if(!pendingGraph&&enabled()&&el('liveGraph').checked)pendingGraph=requestAnimationFrame(plot)
 }
 function plot(){
  pendingGraph=null
  if(!enabled()||!el('liveGraph').checked)return
  plotEvaluation(chart,game.Positions.map((_,i)=>get(i)?.advantage),current)
 }
 function row(i){
  const r=rows[i]
  if(!r)return
  const grade=enabled()&&el('liveGrades').checked&&grades[i]
  let icon=r.cells[0].querySelector('.grade')
  if(grade){
   if(!icon)icon=r.cells[0].appendChild(document.createElement('span'))
   icon.className='grade '+grade.replaceAll(' ','')
   icon.title=grade
   icon.setAttribute('aria-label',grade)
  }else icon?.remove()
  const number=enabled()&&el('liveNumber').checked
  const cell=r.cells[3]||r.insertCell()
  cell.hidden=!number
  const score=get(i)
  cell.textContent=number&&score?scoreText(score):''
  cell.title=number&&score?(scores[i]?'Stockfish':'Broadcast'):''
  r.cells[2].hidden=!game.Clocks
 }
 function seek(i){
  current=i
  if(!id||results.classList.contains('frozen'))return
  const active=enabled(),score=get(i),pick=scores[i]
  const grade=active&&el('liveGrades').checked?grades[i]:null
  draw.annotate(i,grade,active&&el('liveArrow').checked&&!game.Positions[i].terminal?pick?.bestMove:null)
  const info=[]
  if(active&&el('liveNumber').checked&&score)info.push('White '+scoreText(score))
  if(grade)info.push(grade)
  if(active&&el('livePick').checked&&pick?.san)info.push('Best · '+pick.san)
  el('liveScore').textContent=info.join(' · ')
  const bar=active&&el('liveBar').checked
  if(bar&&score)held=score
  results.classList.toggle('showLiveBar',!!(bar&&held))
  if(bar&&held){
   const meter=el('meter')
   meter.firstElementChild.style.height=(50+50*held.advantage)+'%'
   meter.setAttribute('aria-label',(score?'White evaluation ':'Last evaluation ')+scoreText(held))
  }
  el('liveDepth').textContent=!active?'':pick?('Stockfish'+(pick.depth?' · Depth '+pick.depth:'')):score?'Broadcast score':''
  graph()
 }
 function layout(){
  panel.hidden=!id
  mode.setAttribute('aria-pressed',quiet)
  el('liveSearch').hidden=el('liveSettings').hidden=quiet
  if(quiet)el('liveSettings').open=false
  results.classList.toggle('showLiveGraph',enabled()&&el('liveGraph').checked)
  headers[3].hidden=!enabled()||!el('liveNumber').checked
  headers[3].textContent='Score'
  headers[2].hidden=!game.Clocks
  for(let i=0;i<rows.length;i++)row(i)
  seek(+slider.value)
 }
 function stop(){
  if(pendingGraph)cancelAnimationFrame(pendingGraph)
  pendingGraph=null
  controller?.abort()
  observer.disconnect()
  id=null
  held=null
  scores=[]
  grades=[]
  provider=[]
  panel.hidden=true
  results.classList.remove('showLiveGraph','showLiveBar')
  chart.onpointerdown=null
 }
 async function analyze(){
  controller?.abort()
  if(!enabled())return
  controller=new AbortController()
  const {signal}=controller
  run.hidden=true
  state.textContent='Evaluating latest position…'
  let count=0
  try{
   for await(const data of updates('/broadcast-analysis',{id,millis:+budget.value},signal)){
    if(signal.aborted)return
    const i=data.index
    scores[i]=data
    if(data.nextGrade)grades[i+1]=data.nextGrade
    row(i)
    row(i+1)
    if(i===current||i+1===current)seek(current)
    else graph()
    count++
    state.textContent='Analyzing · '+count+' / '+game.Positions.length
   }
   if(signal.aborted)return
   if(count!==game.Positions.length)throw Error('Live analysis interrupted.')
   state.textContent='Up to date'
  }catch(err){
   if(signal.aborted)return
   state.textContent=err.message.trim()
   run.hidden=false
  }
 }
 function configure(){
  save()
  controller?.abort()
  state.textContent='Automatic updates off'
  run.hidden=false
  layout()
  if(el('liveAuto').checked)analyze()
 }
 mode.onclick=()=>{quiet=!quiet;configure()}
 budget.onchange=()=>{scores=[];grades=[];configure()}
 for(const c of options)c.onchange=()=>{
  if(c.id==='liveAuto')configure()
  else{save();layout()}
 }
 run.onclick=analyze
 function update(next,source,replay,first){
  if(first)stop()
  const nextID=source.analysisID
  if(!first){
   let shared=0
   while(shared<next.Positions.length&&game.Positions[shared]?.fen===next.Positions[shared].fen&&game.Positions[shared]?.played===next.Positions[shared].played)shared++
   if(shared<game.Positions.length)held=null
   scores=scores.slice(0,shared)
   grades=grades.slice(0,shared)
  }
  game=next
  draw=replay
  provider=game.Positions.map((_,i)=>broadcastScore(next.Evaluations?.[i]))
  const changed=id!==nextID
  // Manual searches can still be streaming when the feed corrects a move.
  if(changed)controller?.abort()
  id=nextID
  layout()
  if(!id)return
  observer.observe(chart)
  chart.onpointerdown=e=>{
   slider.value=Math.round((e.offsetX-7)/(chart.clientWidth-14)*(game.Positions.length-1))
   slider.oninput()
  }
  if(changed){
   if(el('liveAuto').checked)analyze()
   else{state.textContent='Automatic updates off';run.hidden=false}
  }
 }
 return {update,seek,stop}
}
