from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from typing import Optional
import sqlite3, os, uuid, json
from datetime import datetime
from pathlib import Path

app = FastAPI(title="Email Sequences API", version="1.0.0")
app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["*"], allow_headers=["*"])

DATABASE_PATH = os.getenv("DATABASE_PATH", "/app/data/sequences.db")
Path(DATABASE_PATH).parent.mkdir(parents=True, exist_ok=True)

def init_db():
    conn = sqlite3.connect(DATABASE_PATH)
    c = conn.cursor()
    c.execute("CREATE TABLE IF NOT EXISTS sequences (id TEXT PRIMARY KEY, name TEXT, company_info TEXT, role_info TEXT, status TEXT DEFAULT 'draft', created_at TEXT)")
    c.execute("CREATE TABLE IF NOT EXISTS emails (id TEXT PRIMARY KEY, sequence_id TEXT, day INTEGER, subject TEXT, body TEXT, follow_up_days INTEGER, created_at TEXT)")
    conn.commit(); conn.close()

def get_db():
    conn = sqlite3.connect(DATABASE_PATH); conn.row_factory = sqlite3.Row; return conn

class SeqReq(BaseModel):
    name: str
    company: str = ""
    role: str = ""

class PersReq(BaseModel):
    sequence_id: str
    email_index: int = 0
    new_opening: str = ""

@app.get("/health")
async def health(): return {"status": "healthy"}

@app.get("/")
async def root(): return {"service": "Email Sequences API", "version": "1.0.0"}

@app.post("/sequences")
async def create_sequence(req: SeqReq):
    sid = str(uuid.uuid4())
    conn = get_db()
    c = conn.cursor()
    c.execute("INSERT INTO sequences (id,name,company_info,role_info,status,created_at) VALUES (?,?,?,?,?,?)",
        (sid, req.name, req.company, req.role, "generated", datetime.utcnow().isoformat()))
    
    # Generate 5-email sequence
    company = req.name or "your company"
    role = req.role or "decision maker"
    
    emails = [
        (0, f"Quick question about {company}", f"Hi there,\n\nI noticed {company} is doing impressive work in the space. I'd love to learn more about your priorities.\n\nWould you be open to a quick 15-minute call this week?\n\nBest regards"),
        (1, f"Following up — {company}", f"Hi again,\n\nJust wanted to follow up on my previous email. I understand you're busy.\n\nI have a few ideas that could help {company} save time and increase results. Worth a brief conversation?\n\nBest"),
        (3, f"Quick value add for {company}", f"Hi,\n\nCame across this insight that might be relevant for {company}:\n\nMost {role} teams we work with struggle with efficiency in their outreach. We've helped similar companies increase results by 30%+.\n\nWorth a quick chat to see if this applies to you?\n\nBest"),
        (7, f"Should I close your file?", f"Hi,\n\nI haven't heard back, so I assume timing isn't right. Should I close your file and reach out again in a few months?\n\nNo pressure either way — just want to respect your time.\n\nBest"),
        (14, f"Reconnecting — {company}", f"Hi,\n\nIt's been a couple weeks since we connected. Wanted to circle back because we just launched something that could be relevant for {company}.\n\nOpen to a quick conversation?\n\nBest"),
    ]
    
    for day, subject, body in emails:
        eid = str(uuid.uuid4())
        c.execute("INSERT INTO emails (id,sequence_id,day,subject,body,follow_up_days,created_at) VALUES (?,?,?,?,?,?,?)",
            (eid, sid, day, subject, body, day, datetime.utcnow().isoformat()))
    
    conn.commit(); conn.close()
    
    return {
        "sequence_id": sid,
        "name": req.name,
        "message": "Sequence generated successfully",
        "emails": [
            {"day": e[0], "subject": e[1], "body": e[2]} for e in emails
        ]
    }

@app.get("/sequences")
async def list_sequences():
    conn = get_db()
    seqs = [dict(r) for r in conn.execute("SELECT * FROM sequences ORDER BY created_at DESC").fetchall()]
    conn.close(); return {"sequences": seqs}

@app.get("/sequences/{sid}")
async def get_sequence(sid: str):
    conn = get_db()
    c = conn.cursor()
    c.execute("SELECT * FROM sequences WHERE id=?", (sid,))
    seq = c.fetchone()
    if not seq: conn.close(); raise HTTPException(404, "Sequence not found")
    c.execute("SELECT * FROM emails WHERE sequence_id=? ORDER BY day", (sid,))
    emails = [dict(r) for r in c.fetchall()]
    conn.close()
    result = dict(seq); result["emails"] = emails
    return result

@app.post("/sequences/{sid}/personalize")
async def personalize(sid: str, req: PersReq):
    conn = get_db()
    c = conn.cursor()
    c.execute("SELECT * FROM emails WHERE sequence_id=? ORDER BY day", (sid,))
    emails = c.fetchall()
    if req.email_index >= len(emails): conn.close(); raise HTTPException(404, "Email index out of range")
    email = emails[req.email_index]
    new_subject = f"Re: {email['subject']}" if not email['subject'].startswith("Re:") else email['subject']
    c.execute("UPDATE emails SET subject=? WHERE id=?", (new_subject, email["id"]))
    conn.commit(); conn.close()
    return {"message": "Email personalized", "subject": new_subject}

@app.on_event("startup")
async def startup(): init_db()
