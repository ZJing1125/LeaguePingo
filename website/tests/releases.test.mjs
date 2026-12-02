import {test} from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {execFileSync} from 'node:child_process';
import {pathToFileURL} from 'node:url';
import {createHash} from 'node:crypto';
import {manifest,selectChannels,sourceHistory} from '../scripts/releases.mjs';
const hash=b=>createHash('sha256').update(b).digest('hex');
const base='https://github.com/ZJing1125/LeaguePingo';
function fixture(){
 const commit='a'.repeat(40),version='0.2.0-dev',tag=`v${version}.g${commit.slice(0,8)}`;
 const content={'leaguepingo.exe':Buffer.from('MZ exe'),'leaguepingo-setup.exe':Buffer.from('MZ installer'),'README.txt':Buffer.from('demo'),'sbom.json':Buffer.from('{"bomFormat":"CycloneDX"}')};
 content['BUILD-INFO.json']=Buffer.from(JSON.stringify({schemaVersion:1,version,commit,platform:'windows-amd64',runURL:base+'/actions/runs/123',files:['leaguepingo.exe','leaguepingo-setup.exe'].map(name=>({name,bytes:content[name].length,sha256:hash(content[name])}))}));
 content['SHA256SUMS.txt']=Buffer.from(Object.entries(content).map(([n,b])=>`${hash(b)}  ${n}`).join('\n')+'\n');
 const release={tag_name:tag,target_commitish:commit,html_url:base+'/releases/tag/'+tag,prerelease:true,draft:false,published_at:'2026-11-17T00:00:00Z',assets:Object.entries(content).map(([name,b])=>({name,size:b.length,digest:'sha256:'+hash(b),state:'uploaded',browser_download_url:base+'/releases/download/'+tag+'/'+name}))};
 return{release,content};
}
test('preview follows source history even when an old commit is published later',()=>{
 const newer='a'.repeat(40),older='b'.repeat(40),offBranch='c'.repeat(40),history=[newer,older];
 const preview={target_commitish:newer,prerelease:true,published_at:'2026-11-17T00:00:00Z'},stable={prerelease:false,published_at:'2026-11-16T00:00:00Z'};
 const lateOld={...preview,target_commitish:older,published_at:'2026-11-18T00:00:00Z'};
 const unrelated={...lateOld,target_commitish:offBranch,published_at:'2026-11-19T00:00:00Z'};
 assert.deepEqual(selectChannels([{...preview,draft:true},stable,lateOld,unrelated,preview],history),{stable,preview});
 assert.equal(selectChannels([preview],history).stable,null);
 assert.equal(selectChannels([preview,{...preview,published_at:'invalid'}],history).preview,preview);
 assert.equal(selectChannels([unrelated],history).preview,null);
 assert.throws(()=>selectChannels([preview]),/history/);
});
test('website uses actual complete first-parent history, rejecting shallow clones',t=>{
 const root=fs.mkdtempSync(path.join(os.tmpdir(),'pingo-source-history-'));
 t.after(()=>fs.rmSync(root,{recursive:true,force:true}));
 const git=(...args)=>execFileSync('git',['-C',root,...args],{encoding:'utf8'}).trim();
 git('init','--quiet');
 const commit=()=>git('-c','user.name=Synthetic','-c','user.email=synthetic@example.invalid','commit','--quiet','--allow-empty','-m','synthetic');
 commit();const first=git('rev-parse','HEAD');commit();const second=git('rev-parse','HEAD');
 assert.deepEqual(sourceHistory(root),[second,first]);
 const clone=path.join(root,'shallow');
 execFileSync('git',['clone','--quiet','--depth=1',pathToFileURL(root+path.sep).href,clone]);
 assert.throws(()=>sourceHistory(clone),/full source history/);
});
test('verified metadata produces actual asset URLs, hashes and exact build identity',()=>{const {release,content}=fixture();const m=manifest(release,content);assert.equal(m.commit,'a'.repeat(40));assert.equal(m.channel,'preview');assert.equal(m.files['leaguepingo.exe'].sha256,hash(content['leaguepingo.exe']));});
test('manifest supplies a bounded commit chain starting at the selected build',()=>{
 const {release,content}=fixture();const history=['c'.repeat(40),'a'.repeat(40),'b'.repeat(40)];
 assert.deepEqual(manifest(release,content,history).sourceCommits,history.slice(1));
 assert.equal(manifest(release,content,['c'.repeat(40)]).sourceCommits,undefined);
 const long=['a'.repeat(40),...Array.from({length:600},(_,i)=>i.toString(16).padStart(40,'0'))];
 assert.equal(manifest(release,content,long).sourceCommits.length,512);
});
test('missing installers, modified metadata, wrong commits and foreign URLs fail closed',()=>{
 for(const mutate of [r=>r.assets.pop(),r=>r.target_commitish='b'.repeat(40),r=>r.assets[0].browser_download_url='https://example.com/evil',r=>r.assets.push(r.assets[0]),r=>r.draft=true]){const{release,content}=fixture();mutate(release);assert.throws(()=>manifest(release,content));}
 const{release,content}=fixture();content['BUILD-INFO.json']=Buffer.from('{}');assert.throws(()=>manifest(release,content),/checksum/);
});
test('deployment waits for release and PRs cannot deploy; permissions and actions remain restricted',()=>{
 const ci=fs.readFileSync(new URL('../../.github/workflows/ci.yml',import.meta.url),'utf8');
 const workflow=fs.readFileSync(new URL('../../.github/workflows/website.yml',import.meta.url),'utf8');
 assert.match(ci,/website:[\s\S]*needs: release/);assert.match(workflow,/needs: build/);assert.match(workflow,/github.event_name != 'pull_request'/);
 assert.match(workflow,/fetch-depth: 0/);assert.match(ci,/github\.run_attempt == 1 && 'latest' \|\| github\.run_id/);
 assert.equal((workflow.match(/contents: write/g)||[]).length,0);assert.match(workflow,/id-token: write/);assert.match(workflow,/npm --prefix website run sync-release/);
 for(const action of workflow.matchAll(/uses: (\S+)/g))assert.match(action[1],/^actions\/(checkout|setup-node|upload-pages-artifact|deploy-pages)@[a-f0-9]{40}$/);
});
