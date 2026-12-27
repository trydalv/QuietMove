const realFetch=window.fetch.bind(window)
async function reviewChecks(){
 function check(ok,reason){if(!ok)throw Error(reason)}
 const tags='[Date "2026.12.24"]\n[TimeControl "180+2"]\n'
 check(gifFilename(tags)==='2026-12-24_Blitz.gif','missing speed')
 check(gifFilename(tags+'[White "Zoë / X"]\n[Black "王"]')==='2026-12-24_Blitz_Zoë-X-vs-王.gif','unsafe name')
 check(gifFilename('[Event "Rapid"]\n[Black "?"]',new Date(2026,11,24))==='2026-12-24_Rapid.gif','date fallback')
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

 let activeSearch,payload
 const key=key=>document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key,bubbles:true,cancelable:true}))

 const positions=[{bestMove:'e2e4',value:20},{after:'d4',value:-100,review:{side:'White',label:'Mistake',recommendedSAN:'e4'}}]
 const button=(text,onclick)=>Object.assign(document.createElement('button'),{textContent:text,onclick})
 let move,faced
 const practice=setupPractice(positions,button,(_,m)=>move=m,noop,noop,noop,noop,side=>faced=side)
 el('train').click()
 el('choices').querySelector('button').click()
 check(faced==='White','board does not face the practiced side')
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
 // The move that the explanation names is a solution as well.
 positions[1].review.cause={kind:'missed-material',move:'Nf3'}
 el('train').click()
 el('choices').querySelector('button').click()
 practice.render({p:{played:'g1f3',after:'1. Nf3'}},1)
 check(el('prompt').textContent==='Solved'&&el('feedback').textContent.includes('prefers e4'),'explained move rejected')
 // Its continuation arrives later, or not at all if the engine is busy.
 const box=el('comparison')
 check(box.textContent.includes('Checking the continuation'),'continuation not announced')
 practice.error('The engine is busy.')
 check(!box.textContent.includes('Checking')&&box.textContent.includes('Your move · 1. Nf3'),'failed continuation still pending: '+box.textContent)
 el('again').click()
 check(move==='g1f3','retried another move')
 const evaluated={played:'g1f3',after:'1. Nf3',legal:[],unit:'cp',value:30}
 practice.render({p:{...evaluated,unit:undefined},frame:{board:[]}},1)
 practice.render({p:evaluated,frame:{board:[]},lines:[{san:['d5','d4'],unit:'cp',value:30}]},1)
 check(box.textContent.includes('Possible line · d5 d4')&&box.textContent.includes('→ +0.30'),'continuation missing: '+box.textContent)
 check(el('feedback').textContent.includes('prefers e4'),'verdict lost: '+el('feedback').textContent)
 el('train').click()
 el('choices').querySelector('button').click()
 el('answer').click()
 check(el('feedback').textContent==='Solution · e4 or Nf3','explained move missing from the solution')
 // A reply that punished the move is no solution.
 positions[1].review.cause.kind='lost-material'
 el('train').click()
 el('choices').querySelector('button').click()
 practice.render({p:{played:'g1f3',after:'1. Nf3'}},1)
 check(el('prompt').textContent!=='Solved','the reply solved the position')
 window.fetch=realFetch
 const pgn='1. e4 e5 *',grading={mode:'objective'}
 const ps=await publicGame('/validate',{pgn})
 const data={grading,game:{},summary:{white:{},black:{},advantage:[0,0,0]},
  positions:ps.map((p,i)=>({...p,unit:'cp',value:0,wdl:[0,1000,0],review:i?{label:'Good'}:null}))}
 const file={format:'quiet-move-library',version:1,records:[{meta:{id:JSON.stringify([pgn,grading]),mode:'objective',time:1},record:{pgn,data}}]}
 check(await library.merge(file)===1,'failed to restore')
 const backup=await library.backup()
 check(backup.records.length===1&&backup.records[0].record.pgn===pgn,'backup mismatch')
 check(await library.merge(backup)===0,'duplicate imported')
 check((await library.reviewed())('1.e4   1...e5 *'),'missing reformatted PGN')
 const item=file.records[0]
 grading.mode=item.meta.mode='rating'
 item.meta.id=JSON.stringify([pgn,grading])
 check(await library.merge(file)===1,'grading merged')
 data.positions[1].fen='broken'
 let rejected=false
 try{await library.merge(file)}catch{rejected=true}
 check(rejected&&(await library.backup()).records.length===2,'invalid import modified data')
 data.positions[1].fen=ps[1].fen
 data.positions[1].review.label='Mistake'
 data.positions[0].bestMove='d2d4'
 grading.white=1400
 item.meta.id=JSON.stringify([pgn,grading])
 await library.merge(file)
 check((await library.duePositions()).length===1,'missing practice position')
 library.schedule(ps[0],true,false)
 check((await library.duePositions()).length===0,'solved position due immediately')
 // The same mistake in several games is a habit. Reviews from before mistakes
 // were explained have to be updated first.
 const cause={kind:'lost-material',slip:'exposed',piece:'pawn'}
 const played=(n,version)=>({grading:{mode:'objective'},game:{white:'Anna',black:'Guest '+n,result:'*'},gradingVersion:version&&99,reasonVersion:version&&99,
  summary:{white:{accuracy:80},black:{accuracy:90},advantage:[0,0,0]},
  positions:ps.map((p,i)=>({...p,unit:'cp',value:0,wdl:[0,1000,0],bestMove:'d2d4',review:!i?null:
   {side:i===1?'White':'Black',label:i===1?(n===2?'Missed Chance':'Mistake'):'Good',expectedPointsLost:i===1?.1+n/100:0,reason:i===1?'Puts a pawn where it can be taken.':'',cause:i===1&&version?cause:undefined}}))})
 const names=n=>'[White "Anna"]\n[Black "Guest '+n+'"]\n\n1. e4 e5 *'
 for(const n of [1,2,3]){
  const data=played(n,n<3?1:undefined)
  await library.merge({format:'quiet-move-library',version:1,records:[{meta:{id:JSON.stringify([names(n),data.grading]),mode:'objective',time:n,white:'Anna',black:'Guest '+n,result:'*'},record:{pgn:names(n),data}}]})
 }
 const until=async(ready,reason)=>{
  for(let i=0;i<200;i++){if(ready())return;await new Promise(resolve=>setTimeout(resolve,10))}
  throw Error(reason+': '+el('habits').textContent)
 }
 await el('openLibrary').onclick()
 await el('statsTab').onclick()
 await until(()=>el('habitList').children.length,'no habits')
 check(el('statsPlayer').value==='anna','most frequent player not selected')
 check(el('habitList').textContent.includes('2 times in 2 of 2 games · Opponents 0'),'wrong count: '+el('habitList').textContent)
 check(el('habitList').querySelector('details>button').textContent.includes('Guest 2'),'not the most expensive move first')
 check(el('breakdown').textContent.includes('Missed Chance · 1')&&el('breakdown').textContent.includes('Missed Win · 0'),'missed chance not counted: '+el('breakdown').textContent)
 check(el('updateReviews').textContent==='Update 1 older review','old review not offered')
 const engineUpdates=updates
 const bar=el('library').querySelector('.queue'),[progress,action]=bar.children
 queue.patience=1
 updates=async function*(){throw Object.assign(Error('Engine unavailable.'),{status:503})}
 el('updateReviews').click()
 await until(()=>progress.textContent==='1 game could not be reviewed. Engine unavailable.','failed update went unnoticed')
 await until(()=>!el('updateReviews').hidden,'failed update cannot be repeated')
 updates=async function*(path,data,signal){
  await new Promise((_,stop)=>signal.addEventListener('abort',()=>stop(signal.reason)))
 }
 el('updateReviews').click()
 check(progress.textContent==='Reviewing game 1 of 1'&&el('updateReviews').hidden,'no progress shown')
 action.click()
 await until(()=>!el('updateReviews').hidden&&progress.textContent==='Stopped.','update did not stop')
 // The user takes the engine twice before the review is complete.
 let attempts=0
 updates=async function*(path,{pgn,background}){
  check(path==='/analyze'&&pgn===names(3)&&background,'updated the wrong game')
  attempts++
  yield {phase:'positions',done:1,total:2}
  if(attempts===1)throw Object.assign(Error('busy'),{status:429})
  yield attempts===2?{paused:true}:{report:played(3,1)}
 }
 el('updateReviews').click()
 await until(()=>el('habitList').textContent.includes('3 times in 3 of 3 games'),'review not updated')
 check(attempts===3&&progress.textContent==='1 game reviewed.','wrong summary: '+progress.textContent)
 action.click()
 check(bar.hidden,'summary not closed')
 check(el('updateReviews').hidden&&(await library.backup()).records.filter(r=>r.record.data.game.white==='Anna').length===3,'update changed the library')
 markSaved(el('pgn').value)
 updates=async function*(){}
 boardMode.set('review')
 el('habitList').querySelector('.row button').click()
 await until(()=>boardMode.training,'practice did not start')
 check(!el('library').open&&el('count').textContent.startsWith('Position 1 of 1')&&el('pgn').value===names(3),'wrong practice position')
 el('answer').click()
 check(el('nextDue').textContent==='Next position · 2 left','practice list lost')
 el('nextDue').click()
 await until(()=>el('pgn').value===names(2),'practice did not continue')
 el('endTraining').click()

 // Several games at once. The newest month has too few, so the one before is
 // loaded as well. Bullet games and the game reviewed above are left out.
 const online=(n,seconds)=>'[White "Guest '+n+'"]\n[Black "Anna"]\n[Result "0-1"]\n[TimeControl "'+seconds+'"]\n\n1. e4 e5 0-1'
 const months={'2026/12':[online(12,600),online(11,60)],'2026/11':[online(10,600),online(9,600),online(8,600)],'2026/10':[online(7,600)]},asked=[]
 window.fetch=async(path,options)=>{
  if(path!=='/profile')return realFetch(path,options)
  const {month}=JSON.parse(options.body)
  asked.push(month)
  return new Response(JSON.stringify({Username:'Anna',Count:{All:9},Months:Object.keys(months),Games:months[month||'2026/12']}))
 }
 const reviewedGames=[]
 updates=async function*(path,{pgn}){
  reviewedGames.push(pgn)
  const report=played(+pgn.match(/Guest (\d+)/)[1],1)
  if(report.game.white!=='Guest 9')Object.assign(report.game,{white:report.game.black,black:'Anna'})
  yield {report}
 }
 el('profiles').click()
 el('provider').value='chess'
 el('username').value='anna'
 el('lookup').onsubmit(new Event('submit'))
 await until(()=>el('publicList').children.length===2,'games not listed')
 el('publicSpeed').value='Rapid'
 el('publicSpeed').onchange()
 check(el('gameCount').textContent==='1 of 2 games','speed filter')
 el('batchSize').add(new Option('3'))
 el('batchSize').value='3'
 el('reviewGames').click()
 const importBar=el('imports').querySelector('.queue').children
 await until(()=>importBar[0].textContent==='3 games reviewed.','import did not finish: '+importBar[0].textContent)
 check(asked.join()===',2026/11'&&reviewedGames.map(pgn=>pgn.match(/Guest (\d+)/)[1]).join()==='12,10,9','wrong games: '+asked+' '+reviewedGames)
 await until(()=>el('publicList').querySelectorAll('.reopen').length===3,'reviews not linked')
 el('reviewGames').click()
 await until(()=>reviewedGames.length===5,'next games not found: '+reviewedGames.length)
 check(asked.join()===',2026/11,2026/10','older month missing')
 await until(()=>importBar[0].textContent==='2 games reviewed.','second import did not finish')
 el('reviewGames').click()
 await until(()=>el('importStatus').textContent.startsWith('All matching games'),'empty import went unnoticed')
 // A full disk ends the batch, because no other review could be saved either.
 const unsaved=[1,2,3].map(n=>({pgn:'unsaved '+n+' Guest '+n,grading:{},store:async()=>{throw Error('quota')}}))
 await queue.add(unsaved)
 check(reviewedGames.length===6&&importBar[0].textContent==='3 games could not be reviewed. The library could not save the review.','failed saving: '+importBar[0].textContent)
 // Another name while older games load ends the import without a message.
 el('lookup').onsubmit(new Event('submit'))
 await until(()=>!el('profileResult').hidden&&!el('reviewGames').disabled,'second lookup failed')
 el('reviewGames').click()
 el('username').oninput()
 await until(()=>!el('reviewGames').disabled,'import did not end')
 check(!el('importStatus').textContent&&reviewedGames.length===6,'import continued: '+el('importStatus').textContent)
 await queue.add([{pgn:'Guest 5 again',grading:{},store(){}}],'Anna')
 importBar[1].click()
 await until(()=>el('library').open&&!el('imports').open&&!el('statistics').hidden&&el('habitList').children.length,'habits not shown')
 check(el('statsPlayer').value==='anna'&&el('statsInfo').textContent.includes('8 unique games'),'wrong player: '+el('statsInfo').textContent)
 // The board is seen from the side of the player whose games were imported.
 const corner=()=>el('replay').firstElementChild.getAttribute('aria-label').slice(0,2)
 const reviewOf=await library.reviewed()
 const reopen=async pgn=>{
  markSaved(el('pgn').value)
  check(await library.restore({item:reviewOf(pgn)}),'game not opened')
 }
 await reopen(online(12,600))
 check(corner()==='h1'&&el('flip').getAttribute('aria-pressed')==='true','Black is not at the bottom')
 el('train').click()
 el('choices').querySelector('button').click()
 check(boardMode.training&&corner()==='h1','practice turned the board')
 el('flip').click()
 check(corner()==='a8','board cannot be turned in practice')
 el('endTraining').click()
 check(corner()==='a8','practice forgot the chosen view')
 await reopen(names(1))
 check(corner()==='a8','White is not at the bottom')
 await reopen(online(12,600))
 check(corner()==='h1','view of an earlier game kept')
 // The statistics of an opponent open the game from the opponent's side.
 await el('openLibrary').onclick()
 await el('statsTab').onclick()
 el('statsPlayer').value='guest 12'
 el('statsPlayer').onchange()
 markSaved(el('pgn').value)
 el('trend').querySelector('button').click()
 await until(()=>!el('library').open,'game not opened from the statistics')
 check(corner()==='a8','not seen from the selected player')
 check(library.side({white:'Guest 1',black:' ANNA '})==='Black','name not recognized')
 check(!library.side({white:'?',black:''})&&!library.side({white:'Guest 1',black:'Guest 2'}),'side of unknown players')
 library.remember('Guest 1')
 check(library.side({white:'Guest 1',black:'Anna'})==='Black','an opponent whose games were imported took over')
 check(library.side({white:'Guest 1',black:'Guest 2'})==='White','imported name ignored')
 localStorage.removeItem('quiet.names')
 check(library.side({white:'Guest 1',black:'Anna'})==='Black','player with more saved games ignored')
 window.fetch=realFetch
 updates=engineUpdates
 localStorage.clear()
 const show=studyNotes(data,pgn)
 show(0)
 el('note').value='Try {this} ♟'
 el('note').oninput()
 el('savedLines').saveLine(0,'1. d4 1... d5')
 const annotated=show.annotated()
 check(annotated.includes('(1. d4 1... d5)')&&(await publicGame('/validate',{pgn:annotated})).length===3,'PGN export')
 localStorage.clear()
 studyNotes(data,annotated)(0)
 check(el('note').value==='Try {this} ♟'&&el('savedLines').textContent.includes('d4'),'note round trip')

 boardMode.set('review')
 const promotionPGN='[FEN "7k/P7/8/8/8/8/8/7K w - - 0 1"]\n1. a8=Q+ *'
 const promotionPositions=await publicGame('/validate',{pgn:promotionPGN})
 const initial=promotionPositions[0]
 const promoteData={...data,positions:[{...initial,bestMove:'a7a8q',wdl:[1000,0,0],unit:'cp',value:900},
  {...promotionPositions[1],wdl:[1000,0,0],unit:'cp',value:900,review:{side:'White',label:'Mistake',recommendedSAN:'a8=Q+'}}]}
 promoteData.summary={white:{},black:{},advantage:[1,1]}
 replacePGN(promotionPGN,true)
 report(promoteData,true,false,true)
 updates=async function*(path,data,signal){
  activeSearch=signal
  payload=data
  yield {...initial,legal:['a7a8q','a7a8r','a7a8b','a7a8n']}
 }
 const tick=()=>new Promise(resolve=>setTimeout(resolve,0))
 el('replay').focus()
 key('Enter')
 for(let i=0;i<4;i++)key('ArrowLeft')
 for(let i=0;i<5;i++)key('ArrowUp')
 key('Enter')
 await tick()
 key('ArrowUp')
 key('Enter')
 check(el('promotion').open,'promotion dialog did not open')
 const closed=new Promise(resolve=>el('promotion').addEventListener('close',resolve,{once:true}))
 el('promotion').querySelector('[value=n]').click()
 await closed
 check(payload.moves[0]==='a7a8n','underpromotion lost')
 const exploration=activeSearch
 el('train').click()
 check(exploration.aborted&&boardMode.training&&el('choices').contains(document.activeElement),'training did not replace exploration')
 el('choices').querySelector('button').click()
 const exercise=activeSearch
 el('endTraining').click()
 check(exercise.aborted&&!boardMode.training&&document.activeElement===el('train'),'practice exit leaked search or focus')
}
function finishChecks(result){
 // The chart must not redraw into the page that is removed here.
 chartResize?.disconnect()
 document.body=document.createElement('body')
 document.body.textContent=result
 realFetch('/done',{method:'POST',body:result})
}
reviewChecks().then(()=>finishChecks('PASS'),err=>finishChecks(err.stack))
