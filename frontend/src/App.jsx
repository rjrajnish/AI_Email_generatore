import React from 'react'
import { Routes, Route } from 'react-router-dom'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import TemplateList from './pages/TemplateList'
import TemplateEditor from './pages/TemplateEditor'
import Preview from './pages/Preview'
export default function App(){ return (<div className="min-h-screen flex"><div className="hidden md:block w-64 p-6"><div className="card"><h2 className="text-xl font-semibold">Email</h2></div></div><div className="flex-1"><main className="container"><Routes><Route path="/" element={<Dashboard/>}/><Route path="/login" element={<Login/>}/><Route path="/templates" element={<TemplateList/>}/><Route path="/templates/new" element={<TemplateEditor/>}/><Route path="/templates/:id/edit" element={<TemplateEditor/>}/><Route path="/preview" element={<Preview/>}/></Routes></main></div></div>) }
