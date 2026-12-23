async function reviewChecks(){
 function check(ok,reason){if(!ok)throw Error(reason)}
 const noop=()=>{}
 let prompts=0
 window.confirm=()=>{prompts++;return false}
 el('pgn').value='1. e4 e5'
 el('pgn').dispatchEvent(new Event('input'))
 el('input').hidden=true
 loadPublic({close(){throw Error('closed on cancel')}},'1. d4 d5')
 check(prompts===1&&el('pgn').value==='1. e4 e5'&&el('input').hidden,'lost hidden draft')
 window.fetch=async()=>new Response('1. c4')
 await run('sample')
 check(prompts===2&&el('pgn').value==='1. e4 e5','sample replaced draft')
 markSaved('1. e4 e5')
 check(replacePGN('1. d4 d5')&&prompts===2,'prompt after save')
 check(replacePGN('1. d4 d5')&&prompts===2,'prompt for identical text')

 el('liveAuto').checked=false
 el('cursor').value=1
 const live=liveAnalysis(),draw={annotate:noop}
 const game=played=>({Positions:[{fen:'start'},{fen:played,played}]})
 let release
 const pending=new Promise(resolve=>release=resolve)
 updates=async function*(){
  await pending
  yield {index:1,value:250,unit:'cp',advantage:0.6}
  yield {index:0,value:25,unit:'cp',advantage:0.1}
 }
 live.update(game('e2e4'),{analysisID:'old'},draw,true)
 const search=el('runLive').onclick()
 live.update(game('d2d4'),{analysisID:'new'},draw,false)
 release()
 await search
 check(!el('liveScore').textContent&&el('searchState').textContent==='Automatic updates off','stale score')
 await el('runLive').onclick()
 check(el('liveScore').textContent.includes('+2.50'),'fresh score missing')
 live.stop()

 const positions=[{bestMove:'e2e4',value:20},{after:'d4',value:-100,review:{side:'White',label:'Mistake',recommendedSAN:'e4'}}]
 const button=(text,onclick)=>Object.assign(document.createElement('button'),{textContent:text,onclick})
 let move
 const practice=setupPractice(positions,button,(_,m)=>move=m,noop,noop,noop,noop)
 el('train').click()
 el('choices').querySelector('button').click()
 const entry={p:{played:'e2e4',after:'e4'}}
 for(const reveal of [false,true]){
  if(reveal)el('answer').click()
  practice.render(entry,1)
  practice.error('interrupted')
  el('again').click()
  check(practice.locked&&move==='e2e4','retry unlocked the exercise')
  practice.render({...entry,p:{...entry.p,terminal:'stalemate'}},1)
  check(!el('feedback').textContent.includes('Checking'),'retry feedback still pending')
  el('advance').click()
  check(el('prompt').textContent===(reveal?'0':'1')+' of 1 solved','incorrect practice credit')
  el('advance').click()
 }
}
function finishChecks(result){
 document.body=document.createElement('body')
 document.body.textContent=result
}
reviewChecks().then(()=>finishChecks('PASS'),err=>finishChecks(err.stack))
