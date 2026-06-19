INSERT INTO sessions (token, expires_at)
VALUES ($1, NOW() + INTERVAL '7 days')