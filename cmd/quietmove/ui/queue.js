// Reviews several games one after another while the rest of the app stays
// usable. The server interrupts it when the user needs the engine, and the
// interrupted game continues later.
const queue=(()=>{
 const bars=[...document.querySelectorAll('.queue')]
 let jobs=[],total=0,done=0,failed=0,problem='',player='',controller,finished
 let spent=0,started=0
 // The header, the import window and the library show the same line.
 function show(text,label,action){
  for(const bar of bars){
   const [status,button]=bar.children
   bar.hidden=!text
   status.textContent=text
   button.textContent=label
   button.onclick=action
  }
 }
 function running(note=''){
  const reviewed=done+failed
  if(!note&&done){
   const minutes=Math.ceil(spent/done*(total-reviewed)/60000)
   note=minutes>1?'about '+minutes+' min left':'about a minute left'
  }
  show(['Reviewing game '+(reviewed+1)+' of '+total,note].filter(Boolean).join(' · '),'Stop',()=>controller.abort())
 }
 const games=n=>n===1?'1 game':n+' games'
 function summary(stopped){
  const text=[stopped&&'Stopped.',(done||!stopped&&!failed)&&games(done)+' reviewed.',failed&&games(failed)+' could not be reviewed. '+problem].filter(Boolean).join(' ')
  const name=player
  if(name&&done)show(text,'Show habits',()=>{show('');library.showHabits(name)})
  else show(text,'Close',()=>show(''))
 }
 async function review(job,signal){
  try{
   for await(const update of updates('/analyze',{pgn:job.pgn,grading:job.grading,background:true},signal)){
    if(update.report)return update.report
    if(update.paused)return null
   }
  }catch(e){
   if(e.status===429)return null
   throw e
  }
  throw Error('The analysis ended before a report arrived.')
 }
 const pause=signal=>new Promise(resolve=>{
  const timer=setTimeout(resolve,api.patience)
  signal.addEventListener('abort',()=>{clearTimeout(timer);resolve()},{once:true})
 })
 async function work(signal){
  while(jobs.length&&!signal.aborted){
   const job=jobs[0]
   started=performance.now()
   running()
   try{
    const data=await review(job,signal)
    signal.throwIfAborted()
    spent+=performance.now()-started
    if(!data){
     running('waiting for the engine')
     await pause(signal)
     continue
    }
    try{await job.store(data)}
    catch{throw Object.assign(Error('The library could not save the review.'),{final:true})}
    done++
   }catch(e){
    if(signal.aborted)break
    problem=e.message
    failed++
    // Without an engine or room to save, every other game would fail as well.
    if(e.status===503||e.final){failed+=jobs.length-1;jobs=[];break}
   }
   jobs.shift()
  }
 }
 const has=pgn=>jobs.some(job=>job.pgn===pgn.trim().replaceAll('\r\n','\n'))
 // Each job has a PGN, its grading and a function that stores the report. The
 // promise ends when all games are done or the user stops.
 function add(list,name=''){
  list=list.filter(job=>!has(job.pgn))
  jobs.push(...list)
  player=name||player
  if(controller){total+=list.length;return finished}
  if(!jobs.length)return Promise.resolve()
  total=jobs.length
  done=failed=spent=0
  problem=''
  player=name
  controller=new AbortController()
  finished=work(controller.signal).finally(()=>{
   summary(controller.signal.aborted)
   jobs=[]
   controller=null
  })
  return finished
 }
 const api={add,has,patience:3000,get active(){return !!controller}}
 return api
})()
