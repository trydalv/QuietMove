const realFetch=window.fetch.bind(window)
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

 let display,payload,frames=0
 tournamentBrowser=fn=>{display=fn;return {close:noop}}
 spectator()
 const tour={id:'1',round:{ID:'round',Name:'Masters'},analysisID:'one',pgn:'1. e4 *'}
 const broadcast={Game:{white:'Alice',black:'Bob'},Positions:[
  {fen:'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1',after:'Start'},
  {fen:'rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1',played:'e2e4',after:'1. e4'}
 ]}
 const raf=window.requestAnimationFrame
 window.requestAnimationFrame=()=>++frames
 updates=async function*(path,data){
  if(path==='/variation'){payload=data;return}
  for(let i=0;i<100;i++)yield {index:1,value:22,unit:'cp',advantage:.1}
 }
 display(broadcast,'Live',tour)
 if(matchMedia('(prefers-reduced-motion: reduce)').matches){
  check(getComputedStyle(el('replay').querySelector('.man')).transitionDuration==='0s','piece motion still enabled')
  check(getComputedStyle(el('meter').firstElementChild).transitionDuration==='0s','meter motion still enabled')
 }
 await el('runLive').onclick()
 check(frames===1,'graph redraws not batched: '+frames)
 window.requestAnimationFrame=raf
 let releaseLine,activeSearch
 const delayed=new Promise(resolve=>releaseLine=resolve)
 updates=async function*(path,data,signal){
  payload=data
  activeSearch=signal
  if(!data.moves.length)yield {...broadcast.Positions[1],legal:['e7e5']}
  await delayed
  yield {lines:[{unit:'cp',value:500,depth:22,san:['e5']}],advantage:.9}
 }
 el('exploreLive').focus()
 el('exploreLive').click()
 await new Promise(resolve=>setTimeout(resolve,0))
 check(payload?.pgn===tour.pgn&&payload.ply===1,'wrong exploration source')
 const key=key=>document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key,bubbles:true,cancelable:true}))
 check(document.activeElement===el('replay'),'explore did not focus board')
 key('Enter')
 check(document.activeElement.getAttribute('aria-label')==='e7, Black pawn','wrong starting square')
 key('Enter')
 key('ArrowDown')
 key('ArrowDown')
 key('Enter')
 check(payload.moves.join()==='e7e5','keyboard move failed')
 display({...broadcast,Positions:[...broadcast.Positions,{fen:'rnbqkbnr/pppp1ppp/8/4p3/4P3/8/PPPP1PPP/RNBQKBNR w KQkq e6 0 2',after:'1... e5',played:'e7e5'}]},'Live',{...tour,pgn:'1. e4 e5 *',analysisID:'two'})
 check(el('cursor').max==='1'&&el('returnGame').textContent.includes('+1'),'snapshot moved')
 el('returnGame').click()
 check(activeSearch.aborted&&document.activeElement===el('exploreLive'),'snapshot search or focus leaked')
 releaseLine()
 await new Promise(resolve=>setTimeout(resolve,0))
 check(!el('lines').textContent.includes('+5.00'),'late engine result was displayed')
 el('flip').click()
 el('replay').focus()
 key('Enter')
 key('ArrowDown')
 check(document.activeElement.getAttribute('aria-label').startsWith('e3,'),'flipped keyboard direction')
 key('Escape')
 check(document.activeElement===el('replay'),'escape did not restore board focus')
 el('flip').click()
 check(el('cursor').value==='2'&&el('pgn').value==='1. d4 d5','failed to return to latest')
 el('stopFeed').click()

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
 document.body=document.createElement('body')
 document.body.textContent=result
 realFetch('/done',{method:'POST',body:result})
}
reviewChecks().then(()=>finishChecks('PASS'),err=>finishChecks(err.stack))
