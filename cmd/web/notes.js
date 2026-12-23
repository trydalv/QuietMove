// Tie study notes to a game, independent of grading and PGN formatting.
function studyNotes(data,pgn){
 const ps=data.positions,note=el('note'),list=el('savedLines'),state=el('noteState')
 const key='quiet.notes.'+JSON.stringify([data.game,ps[0].fen,ps.slice(1).map(p=>p.played)])
 let notes={},current=-1
 try{notes=JSON.parse(localStorage.getItem(key))||{}}catch{}
 // Keep human-readable comments and SAN variations alongside a compact
 // machine-readable marker so note punctuation survives a PGN round trip.
 for(const m of pgn.matchAll(/\[%qm (\d+) ([^\s\]]+)\]/g)){
  try{
   const i=+m[1],item=JSON.parse(decodeURIComponent(m[2]))
   if(i<ps.length&&!notes[i]&&typeof item.note==='string'&&Array.isArray(item.lines)&&
      item.lines.every(s=>typeof s==='string'&&/^[a-h1-8KQRBNOx=+#. \d-]+$/.test(s)))notes[i]=item
  }catch{}
 }
 function save(){
  try{localStorage.setItem(key,JSON.stringify(notes));state.textContent='Saved in this browser.';return true}
  catch{state.textContent='Browser storage unavailable. Download the annotated PGN to keep your work.';return false}
 }
 function entry(i){return notes[i]??={note:'',lines:[]}}
 function show(i){
  if(i===current)return
  current=i
  state.textContent=''
  note.value=notes[i]?.note||''
  render()
 }
 function render(){
  list.replaceChildren()
  const lines=notes[current]?.lines||[]
  for(const line of lines){
   const row=document.createElement('p'),remove=document.createElement('button')
   row.textContent=line+' '
   remove.textContent='Remove'
   remove.onclick=()=>{lines.splice(lines.indexOf(line),1);save();render()}
   row.append(remove)
   list.append(row)
  }
  el('studyNotes').querySelector('summary').textContent='Notes and saved lines'+(lines.length?' · '+lines.length:'')
 }
 list.saveLine=(base,line)=>{
  const lines=entry(base).lines
  if(!lines.includes(line))lines.push(line)
  el('studyNotes').open=true
  render()
  return save()
 }
 note.oninput=()=>{entry(current).note=note.value;save()}
 function annotated(){
  const tags=pgn.match(/^\s*\[\w+\s+"(?:[^"\\]|\\.)*"\s*\]/gm)||[]
  const moves=[]
  ps.forEach((p,i)=>{
   if(i)moves.push(p.after)
   const parts=[]
   if(i)parts.push(p.review.label,'[%eval '+(p.unit==='mate'?'#'+p.value:(p.value/100).toFixed(2))+']')
   const item=notes[i]
   if(item&&(item.note||item.lines.length)){
    if(item.note)parts.push(item.note.replace(/[{}]/g,' ').replace(/\s+/g,' '))
    if(i===ps.length-1)parts.push(...item.lines)
    parts.push('[%qm '+i+' '+encodeURIComponent(JSON.stringify(item))+']')
   }
   if(parts.length)moves.push('{ '+parts.join(' ')+' }')
   // PGN variations branch before the preceding move.
   if(i)for(const line of notes[i-1]?.lines||[])moves.push('('+line+')')
  })
  return tags.map(t=>t.trim()).join('\n')+'\n\n'+moves.join(' ')+' '+(data.game.result||'*')+'\n'
 }
 el('downloadPGN').onclick=()=>{
  const link=document.createElement('a')
  link.href=URL.createObjectURL(new Blob([annotated()],{type:'application/x-chess-pgn'}))
  link.download='quiet-move-annotated.pgn'
  link.click()
  setTimeout(()=>URL.revokeObjectURL(link.href),30000)
 }
 show.annotated=annotated
 return show
}
