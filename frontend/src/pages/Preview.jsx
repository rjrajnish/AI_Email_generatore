import React from 'react'
import { useLocation } from 'react-router-dom'
export default function Preview(){ const loc=useLocation(); const out=loc.state?.output||'Subject: Sample\n\nHello'; return (<div><h1 className="text-2xl font-semibold mb-4">Email Preview</h1><div className="card"><pre className="whitespace-pre-wrap">{out}</pre><div className="mt-4 flex gap-2"><button className="px-3 py-1 border rounded" onClick={()=>navigator.clipboard.writeText(out)}>Copy</button><button className="px-3 py-1 border rounded">Download</button></div></div></div>) }
