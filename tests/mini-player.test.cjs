// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const script = fs.readFileSync(path.join(__dirname,'../mini_player.js'),'utf8');
let calls=[];
const el=(id, attrs={}, opts={})=>({disabled:!!opts.disabled,hidden:!!opts.hidden,
  getAttribute: k=> k==='data-testid'?id:(attrs[k]??null),
  hasAttribute: k=>k in attrs,
  getClientRects: ()=>opts.hidden?[]:[{}],
  querySelector:()=>null,
  click:()=>calls.push(id),
  ...opts});
let buttons=[el('previous-section'),el('skip-back'),el('play',{'aria-label':'Pause'}),el('skip-forward'),el('next-section')];
let location={hostname:'www.audible.ca',protocol:'https:'};
let media={paused:false,ended:false};
const ctx={location,document:{querySelectorAll:()=>buttons,getElementById:()=>media,querySelector:()=>media},navigator:{},getComputedStyle:()=>({visibility:'visible'})};
function run(action=''){return vm.runInNewContext(`(${script})(${JSON.stringify(action)})`,ctx);}
let state=run();assert.equal(state.playing,true);assert.equal(state.known,true);
for (const action of ['miniPrevious','miniBack','miniToggle','miniForward','miniNext']) assert.equal(run(action).sent,true);
assert.deepEqual(calls,['previous-section','skip-back','play','skip-forward','next-section']);
buttons=[el('play',{'aria-label':'Lecture'}),el('next-section',{}, {disabled:true})];
state=run(); assert.equal(state.playing,false);assert.equal(state.next,false);assert.equal(run('miniNext').sent,false);
buttons=[el('play',{}, {shadowRoot:{querySelector: s=>s.startsWith('button')?el('inner',{'aria-label':'Pause'}):null}})];
assert.equal(run('miniToggle').sent,true);assert.equal(calls.at(-1),'inner');
buttons=[el('other',{'aria-label':'Chapitre précédent'})];assert.equal(run('miniPrevious').sent,true);
location.hostname='www.amazon.ca';assert.equal(run('miniPrevious').sent,false);
console.log('Mini-player DOM fixtures passed.');

// A small DOM fixture for the full-player glyph correction.
location.hostname='www.audible.ca';
let painted=null;
const makeNode=()=>({style:{},setAttribute(){},appendChild(child){this.firstElementChild=child;},remove(){painted=null;}});
const toggle=el('play',{'aria-label':'Play'}, {getBoundingClientRect:()=>({left:10,top:20,width:56,height:56}),contains:()=>false});
buttons=[toggle];
ctx.document.createElement=makeNode;
ctx.document.documentElement={appendChild:node=>{painted=node;}};
ctx.document.getElementById=id=>id==='audible-desktop-transport-glyph'?painted:null;
ctx.document.elementFromPoint=()=>toggle;
ctx.window={addEventListener(){}};
function paint(repair=true){return vm.runInNewContext(`(${script})("",${repair})`,ctx);}
assert.equal(paint().known,true);
assert.equal(painted.style.width,'53.76px');
assert.match(painted.firstElementChild.style.clipPath,/95% 50%/);
assert.equal(painted.style.visibility,'visible');
buttons=[el('play',{'aria-label':'Pause'},{getBoundingClientRect:toggle.getBoundingClientRect,contains:()=>false})];
ctx.document.elementFromPoint=()=>buttons[0];
assert.equal(paint().playing,true);
assert.match(painted.firstElementChild.style.clipPath,/60%/);
paint(false);assert.equal(painted,null);
paint();assert.ok(painted);
ctx.document.elementFromPoint=()=>({});paint();assert.equal(painted,null);
console.log('Full-player play/pause glyph fixtures passed.');
