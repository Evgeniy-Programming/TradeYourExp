CREATE INDEX idx_skills_user_status ON skills (username, status) 
WHERE status IN ('active', 'freeze', 'closed', 'rejected');